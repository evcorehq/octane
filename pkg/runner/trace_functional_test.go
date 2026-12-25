// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// errFixture is the error the mock station returns in the failure cases.
var errFixture = errors.New("fixture failure")

// TestRunnerState_TracesEveryFrameInWireOrder checks that a registered
// station records each frame sent or read, as JSON text, in the order of
// the calls, and leaves out a call that failed.
func TestRunnerState_TracesEveryFrameInWireOrder(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	state := newRunnerState(clock.Real(), "", nil, api.Security{}, nil)
	station := mock.NewMockStation()
	station.QueueFrame([]any{3, "1", map[string]any{"status": "Accepted"}})
	station.QueueFrame([]any{2, "c1", "Reset", map[string]any{"type": "Soft"}})
	state.RegisterStation("CP01", station)

	value, err := state.Station("CP01")
	if err != nil {
		t.Fatalf("Station: %v", err)
	}

	sta := value.Station

	if err := sta.Send(ctx, []any{2, "1", "Heartbeat", map[string]any{}}); err != nil {
		t.Fatalf("Send: %v", err)
	}

	if _, err := sta.ExpectText(ctx); err != nil {
		t.Fatalf("ExpectText: %v", err)
	}

	if err := sta.SendText(ctx, []byte(`[2, "2", "Heartbeat", {}]`)); err != nil {
		t.Fatalf("SendText: %v", err)
	}

	if _, err := sta.Expect(ctx); err != nil {
		t.Fatalf("Expect: %v", err)
	}

	station.SetSendError(errFixture)
	station.SetExpectError(errFixture)

	if err := sta.Send(ctx, []any{2, "3", "Heartbeat", map[string]any{}}); !errors.Is(err, errFixture) {
		t.Fatalf("Send: err = %v, want the station's error", err)
	}

	if _, err := sta.Expect(ctx); !errors.Is(err, errFixture) {
		t.Fatalf("Expect: err = %v, want the station's error", err)
	}

	want := []string{
		`[2,"1","Heartbeat",{}]`,
		`[3,"1",{"status":"Accepted"}]`,
		`[2, "2", "Heartbeat", {}]`,
		`[2,"c1","Reset",{"type":"Soft"}]`,
	}

	frames := state.trace.trace().Frames
	got := make([]string, 0, len(frames))

	for _, frame := range frames {
		got = append(got, string(frame))
	}

	if !slices.Equal(got, want) {
		t.Errorf("trace frames:\n got %q\nwant %q", got, want)
	}
}
