// SPDX-License-Identifier: MIT

package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Prune removes cache entries that have exceeded their maximum age
// or whose TTL has expired. It leaves the fanout directories, because another
// run can be writing an entry there.
//
// The walk visits every result.json under <dir>/results/ and
// removes the containing entry directory when either condition
// holds:
//
//   - The entry's WrittenAt plus maxAge is before time.Now().
//   - The entry's TTL is non-zero and has expired per
//     [Entry.IsExpired].
//
// If result.json is unreadable or its JSON is malformed, the entry
// directory is removed (treat corrupt entries as expired).
//
// Prune is safe to call while another run uses the cache. It takes the lock of
// an entry before it removes it, and leaves an entry whose lock is taken.
func (fc *FileCache) Prune(
	ctx context.Context,
	maxAge time.Duration,
) error {
	resultsDir := filepath.Join(fc.dir, "results")
	now := fc.clk.Now()

	// Walk fanout prefix directories (two-character, e.g. "ab/").
	fanouts, err := os.ReadDir(resultsDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		return fmt.Errorf("cache: prune: read results dir: %w", err)
	}

	for _, fanout := range fanouts {
		err = ctx.Err()
		if err != nil {
			return fmt.Errorf("cache: prune: %w", err)
		}

		if !fanout.IsDir() {
			continue
		}

		fanoutPath := filepath.Join(resultsDir, fanout.Name())

		err = fc.pruneEntriesUnder(ctx, fanoutPath, now, maxAge)
		if err != nil {
			return err
		}
	}

	return nil
}

// pruneEntriesUnder removes expired entry directories directly
// inside fanoutDir. It reads each entry's result.json to obtain
// WrittenAt and TTL. Directories that cannot be parsed are removed.
func (fc *FileCache) pruneEntriesUnder(
	ctx context.Context,
	fanoutDir string,
	now time.Time,
	maxAge time.Duration,
) error {
	entries, err := os.ReadDir(fanoutDir)
	if err != nil {
		return fmt.Errorf(
			"cache: prune: read fanout dir %q: %w",
			fanoutDir,
			err,
		)
	}

	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}

		// The name of the directory is the hash of the key.
		lockPath := filepath.Join(fc.dir, "locks", ent.Name()+".lock")

		held, err := TryLock(ctx, lockPath)
		if errors.Is(err, ErrLockTimeout) {
			continue
		}

		if err != nil {
			return fmt.Errorf("cache: prune: %w", err)
		}

		err = pruneEntry(filepath.Join(fanoutDir, ent.Name()), now, maxAge)

		if err := errors.Join(err, held.Close()); err != nil {
			return fmt.Errorf("cache: prune: %w", err)
		}
	}

	return nil
}

// pruneEntry removes the entry at entryDir when it is too old.
func pruneEntry(entryDir string, now time.Time, maxAge time.Duration) error {
	if !shouldPrune(entryDir, now, maxAge) {
		return nil
	}

	if err := os.RemoveAll(entryDir); err != nil {
		return fmt.Errorf("remove entry %q: %w", entryDir, err)
	}

	return nil
}

// shouldPrune reports whether the entry at entryDir should be
// removed. It reads result.json and checks:
//
//  1. WrittenAt + maxAge < now  (age-based pruning).
//  2. TTL expired per [Entry.IsExpired]  (TTL invalidation).
//
// Corrupt or missing result.json returns true (prune the entry).
func shouldPrune(entryDir string, now time.Time, maxAge time.Duration) bool {
	resultPath := filepath.Join(entryDir, "result.json")

	data, err := cacheReadFile(resultPath)
	if err != nil {
		// Missing or unreadable result — prune.
		return true
	}

	var env resultEnvelope

	err = json.Unmarshal(data, &env)
	if err != nil {
		// Corrupt JSON — prune.
		return true
	}

	// Age-based pruning: entry is older than maxAge.
	if maxAge > 0 && now.After(env.WrittenAt.Add(maxAge)) {
		return true
	}

	return env.entry().IsExpired(now)
}
