// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	patternStatusWithErrorCode = "station {station:string} sends StatusNotification for connector" +
		" {connectorId:int} with status {status:string} and errorCode {errorCode:string}"
	patternAcknowledgesStatus = "the CSMS acknowledges the status within {timeout:duration}"
	statusFaulted             = "Faulted"
	errorConnectorLockFailure = "ConnectorLockFailure"
)

// statusErrorArgs returns the arguments of the errorCode step.
func statusErrorArgs(status, errorCode string) api.Args {
	return api.NewArgs(map[string]any{
		"station":     stationHandle,
		"connectorId": 1,
		"status":      status,
		"errorCode":   errorCode,
	})
}

// OCPP 1.6 sections 4.9 and 6.47: a StatusNotification.req carries the
// errorCode and status of a connector.
func Test_sendStatusNotificationWithError_sendsErrorCode(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{msgTypeCallResult, "octane-statusnotification-1", map[string]any{}})
	state := newState(t, station)

	err := resolveFunc(t, patternStatusWithErrorCode)(
		context.Background(), state, statusErrorArgs(statusFaulted, errorConnectorLockFailure),
	)
	if err != nil {
		t.Fatalf("send: unexpected error: %v", err)
	}

	payload := requireSentCallPayload(t, station, "send", actionStatusNotification)
	if payload["errorCode"] != errorConnectorLockFailure {
		t.Errorf("payload.errorCode: want %q, got %v", errorConnectorLockFailure, payload["errorCode"])
	}

	if payload["status"] != statusFaulted {
		t.Errorf("payload.status: want %q, got %v", statusFaulted, payload["status"])
	}

	ack := resolveFunc(t, patternAcknowledgesStatus)

	err = ack(context.Background(), state, api.NewArgs(map[string]any{"timeout": defaultTimeout}))
	if err != nil {
		t.Errorf("acknowledge: want nil, got %v", err)
	}
}

// Section 7.6 lists the ChargePointErrorCode values; another value is not
// sent.
func Test_sendStatusNotificationWithError_rejectsUnknownValues(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, status, errorCode string }{
		{"error code", statusFaulted, "LockStuck"},
		{"status", "Broken", errorConnectorLockFailure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)

			err := resolveFunc(t, patternStatusWithErrorCode)(
				context.Background(), state, statusErrorArgs(tc.status, tc.errorCode),
			)
			if err == nil {
				t.Fatal("send: want error, got nil")
			}

			if len(station.SentFrames()) != 0 {
				t.Errorf("sent frames: want none, got %d", len(station.SentFrames()))
			}
		})
	}
}
