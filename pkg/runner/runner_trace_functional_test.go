// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/runner"
)

// patternTraceFixture registers a mock station and sends one frame on it.
const patternTraceFixture = "a mock station sends one Heartbeat"

// traceFixtureFrame is the frame the fixture keyword sends.
const traceFixtureFrame = `[2,"t1","Heartbeat",{}]`

// registerTraceFixture registers the fixture keyword of
// TestRun_FillsTheStoryTrace.
func registerTraceFixture() {
	registry.Register(api.Keyword{
		Pattern:     patternTraceFixture,
		Layer:       api.LayerPrimitive,
		OCPPVersion: 0,
		Func: func(ctx context.Context, state api.State, _ api.Args) error {
			state.RegisterStation("CP01", mock.NewMockStation())

			value, err := state.Station("CP01")
			if err != nil {
				return err //nolint:wrapcheck // test fixture
			}

			return value.SendText(ctx, []byte(traceFixtureFrame)) //nolint:wrapcheck // test fixture
		},
	})
}

// storyTrace sends one frame and passes.
const storyTrace = `Meta
    Name:      One frame on the wire
    Id:        one_frame
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Send one frame
    When  a mock station sends one Heartbeat
`

// TestRun_FillsTheStoryTrace checks that a story result carries the
// frames the story exchanged, so reports and octane compare see them,
// and that --no-trace-on-pass leaves the trace out of a passed story.
func TestRun_FillsTheStoryTrace(t *testing.T) {
	t.Parallel()

	for _, noTraceOnPass := range []bool{false, true} {
		storyDir := t.TempDir()
		writeFile(t, storyDir+"/one_frame.story", storyTrace)

		cfg := noopCfg(storyDir)
		cfg.NoTraceOnPass = noTraceOnPass

		result, err := runner.Run(context.Background(), cfg)
		if err != nil {
			t.Fatalf("runner.Run: %v", err)
		}

		story := storyResultsByTestID(result.Stories)["one_frame"]
		if story.Status != runner.StatusPassed {
			t.Fatalf("status %v, want passed; findings %+v", story.Status, story.Findings)
		}

		if noTraceOnPass {
			if story.Trace != nil {
				t.Errorf("NoTraceOnPass: Trace = %+v, want nil", story.Trace)
			}

			continue
		}

		if story.Trace == nil || len(story.Trace.Frames) != 1 || string(story.Trace.Frames[0]) != traceFixtureFrame {
			t.Errorf("Trace = %+v, want one frame %s", story.Trace, traceFixtureFrame)
		}
	}
}
