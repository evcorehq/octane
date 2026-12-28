// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package registry

import (
	"maps"
	"testing"
)

// serialTestEnv is set by resetGlobalRegistry. Its only purpose is to make
// t.Setenv refuse to run in a parallel test.
const serialTestEnv = "OCTANE_REGISTRY_SERIAL_TEST"

// resetGlobalRegistry clears the global registry for a test. The keywords of
// TestMain come back when the test ends.
//
// The registry is shared by every test in the package, so a test that
// resets it must not run in parallel with any other test. t.Setenv panics
// when the test, or one of its parents, calls t.Parallel, so a parallel
// caller fails at once instead of intermittently.
func resetGlobalRegistry(t *testing.T) {
	t.Helper()
	t.Setenv(serialTestEnv, "1")

	global.mu.Lock()
	defer global.mu.Unlock()

	keywords, index := global.keywords, maps.Clone(global.index)

	t.Cleanup(func() {
		global.mu.Lock()
		defer global.mu.Unlock()

		global.keywords, global.index = keywords, index
	})

	global.keywords = nil
	clear(global.index)
}
