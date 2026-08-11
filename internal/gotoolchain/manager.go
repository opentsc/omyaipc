package gotoolchain

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

var ErrSafety = errors.New("safety blocked")

const (
	maxArchiveBytes   int64 = 256 << 20
	maxExtractedBytes int64 = 2 << 30
	maxArchiveEntries       = 100000
	managedOwner            = "omyaipc"
	managedTool             = "go"
)

type Progress struct {
	Stage   string
	Status  string
	Current int64
	Total   int64
}

type Config struct {
	Home       string
	DataHome   string
	BaseURL    string
	HTTPClient *http.Client
	LockPath   string
	Proxy      func(*http.Request) (*url.URL, error)
	Progress   func(Progress)
}

type Result struct {
	Version string
	Digest  string
}

type Manager struct {
	home          string
	dataHome      string
	baseURL       string
	httpClient    *http.Client
	root          string
	current       string
	activation    string
	gofmtLink     string
	lockPath      string
	progress      func(Progress)
	platformCheck func() error
}

type release struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
	Files   []struct {
		Filename string `json:"filename"`
		OS       string `json:"os"`
		Arch     string `json:"arch"`
		Version  string `json:"version"`
		SHA256   string `json:"sha256"`
		Size     int64  `json:"size"`
		Kind     string `json:"kind"`
	} `json:"files"`
}

type asset struct {
	version  string
	filename string
	url      string
	digest   string
	size     int64
}

func New(config Config) (*Manager, error) {
	home := config.Home
	if home == "" {
		home = os.Getenv("HOME")
	}
	if home == "" {
		return nil, fmt.Errorf("resolve home: HOME is empty")
	}
	dataHome := config.DataHome
	if dataHome == "" {
		dataHome = os.Getenv("XDG_DATA_HOME")
	}
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	var err error
	home, err = filepath.Abs(home)
	if err != nil {
		return nil, fmt.Errorf("resolve home: %w", err)
	}
	dataHome, err = filepath.Abs(dataHome)
	if err != nil {
		return nil, fmt.Errorf("resolve data home: %w", err)
	}
	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://go.dev"
	}
	client := config.HTTPClient
	if client == nil {
		transport, ok := http.DefaultTransport.(*http.Transport)
		if !ok {
			return nil, fmt.Errorf("configure HTTP transport")
		}
		cloned := transport.Clone()
		if config.Proxy != nil {
			cloned.Proxy = config.Proxy
		}
		client = &http.Client{Timeout: 5 * time.Minute, Transport: cloned, CheckRedirect: validateRedirect}
	}
	lockPath := config.LockPath
	if lockPath == "" {
		runtimeRoot := os.Getenv("XDG_RUNTIME_DIR")
		if runtimeRoot == "" || !filepath.IsAbs(runtimeRoot) {
			runtimeRoot = "/tmp"
		}
		lockPath = filepath.Join(runtimeRoot, fmt.Sprintf("omyaipc-go-%d.lock", os.Getuid()))
	}
	lockPath, err = filepath.Abs(lockPath)
	if err != nil {
		return nil, fmt.Errorf("resolve lifecycle lock: %w", err)
	}
	root := filepath.Join(dataHome, managedOwner, managedTool)
	return &Manager{
		home:          home,
		dataHome:      dataHome,
		baseURL:       baseURL,
		httpClient:    client,
		root:          root,
		current:       filepath.Join(root, "current"),
		activation:    filepath.Join(home, ".local", "bin", "go"),
		gofmtLink:     filepath.Join(home, ".local", "bin", "gofmt"),
		lockPath:      lockPath,
		progress:      config.Progress,
		platformCheck: supportedPlatform,
	}, nil
}

func (manager *Manager) ActivationPath() string { return manager.activation }

func (manager *Manager) WithProgress(progress func(Progress)) *Manager {
	clone := *manager
	clone.progress = progress
	return &clone
}

func (manager *Manager) InspectInstall() error {
	lock, err := manager.acquireLock()
	if err != nil {
		return err
	}
	defer lock.release()
	return manager.inspectInstall()
}

