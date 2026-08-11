package opencode

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var ErrSafety = errors.New("safety blocked")

const (
	defaultAPIBase = "https://api.github.com"
	managedOwner   = "omyaipc"
	managedTool    = "opencode"
)

type Config struct {
	Home        string
	DataHome    string
	APIBase     string
	HTTPClient  *http.Client
	ProcRoot    string
	DesktopPath string
	LockPath    string
	Proxy       func(*http.Request) (*url.URL, error)
	Progress    func(Progress)
}

type Progress struct {
	Stage   string `json:"stage"`
	Status  string `json:"status"`
	Current int64  `json:"current"`
	Total   int64  `json:"total"`
}

type Manager struct {
	home        string
	dataHome    string
	apiBase     string
	httpClient  *http.Client
	procRoot    string
	desktopPath string
	root        string
	current     string
	previous    string
	state       string
	activation  string
	lockPath    string
	progress    func(Progress)
}

type OperationResult struct {
	Version string
	Digest  string
}

type stagedRelease struct {
	version string
	digest  string
	path    string
	root    string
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
	apiBase := strings.TrimRight(config.APIBase, "/")
	if apiBase == "" {
		apiBase = defaultAPIBase
	}
	client := config.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 90 * time.Second, CheckRedirect: validateRedirect}
		if config.Proxy != nil {
			transport, ok := http.DefaultTransport.(*http.Transport)
			if !ok {
				return nil, fmt.Errorf("configure proxy: default HTTP transport is unavailable")
			}
			cloned := transport.Clone()
			cloned.Proxy = config.Proxy
			client.Transport = cloned
		}
	}
	procRoot := config.ProcRoot
	if procRoot == "" {
		procRoot = "/proc"
	}
	desktopPath := config.DesktopPath
	if desktopPath == "" {
		desktopPath = filepath.Join(string(filepath.Separator), "opt", "OpenCode", "ai.opencode.desktop")
	}
	lockPath := config.LockPath
	if lockPath == "" {
		runtimeRoot := os.Getenv("XDG_RUNTIME_DIR")
		if runtimeRoot == "" || !filepath.IsAbs(runtimeRoot) {
			runtimeRoot = "/tmp"
		}
		lockPath = filepath.Join(runtimeRoot, fmt.Sprintf("omyaipc-opencode-%d.lock", os.Getuid()))
	}
	lockPath, err = filepath.Abs(lockPath)
	if err != nil {
		return nil, fmt.Errorf("resolve lifecycle lock: %w", err)
	}
	root := filepath.Join(dataHome, managedOwner, managedTool)
	return &Manager{
		home:        home,
		dataHome:    dataHome,
		apiBase:     apiBase,
		httpClient:  client,
		procRoot:    procRoot,
		desktopPath: desktopPath,
		root:        root,
		current:     filepath.Join(root, "current", managedTool),
		previous:    filepath.Join(root, "previous", managedTool),
		state:       filepath.Join(root, "state.json"),
		activation:  filepath.Join(home, ".local", "bin", managedTool),
		lockPath:    lockPath,
		progress:    config.Progress,
	}, nil
}

func (manager *Manager) ActivationPath() string {
	return manager.activation
}

func (manager *Manager) WithProgress(progress func(Progress)) *Manager {
	clone := *manager
	clone.progress = progress
	return &clone
}

func (manager *Manager) Install(ctx context.Context, requested string) (OperationResult, error) {
	lock, err := manager.acquireLifecycleLock()
	if err != nil {
		return OperationResult{}, err
	}
	defer lock.release()
	manager.reportProgress("check", "running", 0, 0)
	if err := manager.inspectInstall(); err != nil {
		return OperationResult{}, err
	}
	manager.reportProgress("check", "complete", 1, 1)
	release, err := manager.stageRelease(ctx, requested)
	if err != nil {
		return OperationResult{}, err
	}
	defer os.RemoveAll(release.root)
	manager.reportProgress("activate", "running", 0, 1)
	if err := manager.commitInstall(ctx, release); err != nil {
		return OperationResult{}, err
	}
	manager.reportProgress("activate", "complete", 1, 1)
	return OperationResult{Version: release.version, Digest: release.digest}, nil
}

func (manager *Manager) InspectInstall() error {
	lock, err := manager.acquireLifecycleLock()
	if err != nil {
		return err
	}
	defer lock.release()
	return manager.inspectInstall()
}

