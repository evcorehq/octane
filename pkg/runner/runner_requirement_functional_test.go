// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/runner"
)

// Fixture steps for ADR 0042. Each one has a default requirement.
const (
	failsDefault  = "the CSMS breaks the rule of the keyword"
	failsAnother  = "the CSMS breaks two other rules"
	failsMissing  = "an earlier step left nothing to check"
	failsDefSetup = "nobody can reach the adapter of the keyword"
	failsDefSkip  = "the CSMS does not have the function of the keyword"
)

func registerRequirementFixtures() {
	for pattern, failure := range map[string]error{
		failsDefault: errWire,
		failsAnother: errors.Join(
			&api.RequirementError{Requirement: "OCPP-J 1.6 section 4.2", Err: errWire},
			&api.RequirementError{Requirement: "OCPP 1.6 section 6.4", Err: errWire},
		),
		failsMissing:  api.MissingStepError("no pending call"),
		failsDefSetup: &control.Error{Operation: control.OpSendCommand, StatusCode: http.StatusServiceUnavailable},
		failsDefSkip:  api.ErrNotSupported,
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerPrimitive,
			Requirement: "OCPP 1.6 section 4.2",
			Func: func(context.Context, api.State, api.Args) error {
				return fmt.Errorf("fixture: %w", failure)
			},
		})
	}
}

// A failed step names the requirements that the CSMS broke, in the finding, in
// its text and in the event.
func Test_runner_Requirements(t *testing.T) {
	t.Parallel()

	const inStory = " [OCPP 1.6 section 5.14, OCPP 1.6 section 5.17]"

	tests := map[string]struct {
		step string
		want []string
	}{
		"default":        {failsDefault, []string{"OCPP 1.6 section 4.2"}},
		"story":          {failsDefault + inStory, []string{"OCPP 1.6 section 5.14", "OCPP 1.6 section 5.17"}},
		"no_default":     {failsOnWire, nil},
		"keyword_error":  {failsAnother + inStory, []string{"OCPP-J 1.6 section 4.2", "OCPP 1.6 section 6.4"}},
		"missing_step":   {failsMissing + inStory, nil},
		"setup":          {failsDefSetup + inStory, nil},
		"not_supported":  {failsDefSkip + inStory, nil},
		"unknown_step":   {stepUnknown + inStory, nil},
		"passes_no_list": {"wait 0s" + inStory, nil},
	}

	storyDir := t.TempDir()

	for id, test := range tests {
		writeFile(t, storyDir+"/"+id+".story", strings.Replace(
			failureStory(id, "", test.step), "\nTeardown\n    "+failsOnSetup+"\n", "", 1))
	}

	inEvents := make(map[string][]string)

	cfg := noopCfg(storyDir)
	cfg.Observe = func(event runner.Event) {
		if event.Kind == runner.EventStepFinished {
			inEvents[event.Story.TestID] = event.Step.Requirements
		}
	}

	result, err := runner.Run(t.Context(), cfg)
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}

	stories := storyResultsByTestID(result.Stories)

	// Nobody can blame the CSMS for a step that had nothing to check.
	if got := stories["missing_step"].Failure; got != runner.FailureSetup {
		t.Errorf("failure of a step without an earlier step = %q, want %q", got, runner.FailureSetup)
	}

	for id, test := range tests {
		if !slices.Equal(inEvents[id], test.want) {
			t.Errorf("%s: event names %q, want %q", id, inEvents[id], test.want)
		}

		if id == "passes_no_list" {
			continue
		}

		findings := stories[id].Findings
		if len(findings) != 1 || !slices.Equal(findings[0].Requirements, test.want) {
			t.Errorf("%s: findings %+v, want requirements %q", id, findings, test.want)

			continue
		}

		text := `": ` + strings.Join(test.want, ", ") + ": fixture"
		if len(test.want) > 0 && !strings.Contains(findings[0].Message, text) {
			t.Errorf("%s: message %q, want %q in it", id, findings[0].Message, text)
		}
	}
}
