package workspace

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

var ErrSafety = errors.New("safety blocked")

type Config struct {
	Home         string
	DataHome     string
	PayloadRoot  string
	ManifestPath string
	LockPath     string
	Progress     func(Progress)
}

type Progress struct {
	Stage   string `json:"stage"`
	Status  string `json:"status"`
	Current int64  `json:"current"`
	Total   int64  `json:"total"`
	Item    string `json:"item"`
}

type Result struct {
	Workspace string
}

type InstallationState string

const (
	StateAbsent    InstallationState = "absent"
	StateInstalled InstallationState = "installed"
	StatePartial   InstallationState = "partial"
	StateDrifted   InstallationState = "drifted"
)

type Manager struct {
	home             string
	dataHome         string
	payloadRoot      string
	manifestPath     string
	workspace        string
	defaultWorkspace string
	stageRoot        string
	launcher         string
	desktop          string
	lockPath         string
	opencodePath     string
	platformCheck    func() error
	progress         func(Progress)
}

type manifestEntry struct {
	path   string
	digest string
	mode   os.FileMode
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
	payloadRoot, err := filepath.Abs(config.PayloadRoot)
	if err != nil || config.PayloadRoot == "" {
		return nil, fmt.Errorf("resolve bundled payload")
	}
	manifestPath, err := filepath.Abs(config.ManifestPath)
	if err != nil || config.ManifestPath == "" {
		return nil, fmt.Errorf("resolve bundled manifest")
	}
	home, err = filepath.Abs(home)
	if err != nil {
		return nil, fmt.Errorf("resolve home: %w", err)
	}
	dataHome, err = filepath.Abs(dataHome)
	if err != nil {
		return nil, fmt.Errorf("resolve data home: %w", err)
	}
	lockPath := config.LockPath
	if lockPath == "" {
		runtimeRoot := os.Getenv("XDG_RUNTIME_DIR")
		if runtimeRoot == "" || !filepath.IsAbs(runtimeRoot) {
			runtimeRoot = "/tmp"
		}
		lockPath = filepath.Join(runtimeRoot, fmt.Sprintf("omyaipc-workspace-%d.lock", os.Getuid()))
	}
	lockPath, err = filepath.Abs(lockPath)
	if err != nil {
		return nil, fmt.Errorf("resolve lifecycle lock: %w", err)
	}
	defaultWorkspace := filepath.Join(dataHome, "omyaipc", "workspace")
	return &Manager{
		home:             home,
		dataHome:         dataHome,
		payloadRoot:      payloadRoot,
		manifestPath:     manifestPath,
		workspace:        defaultWorkspace,
		defaultWorkspace: defaultWorkspace,
		stageRoot:        dataHome,
		launcher:         filepath.Join(home, ".local", "bin", "omyaipc"),
		desktop:          filepath.Join(dataHome, "applications", "org.opentsc.OMyAIPC.desktop"),
		lockPath:         lockPath,
		platformCheck:    defaultPlatformCheck,
		progress:         config.Progress,
	}, nil
}

func (manager *Manager) DefaultWorkspace() string {
	return manager.defaultWorkspace
}

func (manager *Manager) HomeDirectory() string {
	return manager.home
}

func (manager *Manager) DesktopEntryPath() string {
	return manager.desktop
}

func (manager *Manager) WithProgress(progress func(Progress)) *Manager {
	clone := *manager
	clone.progress = progress
	return &clone
}

func (manager *Manager) WorkspaceForParent(parent string) (string, error) {
	resolved, err := resolveExistingDirectory(parent)
	if err != nil {
		return "", fmt.Errorf("%w: selected installation directory is invalid: %v", ErrSafety, err)
	}
	return filepath.Join(resolved, "OMyAIPC"), nil
}

func (manager *Manager) WithWorkspace(workspacePath string) (*Manager, error) {
	if workspacePath == "" || strings.ContainsAny(workspacePath, "\x00\n\r\t") {
		return nil, fmt.Errorf("%w: installation target is invalid", ErrSafety)
	}
	workspacePath, err := filepath.Abs(workspacePath)
	if err != nil {
		return nil, fmt.Errorf("%w: resolve installation target: %v", ErrSafety, err)
	}
	workspacePath = filepath.Clean(workspacePath)
	clone := *manager
	clone.workspace = workspacePath
	if workspacePath == manager.defaultWorkspace {
		clone.stageRoot = manager.dataHome
		return &clone, nil
	}
	parent, err := resolveExistingDirectory(filepath.Dir(workspacePath))
	if err != nil {
		return nil, fmt.Errorf("%w: selected installation directory is invalid: %v", ErrSafety, err)
	}
	resolvedTarget := filepath.Join(parent, filepath.Base(workspacePath))
	if resolvedTarget != workspacePath {
		return nil, fmt.Errorf("%w: installation target changed while resolving its parent", ErrSafety)
	}
	clone.stageRoot = parent
	return &clone, nil
}

