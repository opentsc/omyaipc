package opencode

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

type lifecycleLock struct {
	file *os.File
}

func (manager *Manager) acquireLifecycleLock() (*lifecycleLock, error) {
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
			return closeWithError(fmt.Errorf("%w: another OpenCode lifecycle operation is active", ErrSafety))
		}
		return closeWithError(fmt.Errorf("%w: acquire lifecycle lock: %v", ErrSafety, err))
	}
	return &lifecycleLock{file: file}, nil
}

func (lock *lifecycleLock) release() {
	_ = unix.Flock(int(lock.file.Fd()), unix.LOCK_UN)
	_ = lock.file.Close()
}
