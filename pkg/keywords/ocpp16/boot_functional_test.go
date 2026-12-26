// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const sendBootNotificationFailure = "sendBootNotification: %v"

// ── sendBootNotification tests ───────────────────────────────────────────────

// Test_sendBootNotification_sendsCALLFrame verifies that the keyword sends a
// CALL frame with action="BootNotification" and a payload containing "reason".
func Test_sendBootNotification_sendsCALLFrame(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{
		msgTypeCallResult, "octane-bootnotification-1",
		map[string]any{
			"currentTime": currentTimeValid,
			"interval":    float64(heartbeatIntervalInRange),
			"status":      statusAccepted,
		},
	})
	state := newState(t, station)

	fn := resolveFunc(t, patternSendBoot)
	args := api.NewArgs(map[string]any{
		"station": stationHandle,
		"reason":  reasonNormal,
	})

	err := fn(context.Background(), state, args)
	if err != nil {
		t.Fatalf("sendBootNotification: unexpected error: %v", err)
	}

	payload := requireSentCallPayload(
		t,
		station,
		"sendBootNotification",
		actionBootNotification,
	)
	if _, exists := payload["chargePointVendor"]; !exists {
		t.Error("payload missing chargePointVendor field")
	}
}

// Test_sendBootNotification_errorOnMissingStation verifies that the keyword
// returns an error when no station is registered.
func Test_sendBootNotification_errorOnMissingStation(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()

	fn := resolveFunc(t, patternSendBoot)
	args := api.NewArgs(map[string]any{
		"station": stationHandle,
		"reason":  reasonNormal,
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error(
				"sendBootNotification: expected panic on unregistered station, got none",
			)
		}
	}()

	_ = fn(context.Background(), state, args)
}

// ── csmsRespondsWithStatus tests ─────────────────────────────────────────────

// Test_csmsRespondsWithStatus_acceptsMatchingStatus verifies that the keyword
// passes when the CALLRESULT status matches the expected value.
func Test_csmsRespondsWithStatus_acceptsMatchingStatus(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-bootnotification-1",
		map[string]any{
			"currentTime": currentTimeValid,
			"interval":    float64(heartbeatIntervalInRange),
			"status":      statusAccepted,
		},
	})

	sendFn := resolveFunc(t, patternSendBoot)
	sendArgs := api.NewArgs(map[string]any{
		"station": stationHandle,
		"reason":  reasonNormal,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf(sendBootNotificationFailure, err)
	}

	respondFn := resolveFunc(t, patternCSMSResponds)
	respondArgs := api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	})

	err := respondFn(context.Background(), state, respondArgs)
	if err != nil {
		t.Errorf("csmsRespondsWithStatus: want nil, got %v", err)
	}
}

// Test_csmsRespondsWithStatus_errorOnWrongStatus verifies that the keyword
// returns an error when the CALLRESULT status does not match the expected value.
func Test_csmsRespondsWithStatus_errorOnWrongStatus(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-bootnotification-1",
		map[string]any{
			"currentTime": currentTimeValid,
			"interval":    float64(heartbeatIntervalInRange),
			"status":      statusRejected,
		},
	})

	sendFn := resolveFunc(t, patternSendBoot)
	sendArgs := api.NewArgs(map[string]any{
		"station": stationHandle,
		"reason":  reasonNormal,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf(sendBootNotificationFailure, err)
	}

	respondFn := resolveFunc(t, patternCSMSResponds)
	respondArgs := api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	})

	err := respondFn(context.Background(), state, respondArgs)
	if err == nil {
		t.Error("csmsRespondsWithStatus: want error for wrong status, got nil")
	}
}

// Test_csmsRespondsWithStatus_errorWithNoPending verifies that the keyword
// returns an error when called without a preceding sendBootNotification.
func Test_csmsRespondsWithStatus_errorWithNoPending(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternCSMSResponds)
	args := api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	})

	err := fn(context.Background(), state, args)
	if err == nil {
		t.Error(
			"csmsRespondsWithStatus: want error without prior send, got nil",
		)
	}
}

// ── stationIsInRegisteredState tests ─────────────────────────────────────────

// Test_stationIsInRegisteredState_passesAfterAccepted verifies that the keyword
// passes when the registered stash flag is present.
func Test_stationIsInRegisteredState_passesAfterAccepted(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	state.Stash("ocpp16:registered:"+stationHandle, true)

	fn := resolveFunc(t, patternStationRegistered)
	args := api.NewArgs(map[string]any{"station": stationHandle})

	err := fn(context.Background(), state, args)
	if err != nil {
		t.Errorf("stationIsInRegisteredState: want nil, got %v", err)
	}
}

