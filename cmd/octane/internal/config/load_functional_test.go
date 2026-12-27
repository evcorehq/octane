// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/cmd/octane/internal/config"
)

// configFileMode is the permission of the config files the tests write.
const configFileMode = 0o600

const (
	// fileOCPPVersion is the OCPP version that the environment and the
	// config file set in these tests.
	fileOCPPVersion = "1.6"

	// fileMaxParallel is the MaxParallel value that the config file sets.
	fileMaxParallel = 8

	// wantDefaultMaxParallel is the MaxParallel default.
	wantDefaultMaxParallel = 1

	// wantDefaultLockTimeoutSec is the LockTimeout default, in seconds.
	wantDefaultLockTimeoutSec = 60
)

// writeConfig writes content to octane.yml in a temporary directory and
// returns its path.
func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "octane.yml")

	err := os.WriteFile(path, []byte(content), configFileMode)
	if err != nil {
		t.Fatalf("write config: %v", err)
	}

	return path
}

// TestLoad_MissingFileGivesDefaults asserts that a missing file is not an
// error.
func TestLoad_MissingFileGivesDefaults(t *testing.T) {
	t.Parallel()

	got, err := config.Load(filepath.Join(t.TempDir(), "absent.yml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.MaxParallel != wantDefaultMaxParallel {
		t.Errorf("MaxParallel = %d, want %d", got.MaxParallel, wantDefaultMaxParallel)
	}
}

// TestLoad_ReadsFields asserts that the YAML keys set their fields and the
// rest keep their defaults.
func TestLoad_ReadsFields(t *testing.T) {
	t.Parallel()

	path := writeConfig(t, "cacheDir: /yaml/cache\nmaxParallel: 8\nparameters:\n  vendor: ACME\n")

	got, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.CacheDir != "/yaml/cache" {
		t.Errorf("CacheDir = %q, want /yaml/cache", got.CacheDir)
	}

	if got.MaxParallel != fileMaxParallel {
		t.Errorf("MaxParallel = %d, want %d", got.MaxParallel, fileMaxParallel)
	}

	if got.Parameters["vendor"] != "ACME" {
		t.Errorf("Parameters[vendor] = %q, want ACME", got.Parameters["vendor"])
	}

	if got.LockTimeout != wantDefaultLockTimeoutSec*time.Second {
		t.Errorf("LockTimeout = %v, want the default", got.LockTimeout)
	}
}

// TestLoad_MalformedYAML asserts that a file that does not parse is an
// error.
func TestLoad_MalformedYAML(t *testing.T) {
	t.Parallel()

	path := writeConfig(t, "maxParallel: [unclosed\n")

	_, err := config.Load(path)
	if err == nil {
		t.Fatal("Load: want an error for malformed YAML, got nil")
	}
}

// TestLoad_UnknownKeyIsAnError asserts that a key that Octane does not know, such
// as a removed or misspelled one, is an error that names the key.
func TestLoad_UnknownKeyIsAnError(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"failOn", "max_parallel"} {
		_, err := config.Load(writeConfig(t, key+": 4\n"))
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("Load with the key %s = %v, want an error that names it", key, err)
		}
	}
}

// TestLoad_DirectoryIsAnError asserts that a path that cannot be read, and
// is not missing, is an error.
func TestLoad_DirectoryIsAnError(t *testing.T) {
	t.Parallel()

	_, err := config.Load(t.TempDir())
	if err == nil {
		t.Fatal("Load: want an error for a directory, got nil")
	}
}