func (manager *Manager) Install(ctx context.Context) (Result, error) {
	lock, err := manager.acquireLock()
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	manager.emit("check", "running", 0, 1)
	if err := manager.inspectInstall(); err != nil {
		return Result{}, err
	}
	manager.emit("check", "complete", 1, 1)
	selected, err := manager.fetchLatest(ctx)
	if err != nil {
		return Result{}, err
	}
	stageRoot, err := os.MkdirTemp(manager.dataHome, ".go-stage-")
	if err != nil {
		return Result{}, fmt.Errorf("create Go stage: %w", err)
	}
	defer os.RemoveAll(stageRoot)
	archivePath := filepath.Join(stageRoot, selected.filename)
	manager.emit("fetch", "downloading", 0, selected.size)
	if err := manager.download(ctx, selected, archivePath); err != nil {
		return Result{}, err
	}
	manager.emit("fetch", "complete", selected.size, selected.size)
	manager.emit("verify", "running", 0, 1)
	goRoot, err := extractArchive(archivePath, stageRoot)
	if err != nil {
		return Result{}, fmt.Errorf("extract Go toolchain: %w", err)
	}
	if err := os.Remove(archivePath); err != nil {
		return Result{}, fmt.Errorf("remove Go archive: %w", err)
	}
	version, err := verifyGo(ctx, filepath.Join(goRoot, "bin", "go"), selected.version)
	if err != nil {
		return Result{}, fmt.Errorf("verify Go toolchain: %w", err)
	}
	manager.emit("verify", "complete", 1, 1)
	manager.emit("activate", "running", 0, 1)
	if err := manager.activate(goRoot); err != nil {
		return Result{}, err
	}
	manager.emit("activate", "complete", 1, 1)
	return Result{Version: version, Digest: "sha256:" + selected.digest}, nil
}

func (manager *Manager) inspectInstall() error {
	if err := manager.platformCheck(); err != nil {
		return err
	}
	for _, target := range []struct {
		path string
		name string
	}{{manager.current, "managed Go toolchain"}, {manager.activation, "Go activation"}, {manager.gofmtLink, "gofmt activation"}} {
		if _, err := os.Lstat(target.path); err == nil {
			return fmt.Errorf("%w: install requires no %s", ErrSafety, target.name)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("inspect %s: %w", target.name, err)
		}
	}
	return nil
}

func (manager *Manager) fetchLatest(ctx context.Context) (asset, error) {
	endpoint := manager.baseURL + "/dl/?mode=json"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return asset{}, fmt.Errorf("create Go release request: %w", err)
	}
	request.Header.Set("User-Agent", "omyaipc")
	response, err := manager.httpClient.Do(request)
	if err != nil {
		return asset{}, fmt.Errorf("fetch Go releases: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return asset{}, fmt.Errorf("fetch Go releases: HTTP %s", response.Status)
	}
	var releases []release
	decoder := json.NewDecoder(io.LimitReader(response.Body, 4<<20))
	if err := decoder.Decode(&releases); err != nil {
		return asset{}, fmt.Errorf("decode Go releases: %w", err)
	}
	for _, candidate := range releases {
		if !candidate.Stable || !validVersion(candidate.Version) {
			continue
		}
		var selected *asset
		for _, file := range candidate.Files {
			if file.OS != "linux" || file.Arch != "amd64" || file.Kind != "archive" || file.Version != candidate.Version {
				continue
			}
			if file.Filename != candidate.Version+".linux-amd64.tar.gz" || file.Size <= 0 || file.Size > maxArchiveBytes || !validSHA256(file.SHA256) {
				return asset{}, fmt.Errorf("Go release metadata is invalid")
			}
			value := asset{version: candidate.Version, filename: file.Filename, url: manager.baseURL + "/dl/" + file.Filename, digest: file.SHA256, size: file.Size}
			if selected != nil {
				return asset{}, fmt.Errorf("Go release contains duplicate Linux amd64 archives")
			}
			selected = &value
		}
		if selected != nil {
			return *selected, nil
		}
	}
	return asset{}, fmt.Errorf("no stable Go Linux amd64 archive is available")
}

