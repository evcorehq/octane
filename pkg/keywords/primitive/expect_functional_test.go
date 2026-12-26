// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package primitive_test exercises the expect primitive keywords
// against mock.MockState and mock.MockStation.
// "expect any frame on station {station:string} within {timeout:duration}"
// returns nil when a frame arrives within the timeout and stashes the frame.
// When no frame arrives within the timeout the keyword returns
// *TimeoutError carrying the configured timeout and the deterministic-clock
// deadline.

package primitive_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/primitive" // exposes TimeoutError
)

const (
	// frozenYear is the year component of the deterministic clock value.
	frozenYear = 2026

	// handleExpect is the station handle name used across expect tests.
	handleExpect = "CP05"

	// patternExpectAny is the step text for the expect-any-frame keyword.
	patternExpectAny = "expect any frame on station {station:string}" +
		" within {timeout:duration}"

	// patternExpectOfType is the step text for the expect-frame-of-type
	// keyword.
	patternExpectOfType = "expect a frame of type {messageType:int}" +
		" on station {station:string} within {timeout:duration}"

	// timeoutShort is a very short deadline used to trigger timeout behaviour.
	timeoutShort = time.Millisecond

	// timeoutGenerous is a long deadline used in happy-path tests where the
	// mock returns a frame immediately and no real time elapses.
	timeoutGenerous = 10 * time.Second

	// messageTypeCALL is the OCPP-J message-type code for a CALL frame.
	messageTypeCALL = 2

	// messageTypeCALLRESULT is the OCPP-J message-type code for a CALLRESULT.
	messageTypeCALLRESULT = 3
)

// frozenNow returns a fixed deterministic clock value to inject into MockState
// so that deadline calculations are reproducible across runs
// (constitution principle IV).
func frozenNow() time.Time {
	return time.Date(
		frozenYear, time.January, 1,
		0, 0, 0, 0,
		time.UTC,
	)
}

// Test_primitive_expectAnyFrame_HappyPath verifies that when a frame is
// pre-queued on the mock station the keyword returns nil and stashes the frame.
func Test_primitive_expectAnyFrame_HappyPath(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.SetNow(frozenNow())

	station := mock.NewMockStation()
	station.QueueFrame(
		[]any{
			float64(messageTypeCALL),
			"msg-100",
			"BootNotification",
			map[string]any{},
		},
	)

	state.RegisterStation(handleExpect, station)

	keywordFunc := resolveFunc(t, patternExpectAny)

	args := api.NewArgs(map[string]any{
		"station": handleExpect,
		"timeout": timeoutGenerous,
	})

	// Invariant: keyword must return nil when a frame is available.
	err := keywordFunc(context.Background(), state, args)
	if err != nil {
		t.Fatalf("expectAnyFrame (happy path): unexpected error: %v", err)
	}

	stashed, _ := state.Pop("last_frame:" + handleExpect)
	if frame, ok := stashed.([]any); !ok || len(frame) != 4 || frame[1] != "msg-100" {
		t.Errorf("stashed frame = %v, want the frame msg-100", stashed)
	}
}

// Test_primitive_expectAnyFrame_Timeout verifies that when no frame is
// available and the context deadline elapses the keyword returns *TimeoutError.
func Test_primitive_expectAnyFrame_Timeout(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.SetNow(frozenNow())

	// Empty mock station — Expect will block until context expires.
	station := mock.NewMockStation()
	state.RegisterStation(handleExpect, station)

	keywordFunc := resolveFunc(t, patternExpectAny)

	args := api.NewArgs(map[string]any{
		"station": handleExpect,
		"timeout": timeoutShort,
	})

	err := keywordFunc(context.Background(), state, args)

	// Invariant: a missing frame must produce *TimeoutError.
	if err == nil {
		t.Fatal("expectAnyFrame (no frames): want error, got nil")
	}

	var timeoutErr *primitive.TimeoutError

	if !errors.As(err, &timeoutErr) {
		t.Fatalf(
			"expectAnyFrame: want *primitive.TimeoutError, got %T: %v",
			err,
			err,
		)
	}

	// Invariant: TimeoutError must carry the configured station handle.
	if timeoutErr.Station != handleExpect {
		t.Errorf(
			"TimeoutError.Station: want %q, got %q",
			handleExpect,
			timeoutErr.Station,
		)
	}

	// Invariant: TimeoutError must carry the configured timeout duration.
	if timeoutErr.Timeout != timeoutShort {
		t.Errorf(
			"TimeoutError.Timeout: want %v, got %v",
			timeoutShort,
			timeoutErr.Timeout,
		)
	}

	// Invariant: TimeoutError.Deadline must equal frozenNow + timeout.
	wantDeadline := frozenNow().Add(timeoutShort)

	if !timeoutErr.Deadline.Equal(wantDeadline) {
		t.Errorf(
			"TimeoutError.Deadline: want %v, got %v",
			wantDeadline,
			timeoutErr.Deadline,
		)
	}
}

