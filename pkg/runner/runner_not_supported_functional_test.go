// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/runner"
)

// Fixture keywords for ADR 0026.
const (
	patternNotSupportedFixture = "the adapter cannot do this operator step"
	patternTeardownCounter     = "count this teardown step"
	notSupportedFinding        = "cannot run against this CSMS"
	severityWarning            = "warning"
)

// teardownRuns counts the runs of the teardown counter keyword.
var teardownRuns atomic.Int64

// registerNotSupportedFixtures registers a keyword that fails like an
// operator step whose control adapter answers 501 not_supported, and a
// keyword that counts teardown runs.
func registerNotSupportedFixtures() {
	registry.Register(api.Keyword{
		Pattern:     patternNotSupportedFixture,
		Layer:       api.LayerPrimitive,
		OCPPVersion: 0,
		Func: func(context.Context, api.State, api.Args) error {
			return fmt.Errorf("operator step: %w", &control.Error{
				Operation:  control.OpSendCommand,
				StatusCode: http.StatusNotImplemented,
				Code:       "not_supported",
				Message:    "no reservation API",
			})
		},
	})
	registry.Register(api.Keyword{
		Pattern:     patternTeardownCounter,
		Layer:       api.LayerPrimitive,
		OCPPVersion: 0,
		Func: func(context.Context, api.State, api.Args) error {
			teardownRuns.Add(1)

			return nil
		},
	})
}

// storyNotSupported stops at the operator step: the unknown step after it
// would fail the story if it ran.
const storyNotSupported = `Meta
    Name:      Operator step the adapter cannot do
    Id:        not_supported
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Needs an operator action
    Given wait 0s
    When  the adapter cannot do this operator step
    Then  this step is never reached

Teardown
    count this teardown step
`

// storyNotSupportedDependent depends on not_supported.
const storyNotSupportedDependent = `Meta
    Name:      Depends on a story that cannot run
    Id:        not_supported_dependent
    Tags:      helper
    Stations:  1
    Timeout:   10s
    Depends:
      - id:    not_supported
        scope: per-station

Scenario: Never runs its own steps
    When  this step is never reached either
`

// storyFailsThenNotSupported fails a step before the operator step.
const storyFailsThenNotSupported = `Meta
    Name:      Fails before the operator step
    Id:        fails_then_not_supported
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: A failure is a verdict
    Given this step always fails
    When  the adapter cannot do this operator step
`

// TestRun_StepNotSupportedSkipsTheStory checks ADR 0026: a step whose
// error wraps api.ErrNotSupported ends the story as skipped with a
// warning finding, stops its later steps, still runs its teardown, and
// does not count as a failure. A dependent story is skipped with the
// story as its cause.
// A story that failed before such a step stays failed.
func TestRun_StepNotSupportedSkipsTheStory(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, storyDir+"/not_supported.story", storyNotSupported)
	writeFile(t, storyDir+"/not_supported_dependent.story", storyNotSupportedDependent)
	writeFile(t, storyDir+"/fails_then_not_supported.story", storyFailsThenNotSupported)

	before := teardownRuns.Load()

	result, err := runner.Run(context.Background(), noopCfg(storyDir))
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}

	byID := storyResultsByTestID(result.Stories)

	story := byID["not_supported"]
	if story.Status != runner.StatusSkipped || story.Cause != "" {
		t.Errorf("not_supported: status %v cause %q, want skipped with no cause; findings %+v",
			story.Status, story.Cause, story.Findings)
	}

	if !hasWarning(story.Findings, notSupportedFinding) {
		t.Errorf("not_supported: no %q warning in %+v", notSupportedFinding, story.Findings)
	}

	if findingsContain(story.Findings, "never reached") {
		t.Errorf("not_supported: a step after the operator step ran: %+v", story.Findings)
	}

	dependent := byID["not_supported_dependent"]
	if dependent.Status != runner.StatusSkipped || dependent.Cause != "not_supported" {
		t.Errorf("not_supported_dependent: status %v cause %q, want skipped by not_supported",
			dependent.Status, dependent.Cause)
	}

	if !findingsContain(dependent.Findings, "prerequisite not_supported was skipped") {
		t.Errorf("not_supported_dependent: findings %+v", dependent.Findings)
	}

	if got := teardownRuns.Load() - before; got != 1 {
		t.Errorf("teardown ran %d times, want 1", got)
	}

	if got := byID["fails_then_not_supported"].Status; got != runner.StatusFailed {
		t.Errorf("fails_then_not_supported: status %v, want failed", got)
	}

	if result.Summary.Failed != 1 || result.Summary.Skipped != 2 {
		t.Errorf("summary failed=%d skipped=%d, want failed=1 skipped=2",
			result.Summary.Failed, result.Summary.Skipped)
	}
}

// hasWarning reports whether findings hold a warning whose message
// contains substr.
func hasWarning(findings []runner.Finding, substr string) bool {
	for _, finding := range findings {
		if finding.Severity == severityWarning && findingsContain([]runner.Finding{finding}, substr) {
			return true
		}
	}

	return false
}