func (manager *Manager) download(ctx context.Context, selected asset, destination string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, selected.url, nil)
	if err != nil {
		return fmt.Errorf("create Go download request: %w", err)
	}
	request.Header.Set("User-Agent", "omyaipc")
	response, err := manager.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("download Go toolchain: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download Go toolchain: HTTP %s", response.Status)
	}
	if response.ContentLength >= 0 && response.ContentLength != selected.size {
		return fmt.Errorf("Go download size %d does not match release size %d", response.ContentLength, selected.size)
	}
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create Go download: %w", err)
	}
	hasher := sha256.New()
	progress := &downloadProgress{manager: manager, total: selected.size}
	count, copyErr := io.Copy(io.MultiWriter(file, hasher, progress), io.LimitReader(response.Body, maxArchiveBytes+1))
	syncErr := file.Sync()
	closeErr := file.Close()
	if copyErr != nil {
		return fmt.Errorf("write Go download: %w", copyErr)
	}
	if syncErr != nil {
		return fmt.Errorf("sync Go download: %w", syncErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close Go download: %w", closeErr)
	}
	if count != selected.size || count > maxArchiveBytes {
		return fmt.Errorf("Go download size %d does not match release size %d", count, selected.size)
	}
	if hex.EncodeToString(hasher.Sum(nil)) != selected.digest {
		return fmt.Errorf("Go download checksum does not match official release metadata")
	}
	return nil
}

func extractArchive(archivePath, destination string) (string, error) {
	archiveFile, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer archiveFile.Close()
	gzipReader, err := gzip.NewReader(archiveFile)
	if err != nil {
		return "", err
	}
	defer gzipReader.Close()
	tarReader := tar.NewReader(gzipReader)
	root := filepath.Join(destination, "go")
	entries := 0
	var extracted int64
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		entries++
		if entries > maxArchiveEntries {
			return "", fmt.Errorf("Go archive has too many entries")
		}
		name := filepath.Clean(filepath.FromSlash(header.Name))
		if name == "." || filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) || (name != "go" && !strings.HasPrefix(name, "go"+string(filepath.Separator))) {
			return "", fmt.Errorf("Go archive contains an unsafe path")
		}
		path := filepath.Join(destination, name)
		mode := os.FileMode(header.Mode) & 0o777
		if header.Mode&0o6000 != 0 {
			return "", fmt.Errorf("Go archive contains a privileged mode")
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, mode); err != nil {
				return "", err
			}
			if err := os.Chmod(path, mode); err != nil {
				return "", err
			}
		case tar.TypeReg, tar.TypeRegA:
			if header.Size < 0 || extracted+header.Size > maxExtractedBytes {
				return "", fmt.Errorf("Go archive expands beyond the safety limit")
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return "", err
			}
			output, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
			if err != nil {
				return "", err
			}
			_, copyErr := io.CopyN(output, tarReader, header.Size)
			syncErr := output.Sync()
			closeErr := output.Close()
			if copyErr != nil {
				return "", copyErr
			}
			if syncErr != nil {
				return "", syncErr
			}
			if closeErr != nil {
				return "", closeErr
			}
			extracted += header.Size
		default:
			return "", fmt.Errorf("Go archive contains an unsupported entry type")
		}
	}
	if entries == 0 {
		return "", fmt.Errorf("Go archive is empty")
	}
	return root, nil
}

func verifyGo(ctx context.Context, path, expected string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&0o111 == 0 || info.Mode()&0o6000 != 0 {
		return "", fmt.Errorf("Go binary is not a safe executable")
	}
	command := exec.CommandContext(ctx, path, "version")
	command.Env = []string{"HOME=/nonexistent", "PATH=/usr/bin:/bin", "GOTOOLCHAIN=local"}
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("run go version: %w", err)
	}
	fields := strings.Fields(strings.TrimSpace(string(output)))
	if len(fields) != 4 || fields[0] != "go" || fields[1] != "version" || fields[2] != expected || fields[3] != "linux/amd64" {
		return "", fmt.Errorf("Go binary reported an unexpected version")
	}
	return fields[2], nil
}

