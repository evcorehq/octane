// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package cache_test

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/cache"
	"github.com/evcorehq/octane/pkg/engine/clock"
)

const (
	// lockFileName is the lock file the lock tests use.
	lockFileName = "story.lock"

	// lockWaitTimeout bounds how long AcquireLock waits for a held lock.
	lockWaitTimeout = 50 * time.Millisecond

	// entryTTL is the TTL of the entry written by the clock tests.
	entryTTL = time.Minute

	// fmtGet is the Fatalf format for Get failures in tests.
	fmtGet = "Get: %v"
)

// closeLock releases a lock and fails the test when the release fails.
func closeLock(t *testing.T, closer interface{ Close() error }) {
	t.Helper()

	err := closer.Close()
	if err != nil {
		t.Errorf("Close: %v", err)
	}
}

// TestAcquireLock_ThenTryLockIsRefused asserts that a held lock refuses a
// second holder at once with ErrLockTimeout, and is free again once
// released.
func TestAcquireLock_ThenTryLockIsRefused(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	lockPath := filepath.Join(t.TempDir(), lockFileName)

	held, err := cache.AcquireLock(ctx, lockPath, lockWaitTimeout)
	if err != nil {
		t.Fatalf("AcquireLock: %v", err)
	}

	_, err = cache.TryLock(ctx, lockPath)
	if !errors.Is(err, cache.ErrLockTimeout) {
		t.Fatalf("TryLock on a held lock: err = %v, want ErrLockTimeout", err)
	}

	_, err = cache.AcquireLock(ctx, lockPath, lockWaitTimeout)
	if !errors.Is(err, cache.ErrLockTimeout) {
		t.Fatalf("AcquireLock on a held lock: err = %v, want ErrLockTimeout", err)
	}

	closeLock(t, held)

	again, err := cache.TryLock(ctx, lockPath)
	if err != nil {
		t.Fatalf("TryLock after release: %v", err)
	}

	closeLock(t, again)
}

// TestLock_BadPathIsAnIOError asserts that a lock file that cannot be
// created is an I/O error, not ErrLockTimeout.
func TestLock_BadPathIsAnIOError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	lockPath := filepath.Join(t.TempDir(), "missing", "dir", lockFileName)

	_, err := cache.AcquireLock(ctx, lockPath, lockWaitTimeout)
	if err == nil || errors.Is(err, cache.ErrLockTimeout) {
		t.Errorf("AcquireLock: err = %v, want an I/O error", err)
	}

	_, err = cache.TryLock(ctx, lockPath)
	if err == nil || errors.Is(err, cache.ErrLockTimeout) {
		t.Errorf("TryLock: err = %v, want an I/O error", err)
	}
}

// TestOpenWithClock_TTLAndTrace asserts that an entry with a trace is read
// back with its trace before its TTL, and is a miss after it.
func TestOpenWithClock_TTLAndTrace(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.Deterministic(start)

	fileCache, err := cache.OpenWithClock(t.TempDir(), clk)
	if err != nil {
		t.Fatalf(fmtOpen, err)
	}

	key := testKey("ttl-trace")
	trace := []byte(`[{"dir":"out"}]`)

	err = fileCache.Put(ctx, key, cache.Entry{
		Result:    []byte(`{"status":"passed"}`),
		Trace:     trace,
		WrittenAt: time.Time{},
		TTL:       entryTTL,
	})
	if err != nil {
		t.Fatalf(fmtPut, err)
	}

	got, err := fileCache.Get(ctx, key)
	if err != nil {
		t.Fatalf(fmtGet, err)
	}

	if !bytes.Equal(got.Trace, trace) {
		t.Errorf("Trace = %s, want %s", got.Trace, trace)
	}

	if !got.WrittenAt.Equal(start) {
		t.Errorf("WrittenAt = %v, want the clock's time %v", got.WrittenAt, start)
	}

	clk.Advance(entryTTL + time.Second)

	_, err = fileCache.Get(ctx, key)
	if !errors.Is(err, cache.ErrCacheMiss) {
		t.Errorf("Get after the TTL: err = %v, want ErrCacheMiss", err)
	}
}

// TestOpenWithClock_BadDirIsAnError asserts that a cache directory that
// cannot be created is an error.
func TestOpenWithClock_BadDirIsAnError(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "file")

	_, err := cache.Open(dir)
	if err != nil {
		t.Fatalf(fmtOpen, err)
	}

	_, err = cache.OpenWithClock(filepath.Join(dir, "version.json"), clock.Real())
	if err == nil {
		t.Error("OpenWithClock under a file: want an error, got nil")
	}
}
