// SPDX-License-Identifier: MIT

// Package requirement knows which requirements each OCPP version has, so that
// a story cannot name one that does not exist (ADR 0042).
//
// The files in known have one reference on each line. They come from the
// Markdown version of the specifications: https://github.com/aasanchez/ocpp.md.
package requirement

import (
	_ "embed"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

//go:embed known/1.6.txt
var known16 string

//go:embed known/2.0.1.txt
var known201 string

//go:embed known/2.1.txt
var known21 string

// Known reports whether the specification of version has reference: the id of a
// requirement such as "M01.FR.07", the id of a use case such as "C16", or a
// section such as "Part 4 section 4.2.2".
func Known(version api.OCPPVersion, reference string) bool {
	lists := map[api.OCPPVersion]string{
		api.OCPP16:  known16,
		api.OCPP201: known201,
		api.OCPP21:  known21,
	}

	return reference != "" && !strings.Contains(reference, "\n") &&
		strings.Contains("\n"+lists[version], "\n"+reference+"\n")
}
