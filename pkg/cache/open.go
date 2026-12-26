// SPDX-License-Identifier: MIT

package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/evcorehq/octane/pkg/engine/clock"
)

// schemaVersion is the current schema version, which [Open] writes into
// version.json and [FileCache.Put] into each entry.
const schemaVersion = 1

// versionStamp is the structure written to version.json at
// cache-open time. It lets operators and future OCTANE versions
// detect schema incompatibilities before reading entries.
type versionStamp struct {
	// SchemaVersion is the integer schema version of this
	// cache directory. Currently always 1.
	SchemaVersion int `json:"schemaVersion"`

	// CreatedAt is the RFC 3339 timestamp when the cache
	// directory was first initialised.
	CreatedAt time.Time `json:"createdAt"`
}

// Open creates (or verifies) a content-addressed cache directory
// rooted at dir and returns a [Cache] implementation backed by
// that directory tree.
//
// Open creates the following sub-directories if they do not exist:
//
//	<dir>/results/   — two-character fanout directories live here
//	<dir>/locks/     — flock target files
//
// A version stamp file (<dir>/version.json) is written on the
// first call; subsequent calls leave the existing stamp intact.
//
// Open returns an error if dir cannot be created, if the directory
// tree is not writable, or if the version stamp cannot be written.
func Open(dir string) (*FileCache, error) {
	return OpenWithClock(dir, clock.Real())
}

// OpenWithClock is identical to [Open] but uses the supplied clock
// for all TTL checks and WrittenAt timestamps inside [FileCache].
// Inject a [clock.DeterministicClock] in tests that need precise
// control over cache expiry without real wall-clock delay
// (constitution principle IV).
func OpenWithClock(dir string, clk clock.Clock) (*FileCache, error) {
	for _, name := range []string{"results", "locks"} {
		sub := filepath.Join(dir, name)

		err := os.MkdirAll(sub, cacheDirMode)
		if err != nil {
			return nil, fmt.Errorf(
				"cache: create directory %q: %w",
				sub,
				err,
			)
		}
	}

	err := writeVersionStamp(dir, clk.Now())
	if err != nil {
		return nil, err
	}

	return &FileCache{dir: dir, clk: clk}, nil
}

// writeVersionStamp writes version.json into dir if the file does
// not already exist. If the file is present (cache was opened
// before), writeVersionStamp is a no-op.
func writeVersionStamp(dir string, now time.Time) error {
	versionPath := filepath.Join(dir, "version.json")

	if fileExists(versionPath) {
		return nil
	}

	stamp := versionStamp{
		SchemaVersion: schemaVersion,
		CreatedAt:     now.UTC(),
	}

	data, err := json.Marshal(stamp)
	if err != nil {
		return fmt.Errorf("cache: marshal version stamp: %w", err)
	}

	// Windows can refuse the rename when another run writes the same file.
	err = atomicWriteFile(versionPath, data)
	if err != nil && !fileExists(versionPath) {
		return fmt.Errorf("cache: write version stamp: %w", err)
	}

	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}