func (manager *Manager) inspectInstall() error {
	if err := manager.checkSafety(); err != nil {
		return err
	}
	for _, target := range []struct {
		path string
		name string
	}{
		{manager.current, "managed current"},
		{manager.previous, "managed previous"},
		{manager.state, "managed state"},
		{manager.activation, "managed activation"},
	} {
		if exists, err := pathExists(target.path); err != nil {
			return fmt.Errorf("inspect %s: %w", target.name, err)
		} else if exists {
			return fmt.Errorf("%w: install requires no %s", ErrSafety, target.name)
		}
	}
	return nil
}

func (manager *Manager) reportProgress(stage, status string, current, total int64) {
	if manager.progress != nil {
		manager.progress(Progress{Stage: stage, Status: status, Current: current, Total: total})
	}
}

func (manager *Manager) Upgrade(ctx context.Context, requested string) (OperationResult, error) {
	lock, err := manager.acquireLifecycleLock()
	if err != nil {
		return OperationResult{}, err
	}
	defer lock.release()
	if err := manager.checkSafety(); err != nil {
		return OperationResult{}, err
	}
	oldVersion, err := verifyBinary(ctx, manager.current, "")
	if err != nil {
		return OperationResult{}, fmt.Errorf("verify managed current: %w", err)
	}
	release, err := manager.stageRelease(ctx, requested)
	if err != nil {
		return OperationResult{}, err
	}
	defer os.RemoveAll(release.root)
	if err := manager.commitUpgrade(ctx, release, oldVersion); err != nil {
		return OperationResult{}, err
	}
	return OperationResult{Version: release.version, Digest: release.digest}, nil
}

func (manager *Manager) Rollback(ctx context.Context) (string, error) {
	lock, err := manager.acquireLifecycleLock()
	if err != nil {
		return "", err
	}
	defer lock.release()
	if err := manager.checkSafety(); err != nil {
		return "", err
	}
	currentVersion, err := verifyBinary(ctx, manager.current, "")
	if err != nil {
		return "", fmt.Errorf("verify managed current: %w", err)
	}
	previousVersion, err := verifyBinary(ctx, manager.previous, "")
	if err != nil {
		return "", fmt.Errorf("verify managed previous: %w", err)
	}
	if err := manager.commitRollback(ctx, currentVersion, previousVersion); err != nil {
		return "", err
	}
	return previousVersion, nil
}

func (manager *Manager) Uninstall(ctx context.Context) error {
	lock, err := manager.acquireLifecycleLock()
	if err != nil {
		return err
	}
	defer lock.release()
	if err := manager.checkSafety(); err != nil {
		return err
	}
	if exists, err := pathExists(manager.root); err != nil {
		return fmt.Errorf("inspect managed root: %w", err)
	} else if exists {
		if err := ensureDirectory(manager.root); err != nil {
			return fmt.Errorf("inspect managed root: %w", err)
		}
	}
	if exists, err := pathExists(manager.activation); err != nil {
		return fmt.Errorf("inspect activation: %w", err)
	} else if exists {
		if err := os.Remove(manager.activation); err != nil {
			return fmt.Errorf("remove managed activation: %w", err)
		}
	}
	if err := os.RemoveAll(manager.root); err != nil {
		return fmt.Errorf("remove managed root: %w", err)
	}
	return nil
}

func (manager *Manager) ensureManagedRoot() error {
	if err := ensureDirectoryPath(manager.dataHome, 0o700); err != nil {
		return fmt.Errorf("create XDG data home: %w", err)
	}
	if err := ensureDirectoryPath(filepath.Dir(manager.root), 0o700); err != nil {
		return fmt.Errorf("create managed owner directory: %w", err)
	}
	if err := ensureDirectoryPath(manager.root, 0o700); err != nil {
		return fmt.Errorf("create managed root: %w", err)
	}
	return nil
}

func pathExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func ensureDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("path is not a managed directory")
	}
	return nil
}

func supportedPlatform() error {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("%w: Linux amd64 is required", ErrSafety)
	}
	if os.Geteuid() == 0 {
		return fmt.Errorf("%w: root execution is forbidden", ErrSafety)
	}
	for _, loader := range []string{"/lib64/ld-linux-x86-64.so.2", "/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2", "/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2"} {
		if _, err := os.Stat(loader); err == nil {
			return nil
		}
	}
	return fmt.Errorf("%w: glibc is required", ErrSafety)
}
