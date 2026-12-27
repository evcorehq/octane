// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package config_test

import (
	"testing"
	"time"

	"github.com/evcorehq/octane/cmd/octane/internal/config"
)

const (
	// envCacheDir is the OCTANE_CACHE_DIR value set by the env tests.
	envCacheDir = "/env/cache"

	// envMaxParallel is the OCTANE_MAX_PARALLEL value set by the env tests.
	envMaxParallel = 4

	// envLockTimeout is the OCTANE_LOCK_TIMEOUT value set by the env tests.
	envLockTimeout = 90 * time.Second
)

// TestApplyEnv_SetsEveryField asserts that each supported variable
// overrides its field.
func TestApplyEnv_SetsEveryField(t *testing.T) {
	t.Setenv("OCTANE_CACHE_DIR", envCacheDir)
	t.Setenv("OCTANE_OCPP_VERSION", fileOCPPVersion)
	t.Setenv("OCTANE_MAX_PARALLEL", "4")
	t.Setenv("OCTANE_LOCK_TIMEOUT", "90s")

	got := config.ApplyEnv(config.Default())

	if got.CacheDir != envCacheDir {
		t.Errorf("CacheDir = %q, want %q", got.CacheDir, envCacheDir)
	}

	if got.OCPPVersion != fileOCPPVersion {
		t.Errorf("OCPPVersion = %q, want %q", got.OCPPVersion, fileOCPPVersion)
	}

	if got.MaxParallel != envMaxParallel {
		t.Errorf("MaxParallel = %d, want %d", got.MaxParallel, envMaxParallel)
	}

	if got.LockTimeout != envLockTimeout {
		t.Errorf("LockTimeout = %v, want %v", got.LockTimeout, envLockTimeout)
	}
}

// TestApplyEnv_InvalidNumbersLeaveDefaults asserts that a value that does
// not parse leaves the field unchanged.
func TestApplyEnv_InvalidNumbersLeaveDefaults(t *testing.T) {
	t.Setenv("OCTANE_MAX_PARALLEL", "many")
	t.Setenv("OCTANE_LOCK_TIMEOUT", "soon")

	want := config.Default()
	got := config.ApplyEnv(want)

	if got.MaxParallel != want.MaxParallel {
		t.Errorf("MaxParallel = %d, want %d", got.MaxParallel, want.MaxParallel)
	}

	if got.LockTimeout != want.LockTimeout {
		t.Errorf("LockTimeout = %v, want %v", got.LockTimeout, want.LockTimeout)
	}
}

// TestApplyEnv_UnsetLeavesDefaults asserts that empty variables change
// nothing.
func TestApplyEnv_UnsetLeavesDefaults(t *testing.T) {
	for _, name := range []string{
		"OCTANE_CACHE_DIR", "OCTANE_OCPP_VERSION",
		"OCTANE_MAX_PARALLEL", "OCTANE_LOCK_TIMEOUT",
	} {
		t.Setenv(name, "")
	}

	want := config.Default()
	got := config.ApplyEnv(want)

	if got.CacheDir != want.CacheDir || got.MaxParallel != want.MaxParallel ||
		got.LockTimeout != want.LockTimeout {
		t.Errorf("ApplyEnv with no variables = %+v, want %+v", got, want)
	}
}
