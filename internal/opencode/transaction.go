package opencode

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type lifecycleState struct {
	Current  string `json:"current"`
	Previous string `json:"previous"`
}

func (manager *Manager) commitInstall(ctx context.Context, release stagedRelease) error {
	if err := manager.ensureManagedRoot(); err != nil {
		return err
	}
	if err := ensureDirectoryPath(filepath.Dir(manager.current), 0o700); err != nil {
		return fmt.Errorf("create current directory: %w", err)
	}
	if err := os.Rename(release.path, manager.current); err != nil {
		return fmt.Errorf("activate staged binary: %w", err)
	}
	if _, err := verifyBinary(ctx, manager.current, release.version); err != nil {
		os.Remove(manager.current)
		return fmt.Errorf("verify current after install: %w", err)
	}
	if err := manager.createActivation(); err != nil {
		os.Remove(manager.current)
		return err
	}
	if err := manager.writeState(lifecycleState{Current: release.version}); err != nil {
		os.Remove(manager.activation)
		os.Remove(manager.current)
		return fmt.Errorf("write install state: %w", err)
	}
	return nil
}

func (manager *Manager) commitUpgrade(ctx context.Context, release stagedRelease, oldVersion string) error {
	if err := ensureDirectoryPath(filepath.Dir(manager.current), 0o700); err != nil {
		return fmt.Errorf("inspect current directory: %w", err)
	}
	if err := ensureDirectoryPath(filepath.Dir(manager.previous), 0o700); err != nil {
		return fmt.Errorf("create previous directory: %w", err)
	}
	oldState, hadState, err := readFile(manager.state)
	if err != nil {
		return fmt.Errorf("read old state: %w", err)
	}
	backup, err := copyToTemp(manager.current, manager.root, ".backup-")
	if err != nil {
		return fmt.Errorf("create current backup: %w", err)
	}
	defer os.Remove(backup)
	oldPrevious, err := manager.movePreviousAside()
	if err != nil {
		return err
	}
	restore := func(cause error) error { return manager.restoreUpgrade(ctx, oldPrevious, oldState, hadState, cause) }
	if err := os.Rename(backup, manager.previous); err != nil {
		if oldPrevious != "" {
			_ = os.Rename(oldPrevious, manager.previous)
		}
		return fmt.Errorf("install previous backup: %w", err)
	}
	if err := os.Rename(release.path, manager.current); err != nil {
		return restore(fmt.Errorf("activate staged upgrade: %w", err))
	}
	if _, err := verifyBinary(ctx, manager.current, release.version); err != nil {
		return restore(fmt.Errorf("verify current after upgrade: %w", err))
	}
	if err := manager.createActivation(); err != nil {
		return restore(err)
	}
	if err := manager.writeState(lifecycleState{Current: release.version, Previous: oldVersion}); err != nil {
		return restore(fmt.Errorf("write upgrade state: %w", err))
	}
	if oldPrevious != "" {
		if err := os.Remove(oldPrevious); err != nil {
			return fmt.Errorf("remove superseded previous backup: %w", err)
		}
	}
	return nil
}

func (manager *Manager) commitRollback(ctx context.Context, currentVersion, previousVersion string) error {
	oldState, hadState, err := readFile(manager.state)
	if err != nil {
		return fmt.Errorf("read old state: %w", err)
	}
	temporary, err := tempPath(manager.root, ".rollback-")
	if err != nil {
		return fmt.Errorf("create rollback temporary: %w", err)
	}
	if err := swapFiles(manager.current, manager.previous, temporary); err != nil {
		return fmt.Errorf("rollback swap: %w", err)
	}
	if _, err := verifyBinary(ctx, manager.current, previousVersion); err != nil {
		return manager.restoreSwap(ctx, currentVersion, previousVersion, oldState, hadState, fmt.Errorf("verify rolled back current: %w", err))
	}
	if err := manager.writeState(lifecycleState{Current: previousVersion, Previous: currentVersion}); err != nil {
		return manager.restoreSwap(ctx, currentVersion, previousVersion, oldState, hadState, fmt.Errorf("write rollback state: %w", err))
	}
	return nil
}