func resolveExistingDirectory(path string) (string, error) {
	if path == "" || strings.ContainsAny(path, "\x00\n\r\t") {
		return "", fmt.Errorf("directory path is empty or contains control characters")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("selected path is not a real directory")
	}
	return resolved, nil
}

func (manager *Manager) InspectInstall() (string, error) {
	return manager.inspectInstallWithHosts("", true, "", true)
}

func (manager *Manager) InspectInstallWithoutHost() (string, error) {
	return manager.inspectInstallWithHosts("", false, "", true)
}

func (manager *Manager) InspectInstallWithoutHosts() (string, error) {
	return manager.inspectInstallWithHosts("", false, "", false)
}

func (manager *Manager) InspectInstallWithHost(opencodePath string) (string, error) {
	return manager.inspectInstallWithHosts(opencodePath, true, "", true)
}

func (manager *Manager) InspectInstallWithHosts(opencodePath, goPath string) (string, error) {
	return manager.inspectInstallWithHosts(opencodePath, true, goPath, true)
}

func (manager *Manager) inspectInstallWithHosts(opencodePath string, requireOpenCode bool, goPath string, requireGo bool) (string, error) {
	lock, err := manager.acquireLock()
	if err != nil {
		return "", err
	}
	defer lock.release()
	return manager.inspectInstall(opencodePath, requireOpenCode, goPath, requireGo)
}
func (manager *Manager) InstallationState() InstallationState {
	state := manager.installationState()
	if state != StatePartial || manager.workspace != manager.defaultWorkspace {
		return state
	}
	discovered, ok := manager.workspaceFromDesktopEntry()
	if !ok || discovered == manager.defaultWorkspace {
		return state
	}
	scoped, err := manager.WithWorkspace(discovered)
	if err != nil {
		return state
	}
	return scoped.installationState()
}

func (manager *Manager) InstallationStateAt(workspacePath string) InstallationState {
	scoped, err := manager.WithWorkspace(workspacePath)
	if err != nil {
		return StatePartial
	}
	return scoped.installationState()
}

func (manager *Manager) installationState() InstallationState {
	present := 0
	for _, target := range []string{manager.workspace, manager.launcher, manager.desktop} {
		if _, err := os.Lstat(target); err == nil {
			present++
		} else if !errors.Is(err, os.ErrNotExist) {
			return StatePartial
		}
	}
	if present == 0 {
		return StateAbsent
	}
	if present != 3 {
		return StatePartial
	}
	entries, err := loadManifest(manager.manifestPath)
	if err != nil || verifyPayload(manager.workspace, entries) != nil {
		return StateDrifted
	}
	opencodePath, err := resolveExecutable("opencode")
	if err != nil {
		return StateDrifted
	}
	if !matchesExactFile(manager.launcher, manager.launcherContent(opencodePath), 0o755) {
		return StateDrifted
	}
	if !matchesExactFile(manager.desktop, manager.desktopContent(), 0o644) {
		return StateDrifted
	}
	return StateInstalled
}

func (manager *Manager) workspaceFromDesktopEntry() (string, bool) {
	content, err := os.ReadFile(manager.desktop)
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(content), "\n") {
		const prefix = "X-OMyAIPC-Workspace="
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		workspacePath, err := url.QueryUnescape(strings.TrimPrefix(line, prefix))
		return workspacePath, err == nil && filepath.IsAbs(workspacePath)
	}
	return "", false
}

func (manager *Manager) Install(ctx context.Context, expectedFingerprint string) (Result, error) {
	return manager.install(ctx, expectedFingerprint, "", "")
}

func (manager *Manager) InstallWithHost(ctx context.Context, expectedFingerprint, opencodePath string) (Result, error) {
	if opencodePath == "" {
		return Result{}, fmt.Errorf("%w: OpenCode host path is empty", ErrSafety)
	}
	return manager.install(ctx, expectedFingerprint, opencodePath, "")
}

func (manager *Manager) InstallWithHosts(ctx context.Context, expectedFingerprint, opencodePath, goPath string) (Result, error) {
	if opencodePath == "" || goPath == "" {
		return Result{}, fmt.Errorf("%w: workspace host path is empty", ErrSafety)
	}
	return manager.install(ctx, expectedFingerprint, opencodePath, goPath)
}