// Test_primitive_expectFrameOfType_HappyPath verifies that when a queued frame
// has the correct message-type code at index 0 the keyword returns nil.
func Test_primitive_expectFrameOfType_HappyPath(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.SetNow(frozenNow())

	station := mock.NewMockStation()
	// Queue a CALLRESULT frame (type 3).
	station.QueueFrame([]any{
		float64(
			messageTypeCALLRESULT,
		), "msg-200", map[string]any{"status": "Accepted"},
	})

	state.RegisterStation(handleExpect, station)

	keywordFunc := resolveFunc(t, patternExpectOfType)

	args := api.NewArgs(map[string]any{
		"messageType": messageTypeCALLRESULT,
		"station":     handleExpect,
		"timeout":     timeoutGenerous,
	})

	// Invariant: keyword must return nil when a matching frame is queued.
	err := keywordFunc(context.Background(), state, args)
	if err != nil {
		t.Fatalf("expectFrameOfType (happy path): unexpected error: %v", err)
	}
}

// Test_primitive_expectFrameOfType_WrongTypeThenTimeout verifies that frames
// with the wrong message-type code are silently skipped and an eventual timeout
// produces *TimeoutError.
func Test_primitive_expectFrameOfType_WrongTypeThenTimeout(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.SetNow(frozenNow())

	station := mock.NewMockStation()
	// Queue only CALL frames (type 2); the keyword expects type 3.
	station.QueueFrame(
		[]any{
			float64(messageTypeCALL),
			"msg-300",
			"BootNotification",
			map[string]any{},
		},
	)

	state.RegisterStation(handleExpect, station)

	keywordFunc := resolveFunc(t, patternExpectOfType)

	args := api.NewArgs(map[string]any{
		"messageType": messageTypeCALLRESULT,
		"station":     handleExpect,
		"timeout":     timeoutShort,
	})

	err := keywordFunc(context.Background(), state, args)

	// Invariant: wrong-type frames are skipped; timeout returns *TimeoutError.
	if err == nil {
		t.Fatal(
			"expectFrameOfType (wrong type): want error, got nil",
		)
	}

	var timeoutErr *primitive.TimeoutError

	if !errors.As(err, &timeoutErr) {
		t.Fatalf(
			"expectFrameOfType: want *primitive.TimeoutError, got %T: %v",
			err,
			err,
		)
	}

	// Invariant: TimeoutError must identify the correct station handle.
	if timeoutErr.Station != handleExpect {
		t.Errorf(
			"TimeoutError.Station: want %q, got %q",
			handleExpect,
			timeoutErr.Station,
		)
	}
}

// A run that stops is no timeout of the step.
func Test_primitive_expectAnyFrame_stoppedRun(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.SetNow(time.Now())
	state.RegisterStation(handleExpect, mock.NewMockStation())

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	args := api.NewArgs(map[string]any{"station": handleExpect, "timeout": timeoutGenerous})

	err := resolveFunc(t, patternExpectAny)(ctx, state, args)
	if _, ok := errors.AsType[*primitive.TimeoutError](err); ok || !errors.Is(err, context.Canceled) {
		t.Errorf("error %v, want %v and no timeout", err, context.Canceled)
	}
}

// The step waits in real time, also with a clock of another time.
func Test_primitive_expectAnyFrame_waitsWithOtherClock(t *testing.T) {
	t.Parallel()

	const timeout = 50 * time.Millisecond

	state := mock.NewMockState()
	state.SetNow(frozenNow().AddDate(-1, 0, 0))
	state.RegisterStation(handleExpect, mock.NewMockStation())

	start := time.Now()

	args := api.NewArgs(map[string]any{"station": handleExpect, "timeout": timeout})
	if err := resolveFunc(t, patternExpectAny)(t.Context(), state, args); err == nil {
		t.Fatal("want a timeout")
	}

	if waited := time.Since(start); waited < timeout {
		t.Errorf("waited %s, want %s", waited, timeout)
	}
}

// 2.9 is no message type of OCPP-J.
func Test_primitive_expectFrameOfType_fraction(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{2.9, "msg-1", "Heartbeat", map[string]any{}})

	state := mock.NewMockState()
	state.SetNow(time.Now())
	state.RegisterStation(handleExpect, station)

	args := api.NewArgs(map[string]any{
		"messageType": messageTypeCALL, "station": handleExpect, "timeout": timeoutShort,
	})
	if err := resolveFunc(t, patternExpectOfType)(t.Context(), state, args); err == nil {
		t.Error("a frame of type 2.9 passes as type 2")
	}
}