func (manager *Manager) movePreviousAside() (string, error) {
	exists, err := pathExists(manager.previous)
	if err != nil {
		return "", fmt.Errorf("inspect previous backup: %w", err)
	}
	if !exists {
		return "", nil
	}
	temporary, err := tempPath(manager.root, ".previous-old-")
	if err != nil {
		return "", fmt.Errorf("create previous temporary: %w", err)
	}
	if err := os.Rename(manager.previous, temporary); err != nil {
		return "", fmt.Errorf("move old previous backup: %w", err)
	}
	return temporary, nil
}

func (manager *Manager) restoreUpgrade(ctx context.Context, oldPrevious string, oldState []byte, hadState bool, cause error) error {
	if err := os.Remove(manager.current); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w; remove failed current: %v", cause, err)
	}
	if err := os.Rename(manager.previous, manager.current); err != nil {
		return fmt.Errorf("%w; restore current: %v", cause, err)
	}
	if oldPrevious != "" {
		if err := os.Rename(oldPrevious, manager.previous); err != nil {
			return fmt.Errorf("%w; restore old previous: %v", cause, err)
		}
	}
	if err := restoreFile(manager.state, oldState, hadState); err != nil {
		return fmt.Errorf("%w; restore state: %v", cause, err)
	}
	if _, err := verifyBinary(ctx, manager.current, ""); err != nil {
		return fmt.Errorf("%w; verify restored current: %v", cause, err)
	}
	return cause
}

func (manager *Manager) restoreSwap(ctx context.Context, currentVersion, previousVersion string, oldState []byte, hadState bool, cause error) error {
	temporary, err := tempPath(manager.root, ".rollback-restore-")
	if err != nil {
		return fmt.Errorf("%w; create restore temporary: %v", cause, err)
	}
	if err := swapFiles(manager.current, manager.previous, temporary); err != nil {
		return fmt.Errorf("%w; restore swap: %v", cause, err)
	}
	if err := restoreFile(manager.state, oldState, hadState); err != nil {
		return fmt.Errorf("%w; restore state: %v", cause, err)
	}
	if _, err := verifyBinary(ctx, manager.current, currentVersion); err != nil {
		return fmt.Errorf("%w; verify restored current: %v", cause, err)
	}
	if _, err := verifyBinary(ctx, manager.previous, previousVersion); err != nil {
		return fmt.Errorf("%w; verify restored previous: %v", cause, err)
	}
	return cause
}

func swapFiles(first, second, temporary string) error {
	if err := os.Rename(first, temporary); err != nil {
		return fmt.Errorf("move first: %w", err)
	}
	if err := os.Rename(second, first); err != nil {
		_ = os.Rename(temporary, first)
		return fmt.Errorf("move second: %w", err)
	}
	if err := os.Rename(temporary, second); err != nil {
		_ = os.Rename(first, second)
		_ = os.Rename(temporary, first)
		return fmt.Errorf("finish swap: %w", err)
	}
	return nil
}

func (manager *Manager) createActivation() error {
	activationParent := filepath.Dir(manager.activation)
	if err := ensureDirectoryPath(activationParent, 0o700); err != nil {
		return fmt.Errorf("create activation parent: %w", err)
	}
	temporary, err := tempPath(activationParent, ".opencode-activation-")
	if err != nil {
		return fmt.Errorf("create activation temporary: %w", err)
	}
	if err := os.Symlink(manager.current, temporary); err != nil {
		return fmt.Errorf("create activation symlink: %w", err)
	}
	if err := os.Rename(temporary, manager.activation); err != nil {
		os.Remove(temporary)
		return fmt.Errorf("activate symlink: %w", err)
	}
	return nil
}

func (manager *Manager) writeState(state lifecycleState) error {
	data := []byte(fmt.Sprintf("{\"current\":%q,\"previous\":%q}\n", state.Current, state.Previous))
	return atomicWrite(manager.state, data, 0o600)
}
