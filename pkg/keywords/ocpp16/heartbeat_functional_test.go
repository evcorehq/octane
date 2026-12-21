// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// ── sendHeartbeat tests ───────────────────────────────────────────────────────

// Test_sendHeartbeat_sendsCALLFrame verifies that the keyword sends a CALL
// frame with action="Heartbeat" and an empty payload map.
func Test_sendHeartbeat_sendsCALLFrame(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{
		msgTypeCallResult, "octane-heartbeat-1",
		map[string]any{"currentTime": currentTimeValid},
	})
	state := newState(t, station)

	fn := resolveFunc(t, patternSendHeartbeat)
	args := api.NewArgs(map[string]any{"station": stationHandle})

	err := fn(context.Background(), state, args)
	if err != nil {
		t.Fatalf("sendHeartbeat: unexpected error: %v", err)
	}

	payload := requireSentCallPayload(
		t,
		station,
		"sendHeartbeat",
		actionHeartbeat,
	)
	if len(payload) != emptyCollectionCount {
		t.Errorf("Heartbeat payload: want empty map, got %v", payload)
	}
}

// ── csmsRespondsToHeartbeat tests ────────────────────────────────────────────

// Test_csmsRespondsToHeartbeat_passesOnValidResponse verifies that the keyword
// passes when the CSMS returns a valid Heartbeat.conf with currentTime.
func Test_csmsRespondsToHeartbeat_passesOnValidResponse(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-heartbeat-1",
		map[string]any{"currentTime": currentTimeValid},
	})

	sendFn := resolveFunc(t, patternSendHeartbeat)
	sendArgs := api.NewArgs(map[string]any{"station": stationHandle})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf("sendHeartbeat: %v", err)
	}

	respondFn := resolveFunc(t, patternCSMSRespondsHB)
	respondArgs := api.NewArgs(map[string]any{"timeout": defaultTimeout})

	err := respondFn(context.Background(), state, respondArgs)
	if err != nil {
		t.Errorf("csmsRespondsToHeartbeat: want nil, got %v", err)
	}
}

// ── heartbeatResponseIncludesCurrentTime tests ───────────────────────────────

// Test_heartbeatResponseIncludesCurrentTime_passesValid verifies that the
// keyword passes after a Heartbeat.conf with a valid currentTime.
func Test_heartbeatResponseIncludesCurrentTime_passesValid(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := heartbeatConf(t, state, station, map[string]any{"currentTime": currentTimeValid}); err != nil {
		t.Fatalf("csmsRespondsToHeartbeat: %v", err)
	}

	fn := resolveFunc(t, patternHBCurrentTime)

	if err := fn(context.Background(), state, api.NewArgs(map[string]any{})); err != nil {
		t.Errorf("heartbeatResponseIncludesCurrentTime: want nil, got %v", err)
	}
}

// Test_heartbeatResponseIncludesCurrentTime_failsWithoutConf verifies that
// the keyword returns an error when no Heartbeat.conf was received.
func Test_heartbeatResponseIncludesCurrentTime_failsWithoutConf(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternHBCurrentTime)

	if err := fn(context.Background(), state, api.NewArgs(map[string]any{})); err == nil {
		t.Error("heartbeatResponseIncludesCurrentTime: want error without a Heartbeat.conf, got nil")
	}
}

// Test_csmsRespondsToHeartbeat_failsOnMissingCurrentTime verifies that a
// Heartbeat.conf without its required currentTime fails (OCPP 1.6 section
// 6.30).
func Test_csmsRespondsToHeartbeat_failsOnMissingCurrentTime(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := heartbeatConf(t, state, station, map[string]any{}); err == nil {
		t.Error("csmsRespondsToHeartbeat: want error for a missing currentTime, got nil")
	}
}

// heartbeatConf runs the Heartbeat send keyword and the CSMS response
// keyword against a queued CALLRESULT with the given payload, and returns
// the error of the response keyword.
func heartbeatConf(t *testing.T, state *mock.State, station *mock.Station, payload map[string]any) error {
	t.Helper()

	station.QueueFrame([]any{msgTypeCallResult, "octane-heartbeat-1", payload})

	sendFn := resolveFunc(t, patternSendHeartbeat)
	if err := sendFn(context.Background(), state, api.NewArgs(map[string]any{"station": stationHandle})); err != nil {
		t.Fatalf("sendHeartbeat: %v", err)
	}

	respondFn := resolveFunc(t, patternCSMSRespondsHB)

	return respondFn(context.Background(), state, api.NewArgs(map[string]any{"timeout": defaultTimeout}))
}
