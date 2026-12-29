// SPDX-License-Identifier: MIT

// Package scenarios holds the stories that come with OCTANE, so that a score knows
// which ones a run left out (ADR 0045).
package scenarios

import "embed"

// Files holds the .story files, in one directory for each set of OCPP versions.
//
//go:embed v16/*.story v201/*.story v21/*.story
var Files embed.FS
