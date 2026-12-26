// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package exitcode_test

import (
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

// Scripts depend on these values, so they do not change.
func TestValues(t *testing.T) {
	t.Parallel()

	for name, code := range map[string]struct{ got, want int }{
		"OK":          {exitcode.OK, 0},
		"TestFailed":  {exitcode.TestFailed, 1},
		"ToolError":   {exitcode.ToolError, 2},
		"ConfigError": {exitcode.ConfigError, 64},
	} {
		if code.got != code.want {
			t.Errorf("%s = %d, want %d", name, code.got, code.want)
		}
	}
}