func (manager *Manager) install(ctx context.Context, expectedFingerprint, opencodePath, goPath string) (Result, error) {
	lock, err := manager.acquireLock()
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	manager.emit("check", "running", 0, 0, "Linux, OpenCode, Go, and managed targets")
	entries, err := manager.inspectInstallEntries(opencodePath, true, goPath, true)
	if err != nil {
		return Result{}, err
	}
	fingerprint := manifestFingerprint(entries)
	if expectedFingerprint == "" || fingerprint != expectedFingerprint {
		return Result{}, fmt.Errorf("%w: bundled payload changed after preview", ErrSafety)
	}
	manager.emit("check", "complete", 0, 0, "Installation preconditions passed")

	if err := ensureDirectories(manager.stageRoot); err != nil {
		return Result{}, fmt.Errorf("create workspace staging parent: %w", err)
	}
	stage, err := os.MkdirTemp(manager.stageRoot, ".omyaipc-workspace-stage-")
	if err != nil {
		return Result{}, fmt.Errorf("create workspace stage: %w", err)
	}
	defer os.RemoveAll(stage)

	manager.emit("copy", "running", 0, int64(len(entries)), "Bundled public workspace")
	if err := copyPayload(ctx, manager.payloadRoot, stage, entries, manager.progress); err != nil {
		return Result{}, err
	}
	manager.emit("copy", "complete", int64(len(entries)), int64(len(entries)), "Workspace files copied")
	manager.emit("verify", "running", 0, 0, "Installed workspace SHA-256 and file modes")
	if err := verifyPayload(stage, entries); err != nil {
		return Result{}, fmt.Errorf("verify staged workspace: %w", err)
	}
	manager.emit("verify", "complete", 0, 0, "Installed workspace verified")

	manager.emit("activate", "running", 0, 0, "OMyAIPC launcher and application entry")
	if err := manager.activate(stage); err != nil {
		return Result{}, err
	}
	manager.emit("activate", "complete", 0, 0, "OMyAIPC is ready")
	return Result{Workspace: manager.workspace}, nil
}
func (manager *Manager) inspectInstall(opencodePath string, requireOpenCode bool, goPath string, requireGo bool) (string, error) {
	entries, err := manager.inspectInstallEntries(opencodePath, requireOpenCode, goPath, requireGo)
	if err != nil {
		return "", err
	}
	return manifestFingerprint(entries), nil
}

func (manager *Manager) inspectInstallEntries(opencodePath string, requireOpenCode bool, goPath string, requireGo bool) ([]manifestEntry, error) {
	if err := manager.platformCheck(); err != nil {
		return nil, err
	}
	if manager.workspace != manager.defaultWorkspace {
		if err := unix.Access(manager.stageRoot, unix.W_OK|unix.X_OK); err != nil {
			return nil, fmt.Errorf("%w: selected installation directory is not writable", ErrSafety)
		}
	}
	if requireOpenCode {
		if opencodePath == "" {
			opencodePath = "opencode"
		}
		resolved, err := resolveExecutable(opencodePath)
		if err != nil {
			return nil, fmt.Errorf("%w: OpenCode CLI is required to open the installed workspace", ErrSafety)
		}
		manager.opencodePath = resolved
	} else {
		manager.opencodePath = ""
	}
	if requireGo {
		if goPath == "" {
			goPath = "go"
		}
		if _, err := resolveExecutable(goPath); err != nil {
			return nil, fmt.Errorf("%w: Go is required by the installed OMyAIPC workspace", ErrSafety)
		}
	}
	entries, err := loadManifest(manager.manifestPath)
	if err != nil {
		return nil, fmt.Errorf("%w: bundled manifest is invalid: %v", ErrSafety, err)
	}
	if err := verifyPayload(manager.payloadRoot, entries); err != nil {
		return nil, fmt.Errorf("%w: bundled payload is invalid: %v", ErrSafety, err)
	}
	for name, target := range map[string]string{
		"OMyAIPC workspace":     manager.workspace,
		"OMyAIPC launcher":      manager.launcher,
		"OMyAIPC desktop entry": manager.desktop,
	} {
		if _, err := os.Lstat(target); err == nil {
			return nil, fmt.Errorf("%w: %s already exists", ErrSafety, name)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("inspect %s: %w", name, err)
		}
	}
	return entries, nil
}
func (manager *Manager) activate(stage string) error {
	if err := ensureDirectories(filepath.Dir(manager.workspace)); err != nil {
		return fmt.Errorf("create managed workspace parent: %w", err)
	}
	if err := ensureDirectories(filepath.Dir(manager.launcher)); err != nil {
		return fmt.Errorf("create launcher parent: %w", err)
	}
	if err := ensureDirectories(filepath.Dir(manager.desktop)); err != nil {
		return fmt.Errorf("create applications directory: %w", err)
	}
	if err := unix.Renameat2(unix.AT_FDCWD, stage, unix.AT_FDCWD, manager.workspace, unix.RENAME_NOREPLACE); err != nil {
		return fmt.Errorf("activate OMyAIPC workspace: %w", err)
	}
	if err := writeExclusive(manager.launcher, manager.launcherContent(manager.opencodePath), 0o755); err != nil {
		return fmt.Errorf("create OMyAIPC launcher: %w", err)
	}
	if err := writeExclusive(manager.desktop, manager.desktopContent(), 0o644); err != nil {
		return fmt.Errorf("create OMyAIPC desktop entry: %w", err)
	}
	return nil
}