func (manager *Manager) activate(goRoot string) error {
	if err := ensureRealDirectories(manager.dataHome, filepath.Dir(manager.root), manager.root); err != nil {
		return fmt.Errorf("create managed Go root: %w", err)
	}
	if err := unix.Renameat2(unix.AT_FDCWD, goRoot, unix.AT_FDCWD, manager.current, unix.RENAME_NOREPLACE); err != nil {
		return fmt.Errorf("activate Go toolchain: %w", err)
	}
	if err := ensureRealDirectories(filepath.Dir(manager.activation)); err != nil {
		return fmt.Errorf("create Go activation directory: %w", err)
	}
	if err := createLinkNoReplace(filepath.Join(manager.current, "bin", "go"), manager.activation); err != nil {
		return fmt.Errorf("activate Go: %w", err)
	}
	if err := createLinkNoReplace(filepath.Join(manager.current, "bin", "gofmt"), manager.gofmtLink); err != nil {
		return fmt.Errorf("activate gofmt: %w", err)
	}
	return nil
}

func createLinkNoReplace(target, destination string) error {
	temporary, err := os.CreateTemp(filepath.Dir(destination), ".go-link-")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	if err := temporary.Close(); err != nil {
		os.Remove(temporaryPath)
		return err
	}
	if err := os.Remove(temporaryPath); err != nil {
		return err
	}
	defer os.Remove(temporaryPath)
	if err := os.Symlink(target, temporaryPath); err != nil {
		return err
	}
	return unix.Renameat2(unix.AT_FDCWD, temporaryPath, unix.AT_FDCWD, destination, unix.RENAME_NOREPLACE)
}

func ensureRealDirectories(paths ...string) error {
	for _, path := range paths {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		current := string(filepath.Separator)
		for _, part := range strings.Split(strings.TrimPrefix(absolute, current), string(filepath.Separator)) {
			if part == "" {
				continue
			}
			current = filepath.Join(current, part)
			info, err := os.Lstat(current)
			if errors.Is(err, os.ErrNotExist) {
				if err := os.Mkdir(current, 0o700); err != nil {
					return err
				}
				info, err = os.Lstat(current)
			}
			if err != nil {
				return err
			}
			if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				return fmt.Errorf("%w: directory path is not real", ErrSafety)
			}
		}
	}
	return nil
}

func supportedPlatform() error {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("%w: Go bootstrap requires Linux amd64", ErrSafety)
	}
	if os.Geteuid() == 0 {
		return fmt.Errorf("%w: Go bootstrap refuses root", ErrSafety)
	}
	command := exec.Command("getconf", "GNU_LIBC_VERSION")
	if err := command.Run(); err != nil {
		return fmt.Errorf("%w: glibc is required", ErrSafety)
	}
	return nil
}

func validVersion(value string) bool {
	if !strings.HasPrefix(value, "go") || len(value) < 5 {
		return false
	}
	for _, character := range strings.TrimPrefix(value, "go") {
		if (character < '0' || character > '9') && character != '.' {
			return false
		}
	}
	return true
}

func validSHA256(value string) bool {
	if len(value) != 64 || value != strings.ToLower(value) {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func validateRedirect(request *http.Request, _ []*http.Request) error {
	if request.URL.Scheme != "https" || request.URL.Port() != "" || request.URL.User != nil {
		return fmt.Errorf("Go download redirect is not approved")
	}
	switch strings.ToLower(request.URL.Hostname()) {
	case "go.dev", "dl.google.com":
		return nil
	default:
		return fmt.Errorf("Go download redirect is not approved")
	}
}

type downloadProgress struct {
	manager *Manager
	current int64
	total   int64
}

func (progress *downloadProgress) Write(data []byte) (int, error) {
	progress.current += int64(len(data))
	progress.manager.emit("fetch", "downloading", progress.current, progress.total)
	return len(data), nil
}

func (manager *Manager) emit(stage, status string, current, total int64) {
	if manager.progress != nil {
		manager.progress(Progress{Stage: stage, Status: status, Current: current, Total: total})
	}
}

type lifecycleLock struct{ file *os.File }

func (manager *Manager) acquireLock() (*lifecycleLock, error) {
	fd, err := unix.Open(manager.lockPath, unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("%w: open Go lifecycle lock: %v", ErrSafety, err)
	}
	file := os.NewFile(uintptr(fd), manager.lockPath)
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("%w: another Go bootstrap is active", ErrSafety)
	}
	return &lifecycleLock{file: file}, nil
}

func (lock *lifecycleLock) release() {
	_ = unix.Flock(int(lock.file.Fd()), unix.LOCK_UN)
	_ = lock.file.Close()
}
