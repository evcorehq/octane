// SPDX-License-Identifier: MIT

package lock

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// ErrLockTimeout is returned by [Acquire] or [TryAcquire] when the
// caller has been unable to obtain the exclusive flock within the
// configured timeout, or immediately when [TryAcquire] finds the
// lock already held.
//
// Callers should use [errors.Is] to distinguish this sentinel from
// transient I/O errors:
//
//	closer, err := lock.Acquire(ctx, path, timeout)
//	if errors.Is(err, lock.ErrLockTimeout) {
//	    // another process holds the lock; propagate or skip
//	}
var ErrLockTimeout = errors.New("lock: timed out waiting for lock")

// lockCloser wraps an *os.File returned by lockFile and implements
// io.Closer by calling unlockFile on Close.
type lockCloser struct {
	file *os.File
}

// Close releases the exclusive flock and closes the underlying file
// descriptor by delegating to [unlockFile].
func (lc *lockCloser) Close() error {
	err := unlockFile(lc.file)
	if err != nil {
		return fmt.Errorf("lock: Close: %w", err)
	}

	return nil
}

// minBackoff and maxBackoff are the shortest and the longest time that
// [Acquire] waits before it tries again.
const (
	minBackoff = time.Millisecond
	maxBackoff = 100 * time.Millisecond
)

// Acquire attempts to obtain an exclusive flock on the file at
// lockPath, returning an [io.Closer] that releases the lock when
// closed.
//
// The retry loop uses exponential backoff starting at 1 ms and
// capped at 100 ms. If timeout elapses or ctx is cancelled,
// Acquire returns [ErrLockTimeout] (for timeout) or ctx.Err()
// (for cancellation).
//
// Acquire takes no lock, also not a free one, when ctx is already done.
//
// A zero timeout means "use only the context deadline"; a negative
// timeout behaves the same.
//
// To fail immediately when the lock is already held, use [TryAcquire].
func Acquire(
	ctx context.Context,
	lockPath string,
	timeout time.Duration,
) (io.Closer, error) {
	if ctx.Err() != nil {
		return nil, doneError(ctx)
	}

	if timeout > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	for delay := minBackoff; ; delay = min(2*delay, maxBackoff) {
		fileHandle, err := lockFile(lockPath)
		if err == nil {
			return &lockCloser{file: fileHandle}, nil
		}

		if !errors.Is(err, ErrLockBusy) {
			return nil, fmt.Errorf("lock: Acquire: %w", err)
		}

		err = sleepOrCancel(ctx, delay)
		if err != nil {
			return nil, err
		}
	}
}

// TryAcquire attempts a single non-blocking flock on the file at
// lockPath. If the lock is already held by another process,
// [ErrLockTimeout] is returned immediately without sleeping.
//
// A cancelled ctx is checked before the flock attempt; callers may
// use this to abort before any filesystem syscall.
//
// TryAcquire is the non-blocking counterpart of [Acquire].
func TryAcquire(
	ctx context.Context,
	lockPath string,
) (io.Closer, error) {
	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf(
			"lock: TryAcquire: context done: %w", err,
		)
	}

	fileHandle, err := lockFile(lockPath)
	if err == nil {
		return &lockCloser{file: fileHandle}, nil
	}

	if errors.Is(err, ErrLockBusy) {
		return nil, ErrLockTimeout
	}

	return nil, fmt.Errorf("lock: TryAcquire: %w", err)
}

// sleepOrCancel waits for delay. It returns [doneError] when ctx is done first.
func sleepOrCancel(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return doneError(ctx)
	}
}

// doneError returns [ErrLockTimeout] when the deadline of ctx has passed, and
// ctx.Err() when ctx is canceled.
func doneError(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ErrLockTimeout
	}

	return ctx.Err() //nolint:wrapcheck // the caller wraps it
}
