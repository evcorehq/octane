// SPDX-License-Identifier: MIT

// Package exitcode defines the canonical process exit codes used
// by the octane CLI. The codes follow the BSD sysexits(3) convention
// for values above 1, and the de-facto CI convention of exit 1 for
// test failures.
//
// A script can tell a CSMS that failed a story, [TestFailed], from a run that
// could not start, [ConfigError], and from a run that OCTANE did not finish,
// [ToolError]: someone stopped it, a report could not be written, or OCTANE has
// a defect.
package exitcode
