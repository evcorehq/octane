// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/runner"
)

// Fixture steps for ADR 0034.
const (
	failsOnWire  = "the CSMS breaks the specification"
	failsRefused = "the CSMS refuses the command of the operator"
	failsOnSetup = "nobody can reach the control adapter"
	stepUnknown  = "do what no keyword knows"
)

var errWire = errors.New("want Accepted, got Rejected")

func registerFailureFixtures() {
	for pattern, failure := range map[string]error{
		failsOnWire:  errWire,
		failsRefused: &control.Error{Operation: control.OpSendCommand, StatusCode: http.StatusBadGateway, Code: "csms_refused"},
		failsOnSetup: &control.Error{Operation: control.OpSendCommand, StatusCode: http.StatusServiceUnavailable},
	} {
		registry.Register(api.Keyword{
			Pattern: pattern,
			Layer:   api.LayerPrimitive,
			Func: func(context.Context, api.State, api.Args) error {
				return fmt.Errorf("fixture: %w", failure)
			},
		})
	}
}

// failureStory returns a story of OCPP 1.6 with these steps.
func failureStory(id, depends string, steps ...string) string {
	return `Meta
    Name:      Failure class
    Id:        ` + id + `
    Tags:      ocpp16
    Spec-Ref:  OCPP-J 1.6 §4.6 Heartbeat
    Stations:  1
    Timeout:   10s
` + depends + `
Scenario: Fails
    When  ` + strings.Join(steps, "\n    When  ") + `

Teardown
    ` + failsOnSetup + `
`
}

// The first step that fails decides the class of the failure. A dependent gets
// the class of its prerequisite, and a story that passes has none, whatever
// its Teardown does.
func Test_runner_FailureClass(t *testing.T) {
	t.Parallel()

	const dependsOnSetup = "    Depends:\n      - id:    setup_first\n        scope: per-station\n"

	tests := map[string]struct {
		depends string
		steps   []string
		status  runner.Status
		failure runner.Failure
	}{
		"passes": {steps: []string{"wait 0s"}, status: runner.StatusPassed},
		"wire_first": {
			steps:   []string{failsOnWire, failsOnSetup},
			status:  runner.StatusFailed,
			failure: runner.FailureWire,
		},
		"setup_first": {
			steps:   []string{failsOnSetup, failsOnWire},
			status:  runner.StatusFailed,
			failure: runner.FailureSetup,
		},
		"refused_first": {
			steps:   []string{failsRefused, failsOnSetup},
			status:  runner.StatusFailed,
			failure: runner.FailureWire,
		},
		"unknown_step": {steps: []string{stepUnknown}, status: runner.StatusFailed, failure: runner.FailureSetup},
		"dependent": {
			depends: dependsOnSetup, steps: []string{"wait 0s"},
			status: runner.StatusSkipped, failure: runner.FailureSetup,
		},
	}

	storyDir := t.TempDir()
	for id, test := range tests {
		writeFile(t, storyDir+"/"+id+".story", failureStory(id, test.depends, test.steps...))
	}

	result, err := runner.Run(t.Context(), noopCfg(storyDir))
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}

	stories := storyResultsByTestID(result.Stories)
	for id, test := range tests {
		story := stories[id]
		if story.Status != test.status || story.Failure != test.failure {
			t.Errorf("%s: %v %q, want %v %q; findings %+v",
				id, story.Status, story.Failure, test.status, test.failure, story.Findings)
		}

		if story.OCPPVersion != "1.6" || story.SpecRef != "OCPP-J 1.6 §4.6 Heartbeat" {
			t.Errorf("%s: OCPP version %q, Spec-Ref %q", id, story.OCPPVersion, story.SpecRef)
		}
	}
}
