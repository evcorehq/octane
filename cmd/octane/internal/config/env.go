// SPDX-License-Identifier: MIT

package config

import (
	"cmp"
	"os"
	"strconv"
	"time"
)

// ApplyEnv overlays environment variable values on top of cfg and
// returns the updated Config. Fields whose corresponding environment
// variable is unset or empty are left unchanged.
//
// Supported variables:
//
//   - OCTANE_CACHE_DIR             → [Config.CacheDir]
//   - OCTANE_MAX_PARALLEL          → [Config.MaxParallel] (parsed as int)
//   - OCTANE_OCPP_VERSION          → [Config.OCPPVersion]
//   - OCTANE_LOCK_TIMEOUT          → [Config.LockTimeout]
//     (parsed as duration)
//   - OCTANE_FAIL_ON               → [Config.FailOn]
//   - OCTANE_INSECURE_SKIP_VERIFY  → [Config.InsecureSkipVerify]
//     (accepts "true" or "1")
//
// If a numeric or duration variable is present but cannot be parsed,
// ApplyEnv leaves that field unchanged and silently drops the
// invalid value. Strict validation of the final [Config] is the
// caller's responsibility after all layers have been applied.
func ApplyEnv(cfg Config) Config {
	cfg.CacheDir = cmp.Or(os.Getenv("OCTANE_CACHE_DIR"), cfg.CacheDir)
	cfg.OCPPVersion = cmp.Or(os.Getenv("OCTANE_OCPP_VERSION"), cfg.OCPPVersion)
	cfg.FailOn = cmp.Or(os.Getenv("OCTANE_FAIL_ON"), cfg.FailOn)

	if workers, err := strconv.Atoi(os.Getenv("OCTANE_MAX_PARALLEL")); err == nil {
		cfg.MaxParallel = workers
	}

	if timeout, err := time.ParseDuration(os.Getenv("OCTANE_LOCK_TIMEOUT")); err == nil {
		cfg.LockTimeout = timeout
	}

	// The CLI prints a warning when this is on.
	if v := os.Getenv("OCTANE_INSECURE_SKIP_VERIFY"); v == "true" || v == "1" {
		cfg.InsecureSkipVerify = true
	}

	return cfg
}