// Test_stationIsInRegisteredState_failsWhenNotRegistered verifies that the
// keyword returns an error when no registered stash flag is present.
func Test_stationIsInRegisteredState_failsWhenNotRegistered(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternStationRegistered)
	args := api.NewArgs(map[string]any{"station": stationHandle})

	err := fn(context.Background(), state, args)
	if err == nil {
		t.Error(
			"stationIsInRegisteredState: want error when not registered, got nil",
		)
	}
}

// ── responseIncludesHeartbeatInterval tests ───────────────────────────────────

// bootConf runs the BootNotification send keyword and the CSMS response
// keyword against a queued CALLRESULT with the given payload, and returns
// the error of the response keyword.
func bootConf(t *testing.T, state *mock.State, station *mock.Station, payload map[string]any) error {
	t.Helper()

	station.QueueFrame([]any{msgTypeCallResult, "octane-bootnotification-1", payload})

	sendFn := resolveFunc(t, patternSendBoot)
	sendArgs := api.NewArgs(map[string]any{
		"station": stationHandle,
		"reason":  reasonNormal,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf(sendBootNotificationFailure, err)
	}

	respondFn := resolveFunc(t, patternCSMSResponds)
	respondArgs := api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	})

	return respondFn(context.Background(), state, respondArgs)
}

// bootConfPayload returns a valid BootNotification.conf payload with the
// given interval.
func bootConfPayload(interval any) map[string]any {
	return map[string]any{
		"currentTime": currentTimeValid,
		"interval":    interval,
		"status":      statusAccepted,
	}
}

// checkInterval runs the heartbeatInterval assertion keyword.
func checkInterval(t *testing.T, state *mock.State) error {
	t.Helper()

	fn := resolveFunc(t, patternHBInterval)
	args := api.NewArgs(map[string]any{
		"min": heartbeatIntervalMin,
		"max": heartbeatIntervalMax,
	})

	return fn(context.Background(), state, args)
}

// Test_responseIncludesHeartbeatInterval_passesInRange verifies that the
// keyword passes when the interval of BootNotification.conf is within
// [min, max].
func Test_responseIncludesHeartbeatInterval_passesInRange(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := bootConf(t, state, station, bootConfPayload(float64(heartbeatIntervalInRange))); err != nil {
		t.Fatalf("csmsRespondsWithStatus: %v", err)
	}

	if err := checkInterval(t, state); err != nil {
		t.Errorf("responseIncludesHeartbeatInterval: want nil, got %v", err)
	}
}

// Test_responseIncludesHeartbeatInterval_failsOutOfRange verifies that the
// keyword returns an error when the interval is outside [min, max].
func Test_responseIncludesHeartbeatInterval_failsOutOfRange(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := bootConf(t, state, station, bootConfPayload(float64(heartbeatIntervalTooLow))); err != nil {
		t.Fatalf("csmsRespondsWithStatus: %v", err)
	}

	if err := checkInterval(t, state); err == nil {
		t.Error("responseIncludesHeartbeatInterval: want error for out-of-range interval, got nil")
	}
}

// Test_responseIncludesHeartbeatInterval_limits verifies that min and max
// belong to the range.
func Test_responseIncludesHeartbeatInterval_limits(t *testing.T) {
	t.Parallel()

	for interval, want := range map[int]bool{
		heartbeatIntervalMin - 1: false,
		heartbeatIntervalMin:     true,
		heartbeatIntervalMax:     true,
		heartbeatIntervalMax + 1: false,
	} {
		station := mock.NewMockStation()
		state := newState(t, station)

		if err := bootConf(t, state, station, bootConfPayload(float64(interval))); err != nil {
			t.Fatalf("csmsRespondsWithStatus: %v", err)
		}

		if err := checkInterval(t, state); (err == nil) != want {
			t.Errorf("interval %d: error = %v, want it accepted: %t", interval, err, want)
		}
	}
}

// Test_responseIncludesHeartbeatInterval_failsWithoutConf verifies that the
// keyword returns an error when no BootNotification.conf was received.
func Test_responseIncludesHeartbeatInterval_failsWithoutConf(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := checkInterval(t, state); err == nil {
		t.Error("responseIncludesHeartbeatInterval: want error without a BootNotification.conf, got nil")
	}
}

// Test_csmsRespondsWithStatus_failsOnOCPP2xName verifies that a
// BootNotification.conf with the OCPP 2.x field "heartbeatInterval" instead
// of the OCPP 1.6 field "interval" fails: interval is required and no other
// field is allowed (OCPP 1.6 section 6.4, OCPP-J 1.6 errata v1.0 item 3.1).
func Test_csmsRespondsWithStatus_failsOnOCPP2xName(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	err := bootConf(t, state, station, map[string]any{
		"currentTime":       currentTimeValid,
		"heartbeatInterval": float64(heartbeatIntervalInRange),
		"status":            statusAccepted,
	})
	if err == nil {
		t.Error("csmsRespondsWithStatus: want error for heartbeatInterval instead of interval, got nil")
	}
}

