package opencode

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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
	}
	procRoot := config.ProcRoot
	if procRoot == "" {
		procRoot = "/proc"
	}
	desktopPath := config.DesktopPath
	if desktopPath == "" {
		desktopPath = filepath.Join(string(filepath.Separator), "opt", "OpenCode", "ai.opencode.desktop")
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
	}, nil
}

func (manager *Manager) Install(ctx context.Context, requested string) (OperationResult, error) {
	if err := manager.checkSafety(); err != nil {
		return OperationResult{}, err
	}
	if exists, err := pathExists(manager.current); err != nil {
		return OperationResult{}, fmt.Errorf("inspect managed current: %w", err)
	} else if exists {
		return OperationResult{}, fmt.Errorf("%w: install requires no managed current", ErrSafety)
	}
	if exists, err := pathExists(manager.previous); err != nil {
		return OperationResult{}, fmt.Errorf("inspect managed previous: %w", err)
	} else if exists {
		return OperationResult{}, fmt.Errorf("%w: install requires no managed previous", ErrSafety)
	}
	if exists, err := pathExists(manager.state); err != nil {
		return OperationResult{}, fmt.Errorf("inspect managed state: %w", err)
	} else if exists {
		return OperationResult{}, fmt.Errorf("%w: install requires no managed state", ErrSafety)
	}
	if exists, err := pathExists(manager.activation); err != nil {
		return OperationResult{}, fmt.Errorf("inspect activation: %w", err)
	} else if exists {
		return OperationResult{}, fmt.Errorf("%w: install requires no managed activation", ErrSafety)
	}
	release, err := manager.stageRelease(ctx, requested)
	if err != nil {
		return OperationResult{}, err
	}
	defer os.RemoveAll(release.root)
	if err := manager.commitInstall(ctx, release); err != nil {
		return OperationResult{}, err
	}
	return OperationResult{Version: release.version, Digest: release.digest}, nil
}

func (manager *Manager) Upgrade(ctx context.Context, requested string) (OperationResult, error) {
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
