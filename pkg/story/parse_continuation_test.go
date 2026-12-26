// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package story_test

import (
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// continuationStory has a step that wraps onto two more lines, followed by
// a step on one line, and a Teardown with two bare actions.
const continuationStory = `Meta
    Name:        Continuation lines
    Id:          continuation_lines
    Spec-Ref:    OCPP-J 1.6 -5.12 RemoteStopTransaction
    Tags:        transaction
    Stations:    1

Scenario: a wrapped step
    When  the CSMS sends RemoteStopTransaction
          with transactionId 1
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to RemoteStopTransaction with status "Accepted"

Teardown
    Disconnect station "CP01"
    Disconnect station "CP02"
`

// TestParse_continuationLines checks that a line with no step keyword,
// indented deeper than the step above it, continues that step, and that a
// bare action at step indent stays a step of its own.
func TestParse_continuationLines(t *testing.T) {
	t.Parallel()

	parsed, err := story.Parse("continuation.story", []byte(continuationStory))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(parsed.Scenarios) != 1 {
		t.Fatalf("scenarios = %d, want 1", len(parsed.Scenarios))
	}

	wantSteps := []ast.Step{
		{
			Kind: ast.StepWhen,
			Text: `the CSMS sends RemoteStopTransaction with transactionId 1` +
				` to station "CP01" within 30 seconds`,
		},
		{
			Kind: ast.StepThen,
			Text: `station "CP01" responds to RemoteStopTransaction with status "Accepted"`,
		},
	}

	assertSteps(t, parsed.Scenarios[0].Steps, wantSteps)

	wantTeardown := []ast.Step{
		{Kind: ast.StepAction, Text: `Disconnect station "CP01"`},
		{Kind: ast.StepAction, Text: `Disconnect station "CP02"`},
	}

	assertSteps(t, parsed.Teardown, wantTeardown)
}

// TestParse_continuationWithColon checks that a line with a colon, such as a
// payload in JSON, continues a step too.
func TestParse_continuationWithColon(t *testing.T) {
	t.Parallel()

	const src = `Meta
    Name:        Payload
    Id:          payload
    Spec-Ref:    OCPP 2.0.1 Part 2 -G02 Heartbeat
    Tags:        ocpp2.0.1
    Stations:    1

Scenario: a payload
    When  station "CP01" sends ClearCache
          {"customData": {"vendorId": "EVCore",
          "note": "a: b"}}
    Then  the CSMS answers within 30 seconds
`

	parsed, err := story.Parse("payload.story", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	assertSteps(t, parsed.Scenarios[0].Steps, []ast.Step{
		{
			Kind: ast.StepWhen,
			Text: `station "CP01" sends ClearCache {"customData": {"vendorId": "EVCore", "note": "a: b"}}`,
		},
		{Kind: ast.StepThen, Text: `the CSMS answers within 30 seconds`},
	})
}

// assertSteps compares the kind and text of each step.
func assertSteps(t *testing.T, got, want []ast.Step) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("steps = %d (%+v), want %d", len(got), got, len(want))
	}

	for idx := range want {
		if got[idx].Kind != want[idx].Kind || got[idx].Text != want[idx].Text {
			t.Errorf(
				"step %d = %v %q, want %v %q",
				idx, got[idx].Kind, got[idx].Text, want[idx].Kind, want[idx].Text,
			)
		}
	}
}

// No story of the suite has a Setup, a Parallel block or a Cache-TTL.
func TestParse_setupParallelAndCacheTTL(t *testing.T) {
	t.Parallel()

	parsed, err := story.Parse("sections.story", []byte(`Meta
    Name:        Sections
    Id:          sections
    Tags:        helper
    Stations:    2
    Cache-TTL:   24h

Setup
    Given one

Scenario: a parallel block
    When  two
Parallel
    When  three
    When  four
End-Parallel
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	assertSteps(t, parsed.Setup, []ast.Step{{Kind: ast.StepGiven, Text: "one"}})
	assertSteps(t, parsed.Scenarios[0].Steps, []ast.Step{
		{Kind: ast.StepWhen, Text: "two"},
		{Kind: ast.StepWhen, Text: "three"},
		{Kind: ast.StepWhen, Text: "four"},
	})

	if ttl := parsed.Meta.CacheTTL; ttl == nil || *ttl != 24*time.Hour {
		t.Errorf("Cache-TTL = %v, want 24h", ttl)
	}
}