// Test_csmsRespondsWithStatus_failsOnFraction verifies that an interval
// that is not an integer fails (OCPP 1.6 section 6.4 types it as integer).
func Test_csmsRespondsWithStatus_failsOnFraction(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	err := bootConf(t, state, station, bootConfPayload(float64(heartbeatIntervalInRange)+0.5))
	if err == nil {
		t.Error("csmsRespondsWithStatus: want error for a fractional interval, got nil")
	}
}

// ── responseIncludesCurrentTime tests ────────────────────────────────────────

// Test_responseIncludesCurrentTime_passesValidISO8601 verifies that the keyword
// passes after a BootNotification.conf with a valid currentTime.
func Test_responseIncludesCurrentTime_passesValidISO8601(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := bootConf(t, state, station, bootConfPayload(float64(heartbeatIntervalInRange))); err != nil {
		t.Fatalf("csmsRespondsWithStatus: %v", err)
	}

	fn := resolveFunc(t, patternCurrentTime)

	if err := fn(context.Background(), state, api.NewArgs(map[string]any{})); err != nil {
		t.Errorf("responseIncludesCurrentTime: want nil, got %v", err)
	}
}

// Test_responseIncludesCurrentTime_failsWithoutConf verifies that the keyword
// returns an error when no BootNotification.conf was received.
func Test_responseIncludesCurrentTime_failsWithoutConf(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternCurrentTime)

	if err := fn(context.Background(), state, api.NewArgs(map[string]any{})); err == nil {
		t.Error("responseIncludesCurrentTime: want error without a BootNotification.conf, got nil")
	}
}

// Test_csmsRespondsWithStatus_failsOnInvalidCurrentTime verifies that a
// currentTime that is not in ISO 8601 notation fails (OCPP 1.6 section 3.15).
func Test_csmsRespondsWithStatus_failsOnInvalidCurrentTime(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	payload := bootConfPayload(float64(heartbeatIntervalInRange))
	payload["currentTime"] = currentTimeInvalid

	if err := bootConf(t, state, station, payload); err == nil {
		t.Error("csmsRespondsWithStatus: want error for an invalid currentTime, got nil")
	}
}

// Test_csmsRespondsWithStatus_failsOnCallError verifies that a CALLERROR
// answer fails the step and names the error code.
func Test_csmsRespondsWithStatus_failsOnCallError(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		float64(4), "octane-bootnotification-1", "InternalError", "boom", map[string]any{},
	})

	err := bootConf(t, state, station, bootConfPayload(float64(heartbeatIntervalInRange)))
	if err == nil || !strings.Contains(err.Error(), "CALLERROR InternalError") {
		t.Errorf("csmsRespondsWithStatus: want CALLERROR InternalError, got %v", err)
	}
}

// Test_csmsRespondsWithStatus_failsOnOtherMessageID verifies that a
// CALLRESULT for another message id fails (OCPP-J 1.6 section 4.1.4).
func Test_csmsRespondsWithStatus_failsOnOtherMessageID(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{msgTypeCallResult, "other-id", bootConfPayload(float64(heartbeatIntervalInRange))})

	sendFn := resolveFunc(t, patternSendBoot)
	sendArgs := api.NewArgs(map[string]any{
		"station": stationHandle,
		"reason":  reasonNormal,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf(sendBootNotificationFailure, err)
	}

	respondFn := resolveFunc(t, patternCSMSResponds)

	err := respondFn(context.Background(), state, api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	}))
	if err == nil {
		t.Error("csmsRespondsWithStatus: want error for a CALLRESULT with another message id, got nil")
	}
}

// Test_csmsRespondsWithStatus_setsRegisteredFlag verifies that when status is
// "Accepted", the registered stash flag is set for the station.
func Test_csmsRespondsWithStatus_setsRegisteredFlag(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-bootnotification-1",
		map[string]any{
			"currentTime": currentTimeValid,
			"interval":    float64(heartbeatIntervalInRange),
			"status":      statusAccepted,
		},
	})

	sendFn := resolveFunc(t, patternSendBoot)
	sendArgs := api.NewArgs(map[string]any{
		"station": stationHandle,
		"reason":  reasonNormal,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf(sendBootNotificationFailure, err)
	}

	respondFn := resolveFunc(t, patternCSMSResponds)
	respondArgs := api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	})

	if err := respondFn(context.Background(), state, respondArgs); err != nil {
		t.Fatalf("csmsRespondsWithStatus: %v", err)
	}

	registeredFn := resolveFunc(t, patternStationRegistered)
	registeredArgs := api.NewArgs(map[string]any{"station": stationHandle})

	err := registeredFn(context.Background(), state, registeredArgs)
	if err != nil {
		t.Errorf(
			"stationIsInRegisteredState: want nil after Accepted boot, got %v",
			err,
		)
	}
}
