// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// scenariosV16Glob finds every OCPP 1.6 story shipped with OCTANE.
const scenariosV16Glob = "../../../scenarios/v16/*.story"

// examplesGlob finds the example stories shipped with OCTANE.
const examplesGlob = "../../../examples/stories/*.story"

// shippedParameters are the story parameter values of the shipped
// octane.yml.
var shippedParameters = map[string]string{
	"connectorId":       "1",
	"valid_idTag":       "AABBCC",
	"connectionTimeOut": "30s",
	"meterStart":        "0",
	"meterStop":         "1000",
	"reservationId":     "1",
	"unknown_idTag":     "UNKNOWN01",
	"expired_idTag":     "EXPIRED01",
	"blocked_idTag":     "BLOCKED01",
	"parent_idTag":      "FAMILY01",
	"member_idTag":      "DDEEFF",
}

// storyParameter matches a {name} story parameter in a step.
var storyParameter = regexp.MustCompile(`\{[A-Za-z_][A-Za-z0-9_]*\}`)

// Test_scenarios_v16_everyStepResolves checks that every step of every
// shipped OCPP 1.6 story and example story resolves to a keyword and that its arguments
// coerce. Quoted values ("CP01") and durations in words ("5 seconds")
// appear in every story.
func Test_scenarios_v16_everyStepResolves(t *testing.T) {
	t.Parallel()

	var paths []string

	for _, glob := range []string{scenariosV16Glob, examplesGlob} {
		found, err := filepath.Glob(glob)
		if err != nil {
			t.Fatalf("glob: %v", err)
		}

		if len(found) == 0 {
			t.Fatalf("no story found at %s", glob)
		}

		paths = append(paths, found...)
	}

	for _, path := range paths {
		for _, step := range storySteps(t, path) {
			text := storyParameter.ReplaceAllStringFunc(step.Text, bindParameter)

			_, resolveErr := registry.Resolve(text, api.OCPP16)
			if resolveErr != nil {
				t.Errorf("%s:%d: %q: %v", path, step.Position.Line, text, resolveErr)
			}
		}
	}
}

// Test_scenarios_v16_quotedAndWordArguments checks the values a story step
// gives its keyword: quotes removed and "30 seconds" as 30s.
func Test_scenarios_v16_quotedAndWordArguments(t *testing.T) {
	t.Parallel()

	match, err := registry.Resolve(
		`the CSMS sends ClearCache to station "CP01" within 30 seconds`,
		api.OCPP16,
	)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	if got := match.Args.String("station"); got != "CP01" {
		t.Errorf("station = %#v, want %q", got, "CP01")
	}

	if got := match.Args.Duration("timeout"); got != 30*time.Second {
		t.Errorf("timeout = %#v, want %v", got, 30*time.Second)
	}
}

// storySteps parses the story at path and returns all its steps.
func storySteps(t *testing.T, path string) []ast.Step {
	t.Helper()

	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	parsed, err := story.Parse(path, src)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	steps := slices.Concat(parsed.Background, parsed.Setup)

	for _, scenario := range parsed.Scenarios {
		steps = append(steps, scenario.Steps...)
	}

	return append(steps, parsed.Teardown...)
}

// bindParameter returns the shipped value of a {name} story parameter, or
// "1" for a parameter the shipped octane.yml leaves to the operator.
func bindParameter(placeholder string) string {
	if value, ok := shippedParameters[placeholder[1:len(placeholder)-1]]; ok {
		return value
	}

	return "1"
}
