// SPDX-License-Identifier: MIT

package exitcode

// Process exit codes used by the octane CLI.
//
// OK (0) and TestFailed (1) follow universal CI convention.
// Code 3 is reserved.
// Code 64 is EX_USAGE of BSD sysexits(3).
const (
	// OK is the exit code used when no story failed (a skipped story
	// does not change the code, ADR 0026) or when
	// a read-only command (validate, keywords list, cache info)
	// completes without error.
	OK = 0

	// TestFailed is the exit code used when one or more stories
	// failed execution. CI systems treat any non-zero exit as a
	// build failure; 1 is the canonical value for test failures.
	TestFailed = 1

	// ToolError is the exit code used when an unexpected internal
	// failure occurs that is not attributable to user input — for
	// example a panic, an I/O error, or any other bug in octane
	// itself.
	ToolError = 2

	// ConfigError is the exit code used when the configuration
	// file or a command-line flag contains a structural or
	// semantic error (EX_USAGE in sysexits.h). It is returned
	// when YAML is malformed, a required flag is missing, or a
	// flag value cannot be parsed.
	ConfigError = 64
)