func loadManifest(path string) ([]manifestEntry, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("manifest is not a real regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var entries []manifestEntry
	seen := make(map[string]bool)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "  ", 2)
		metadata := strings.Fields(parts[0])
		if len(parts) != 2 || len(metadata) != 2 || len(metadata[0]) != 64 {
			return nil, fmt.Errorf("invalid manifest line")
		}
		if _, err := hex.DecodeString(metadata[0]); err != nil {
			return nil, fmt.Errorf("invalid manifest digest")
		}
		modeValue, err := strconv.ParseUint(metadata[1], 8, 32)
		if err != nil || modeValue == 0 || modeValue&^uint64(0o777) != 0 {
			return nil, fmt.Errorf("invalid manifest mode")
		}
		relative := filepath.Clean(filepath.FromSlash(parts[1]))
		if relative == "." || filepath.IsAbs(relative) || strings.Contains(parts[1], "\\") || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("invalid manifest path")
		}
		if seen[relative] {
			return nil, fmt.Errorf("duplicate manifest path")
		}
		seen[relative] = true
		entries = append(entries, manifestEntry{path: relative, digest: metadata[0], mode: os.FileMode(modeValue)})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("manifest is empty")
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].path < entries[j].path })
	return entries, nil
}

func manifestFingerprint(entries []manifestEntry) string {
	hasher := sha256.New()
	for _, entry := range entries {
		_, _ = fmt.Fprintf(hasher, "%s %04o  %s\n", entry.digest, entry.mode.Perm(), filepath.ToSlash(entry.path))
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func verifyPayload(root string, entries []manifestEntry) error {
	expected := make(map[string]manifestEntry, len(entries))
	for _, entry := range entries {
		expected[entry.path] = entry
	}
	seen := make(map[string]bool, len(entries))
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink is forbidden")
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("non-regular payload entry")
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		want, ok := expected[relative]
		if !ok {
			return fmt.Errorf("unexpected payload file %s", filepath.ToSlash(relative))
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode().Perm() != want.mode.Perm() {
			return fmt.Errorf("payload mode mismatch for %s", filepath.ToSlash(relative))
		}
		digest, err := fileDigest(path)
		if err != nil {
			return err
		}
		if digest != want.digest {
			return fmt.Errorf("payload digest mismatch for %s", filepath.ToSlash(relative))
		}
		seen[relative] = true
		return nil
	})
	if err != nil {
		return err
	}
	if len(seen) != len(expected) {
		return fmt.Errorf("payload is missing manifest files")
	}
	return nil
}

func copyPayload(ctx context.Context, source, destination string, entries []manifestEntry, progress func(Progress)) error {
	for index, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		sourcePath := filepath.Join(source, entry.path)
		info, err := os.Lstat(sourcePath)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("inspect bundled file %s", filepath.ToSlash(entry.path))
		}
		destinationPath := filepath.Join(destination, entry.path)
		if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
			return fmt.Errorf("create staged directory: %w", err)
		}
		if info.Mode().Perm() != entry.mode.Perm() {
			return fmt.Errorf("bundled file mode changed for %s", filepath.ToSlash(entry.path))
		}
		if err := copyFile(sourcePath, destinationPath, entry.mode.Perm()); err != nil {
			return fmt.Errorf("copy bundled file %s: %w", filepath.ToSlash(entry.path), err)
		}
		if progress != nil {
			progress(Progress{Stage: "copy", Status: "running", Current: int64(index + 1), Total: int64(len(entries)), Item: filepath.ToSlash(entry.path)})
		}
	}
	return nil
}

