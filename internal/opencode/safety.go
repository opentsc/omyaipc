package opencode

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (manager *Manager) checkSafety() error {
	if err := supportedPlatform(); err != nil {
		return err
	}
	if _, err := os.Lstat(manager.desktopPath); err == nil {
		return fmt.Errorf("%w: OpenCode Desktop is present", ErrSafety)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect Desktop path: %w", err)
	}
	if err := manager.activeProcess(); err != nil {
		return err
	}
	if err := manager.validateManagedTree(); err != nil {
		return err
	}
	if exists, err := pathExists(manager.activation); err != nil {
		return fmt.Errorf("inspect activation: %w", err)
	} else if exists {
		managed, err := manager.managedActivation()
		if err != nil {
			return err
		}
		if !managed {
			return fmt.Errorf("%w: activation is not the managed current symlink", ErrSafety)
		}
	}
	return nil
}

func (manager *Manager) activeProcess() error {
	entries, err := os.ReadDir(manager.procRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("inspect process root: %w", err)
	}
	self := strconv.Itoa(os.Getpid())
	uid := strconv.Itoa(os.Getuid())
	for _, entry := range entries {
		if entry.Name() == self || !isPID(entry.Name()) {
			continue
		}
		pidRoot := filepath.Join(manager.procRoot, entry.Name())
		status, err := os.ReadFile(filepath.Join(pidRoot, "status"))
		if err != nil {
			continue
		}
		if !sameUID(status, uid) {
			continue
		}
		executable, err := os.Readlink(filepath.Join(pidRoot, "exe"))
		if err != nil {
			continue
		}
		commandLine, _ := os.ReadFile(filepath.Join(pidRoot, "cmdline"))
		name := strings.ToLower(filepath.Base(executable))
		if name == "opencode" || strings.Contains(name, "opencode") || bytesContain(commandLine, "opencode") {
			return fmt.Errorf("%w: active OpenCode process pid %s", ErrSafety, entry.Name())
		}
	}
	return nil
}

func isPID(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func sameUID(status []byte, uid string) bool {
	for _, line := range strings.Split(string(status), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "Uid:" {
			return fields[1] == uid
		}
	}
	return false
}

func bytesContain(data []byte, value string) bool {
	return strings.Contains(string(data), value)
}

func (manager *Manager) managedActivation() (bool, error) {
	info, err := os.Lstat(manager.activation)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("inspect activation: %w", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return false, nil
	}
	target, err := os.Readlink(manager.activation)
	if err != nil {
		return false, fmt.Errorf("read activation: %w", ErrSafety)
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(manager.activation), target)
	}
	return filepath.Clean(target) == filepath.Clean(manager.current), nil
}

func (manager *Manager) validateManagedTree() error {
	for _, path := range []string{manager.dataHome, filepath.Dir(manager.root), manager.root, filepath.Dir(manager.current), filepath.Dir(manager.previous)} {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect managed path: %w", err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("%w: managed path is not a real directory", ErrSafety)
		}
	}
	for _, path := range []string{manager.state, manager.current, manager.previous} {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect managed file: %w", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: managed file is a symlink", ErrSafety)
		}
	}
	return nil
}

func tempPath(directory, pattern string) (string, error) {
	temporary, err := os.CreateTemp(directory, pattern)
	if err != nil {
		return "", err
	}
	path := temporary.Name()
	if err := temporary.Close(); err != nil {
		os.Remove(path)
		return "", err
	}
	if err := os.Remove(path); err != nil {
		return "", err
	}
	return path, nil
}

func copyToTemp(source, directory, pattern string) (string, error) {
	destination, err := tempPath(directory, pattern)
	if err != nil {
		return "", err
	}
	if err := copyFile(source, destination); err != nil {
		os.Remove(destination)
		return "", err
	}
	return destination, nil
}

func copyFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return err
	}
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	syncErr := output.Sync()
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}

func readFile(path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		return data, true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	return nil, false, err
}

func restoreFile(path string, data []byte, hadFile bool) error {
	if !hadFile {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	return atomicWrite(path, data, 0o600)
}

func atomicWrite(path string, data []byte, mode os.FileMode) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".state-")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(mode); err != nil {
		temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}
