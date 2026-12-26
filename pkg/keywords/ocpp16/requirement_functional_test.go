// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/internal/requirement"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Each requirement of a keyword exists in the specification of its OCPP version.
func Test_requirements_areKnown(t *testing.T) {
	t.Parallel()

	for _, keyword := range registry.All() {
		if keyword.Requirement != "" && !requirement.Known(keyword.OCPPVersion, keyword.Requirement) {
			t.Errorf("OCPP %v, %q: unknown requirement %q", keyword.OCPPVersion, keyword.Pattern, keyword.Requirement)
		}
	}
}
