// SPDX-License-Identifier: MIT

//go:build windows

package lock

import (
	"errors"
	"fmt"
	"math"
	"os"
	"syscall"
	"unsafe"
)

// lockFileMode is the permission mask applied when creating a lock file.
const lockFileMode = 0o600

// Flags of LockFileEx: an exclusive lock, and an error at once when another
// handle has the lock.
const (
	lockfileFailImmediately = 1
	lockfileExclusiveLock   = 2
)

// errorLockViolation is ERROR_LOCK_VIOLATION: another handle has the lock.
const errorLockViolation = syscall.Errno(33)

// The package syscall has no LockFileEx, and golang.org/x/sys would be a new
// dependency for one call.
var lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

// lockFile opens (or creates) the file at path and takes an exclusive lock on
// it with LockFileEx (ADR 0016 - "Lock protocol"), without waiting. It returns
// [ErrLockBusy] when another process holds the lock. The caller MUST call
// [unlockFile] on the returned *os.File.
func lockFile(path string) (*os.File, error) {
	fileHandle, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, lockFileMode)
	if err != nil {
		return nil, fmt.Errorf("lock: open lock file: %w", err)
	}

	// The lock is on the whole file, from offset 0 of the overlapped structure.
	var overlapped syscall.Overlapped

	locked, _, lockErr := lockFileEx.Call(
		fileHandle.Fd(),
		lockfileExclusiveLock|lockfileFailImmediately,
		0,
		math.MaxUint32, math.MaxUint32,
		uintptr(unsafe.Pointer(&overlapped)),
	)
	if locked == 0 {
		_ = fileHandle.Close()

		if errors.Is(lockErr, errorLockViolation) {
			return nil, ErrLockBusy
		}

		return nil, fmt.Errorf("lock: LockFileEx: %w", lockErr)
	}

	return fileHandle, nil
}

// unlockFile closes fileHandle. Windows releases the lock with it.
func unlockFile(fileHandle *os.File) error {
	err := fileHandle.Close()
	if err != nil {
		return fmt.Errorf("lock: close lock file: %w", err)
	}

	return nil
}
