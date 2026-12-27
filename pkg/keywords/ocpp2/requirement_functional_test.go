// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/internal/requirement"
	"github.com/evcorehq/octane/pkg/keywords/api"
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

// checksCSMS reports whether a step checks what the CSMS does. A CSMS that is
// not reachable breaks no requirement.
func checksCSMS(text string) bool {
	return strings.HasPrefix(text, "the CSMS ") && text != "the CSMS is reachable" ||
		strings.Contains(text, " and gets HTTP status ")
}

// Each step of a shipped story that checks the CSMS names a requirement: its
// own, or the one of its keyword.
func Test_stories_nameRequirements(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob("../../../scenarios/v2*/*.story")
	if err != nil || len(paths) == 0 {
		t.Fatalf("stories = %v, %v", paths, err)
	}

	for _, path := range paths {
		parsed := parseStory(t, path)

		for _, version := range versionsOf(parsed) {
			for _, step := range steps(parsed) {
				if !checksCSMS(step.Text) || len(step.Requirements) > 0 {
					continue
				}

				match, err := registry.Resolve(step.Text, version)
				if err != nil || match.Keyword.Requirement == "" {
					t.Errorf("%s:%d: %q names no requirement (%v)", path, step.Position.Line, step.Text, err)
				}
			}
		}
	}
}

// A CSMS that does not answer breaks the requirement about the answer to that
// message. The requirement of an answer with a value is the one of the step.
func Test_csmsAnswers_requirement(t *testing.T) {
	t.Parallel()

	const refusal = `"InternalError","",{}]`

	for name, test := range map[string]struct {
		version            api.OCPPVersion
		send, answer, step string
		want               []string
	}{
		"rule of the message": {
			api.OCPP201, `station "CP01" sends MeterValues {"evseId": 1, "meterValue": [` +
				`{"timestamp": "2026-01-02T03:04:05Z", "sampledValue": [{"value": 1}]}]}`,
			`[4,"octane-metervalues-hegozy2b7k-1",` + refusal, `the CSMS answers within 1 second`,
			[]string{"J01.FR.18"},
		},
		"no rule of the message": {
			api.OCPP201, sendHeartbeat, `[4,"octane-heartbeat-hegozy2b7k-1",` + refusal,
			`the CSMS answers within 1 second`, nil,
		},
		"answer that is not valid": {
			api.OCPP201, `station "CP01" sends MeterValues {"evseId": 1, "meterValue": [` +
				`{"timestamp": "2026-01-02T03:04:05Z", "sampledValue": [{"value": 1}]}]}`,
			`[3,"octane-metervalues-hegozy2b7k-1",{"customData":1}]`, `the CSMS answers within 1 second`,
			[]string{"Part 4 section 4.1.7"},
		},
		"value of the step": {
			api.OCPP201, `station "CP01" sends MeterValues {"evseId": 1, "meterValue": [` +
				`{"timestamp": "2026-01-02T03:04:05Z", "sampledValue": [{"value": 1}]}]}`,
			`[4,"octane-metervalues-hegozy2b7k-1",` + refusal, `the CSMS answers {} within 1 second`, nil,
		},
	} {
		s := newScript()
		s.version = test.version
		s.pass(t, test.send)
		s.csms(t, test.answer)

		if got := api.BrokenRequirements(s.step(t, test.step)); !slices.Equal(got, test.want) {
			t.Errorf("%s: requirements = %v, want %v", name, got, test.want)
		}
	}
}