func copyFile(source, destination string, mode os.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if err := output.Chmod(mode); err != nil {
		output.Close()
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func fileDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func ensureDirectories(path string) error {
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) {
		return fmt.Errorf("directory path is not absolute")
	}
	current := string(filepath.Separator)
	for _, component := range strings.Split(strings.TrimPrefix(path, string(filepath.Separator)), string(filepath.Separator)) {
		if component == "" {
			continue
		}
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(current, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
				return err
			}
			info, err = os.Lstat(current)
		}
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("directory path contains a non-directory or symlink")
		}
	}
	return nil
}

func writeExclusive(path string, data []byte, mode os.FileMode) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".omyaipc-write-")
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer os.Remove(temporary)
	if err := file.Chmod(mode); err != nil {
		file.Close()
		return err
	}
	_, writeErr := file.Write(data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := unix.Renameat2(unix.AT_FDCWD, temporary, unix.AT_FDCWD, path, unix.RENAME_NOREPLACE); err != nil {
		return err
	}
	return nil
}

func resolveExecutable(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	return filepath.Abs(path)
}

func matchesExactFile(path string, expected []byte, mode os.FileMode) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != mode.Perm() {
		return false
	}
	content, err := os.ReadFile(path)
	return err == nil && bytes.Equal(content, expected)
}

func (manager *Manager) launcherContent(opencodePath string) []byte {
	return []byte("#!/bin/sh\nexec " + shellQuote(opencodePath) + " " + shellQuote(manager.workspace) + " \"$@\"\n")
}

func (manager *Manager) desktopContent() []byte {
	icon := filepath.Join(manager.workspace, "cmd", "installer", "frontend", "dist", "icon.png")
	workspaceMarker := url.QueryEscape(manager.workspace)
	return []byte(fmt.Sprintf("[Desktop Entry]\nType=Application\nName=OMyAIPC\nComment=Open the installed OMyAIPC workspace\nExec=%s\nIcon=%s\nTerminal=true\nCategories=Development;\nX-OMyAIPC-Workspace=%s\n", desktopQuote(manager.launcher), desktopValue(icon), workspaceMarker))
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func desktopQuote(value string) string {
	replacer := strings.NewReplacer("%", "%%", "\\", "\\\\", "\"", "\\\"", "`", "\\`", "$", "\\$")
	return "\"" + replacer.Replace(value) + "\""
}

func desktopValue(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "\n", "\\n", "\r", "\\r", "\t", "\\t")
	return replacer.Replace(value)
}

func defaultPlatformCheck() error {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("%w: Linux amd64 is required", ErrSafety)
	}
	if os.Geteuid() == 0 {
		return fmt.Errorf("%w: root execution is forbidden", ErrSafety)
	}
	if output, err := exec.Command("getconf", "GNU_LIBC_VERSION").Output(); err != nil || !strings.HasPrefix(string(output), "glibc ") {
		return fmt.Errorf("%w: glibc is required", ErrSafety)
	}
	return nil
}

func (manager *Manager) emit(stage, status string, current, total int64, item string) {
	if manager.progress != nil {
		manager.progress(Progress{Stage: stage, Status: status, Current: current, Total: total, Item: item})
	}
}

type lifecycleLock struct {
	file *os.File
}

func (manager *Manager) acquireLock() (*lifecycleLock, error) {
	fd, err := unix.Open(manager.lockPath, unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("%w: open lifecycle lock: %v", ErrSafety, err)
	}
	file := os.NewFile(uintptr(fd), manager.lockPath)
	closeWithError := func(cause error) (*lifecycleLock, error) {
		_ = file.Close()
		return nil, cause
	}
	var info unix.Stat_t
	if err := unix.Fstat(fd, &info); err != nil {
		return closeWithError(fmt.Errorf("%w: inspect lifecycle lock: %v", ErrSafety, err))
	}
	if info.Mode&unix.S_IFMT != unix.S_IFREG || info.Uid != uint32(os.Getuid()) || info.Mode&0o077 != 0 {
		return closeWithError(fmt.Errorf("%w: lifecycle lock is not a private regular file", ErrSafety))
	}
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
			return closeWithError(fmt.Errorf("%w: another OMyAIPC install is active", ErrSafety))
		}
		return closeWithError(fmt.Errorf("%w: acquire lifecycle lock: %v", ErrSafety, err))
	}
	return &lifecycleLock{file: file}, nil
}

func (lock *lifecycleLock) release() {
	_ = unix.Flock(int(lock.file.Fd()), unix.LOCK_UN)
	_ = lock.file.Close()
}
