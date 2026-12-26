// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Test_sendStopTransaction_sendsCALLFrameWithAllFields verifies that the keyword
// sends a CALL frame with action="StopTransaction" and all required payload fields.
func Test_sendStopTransaction_sendsCALLFrameWithAllFields(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternSendStopTx)
	args := api.NewArgs(map[string]any{
		"station":       stationHandle,
		"transactionId": transactionIDPositive,
		"meterStop":     meterStopValue,
		"reason":        stopReasonNormal,
	})

	err := fn(context.Background(), state, args)
	if err != nil {
		t.Fatalf("sendStopTransaction: unexpected error: %v", err)
	}

	payload := requireSentCallPayload(
		t,
		station,
		"sendStopTransaction",
		actionStopTransaction,
	)
	if payload["transactionId"] != float64(transactionIDPositive) {
		t.Errorf(
			"payload.transactionId: want %d, got %v",
			transactionIDPositive,
			payload["transactionId"],
		)
	}

	if payload["meterStop"] != float64(meterStopValue) {
		t.Errorf(
			"payload.meterStop: want %d, got %v",
			meterStopValue,
			payload["meterStop"],
		)
	}

	if payload["reason"] != stopReasonNormal {
		t.Errorf(
			"payload.reason: want %q, got %v",
			stopReasonNormal,
			payload["reason"],
		)
	}

	if _, exists := payload["timestamp"]; !exists {
		t.Error("payload missing timestamp field")
	}
}

// Test_csmsAcceptsStopTransaction_passesOnEmptyConf verifies that the keyword
// passes when the CSMS returns an empty CALLRESULT (OCPP 1.6 §6.50).
func Test_csmsAcceptsStopTransaction_passesOnEmptyConf(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-stoptransaction-1",
		map[string]any{},
	})

	sendFn := resolveFunc(t, patternSendStopTx)
	sendArgs := api.NewArgs(map[string]any{
		"station":       stationHandle,
		"transactionId": transactionIDPositive,
		"meterStop":     meterStopValue,
		"reason":        stopReasonNormal,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf("sendStopTransaction: %v", err)
	}

	acceptFn := resolveFunc(t, patternCSMSAcceptsStop)
	acceptArgs := api.NewArgs(map[string]any{"timeout": defaultTimeout})

	err := acceptFn(context.Background(), state, acceptArgs)
	if err != nil {
		t.Errorf("csmsAcceptsStopTransaction: want nil, got %v", err)
	}
}

// Test_csmsAcceptsStopTransaction_errorWithNoPending verifies that the keyword
// returns an error when called without a preceding sendStopTransaction.
func Test_csmsAcceptsStopTransaction_errorWithNoPending(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternCSMSAcceptsStop)
	args := api.NewArgs(map[string]any{"timeout": defaultTimeout})

	err := fn(context.Background(), state, args)
	if err == nil {
		t.Error(
			"csmsAcceptsStopTransaction: want error without prior send, got nil",
		)
	}
}

// Test_sendStopTransaction_failsOnUnknownReason verifies that a reason that
// is not a Reason (OCPP 1.6 section 7.36) fails the step and sends nothing.
func Test_sendStopTransaction_failsOnUnknownReason(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternSendStopTx)

	err := fn(context.Background(), state, api.NewArgs(map[string]any{
		"station":       stationHandle,
		"transactionId": transactionIDPositive,
		"meterStop":     meterStopValue,
		"reason":        "Tired",
	}))
	if err == nil {
		t.Error("sendStopTransaction: want error for reason Tired, got nil")
	}

	if sent := station.SentFrames(); len(sent) != 0 {
		t.Errorf("sendStopTransaction: sent %d frames, want none", len(sent))
	}
}

// Test_sendStopTransaction_usesTheRunningTransaction verifies that the id that
// the CSMS gave to the running transaction replaces the one of the step.
func Test_sendStopTransaction_usesTheRunningTransaction(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	state.Stash("ocpp16:transaction_id", transactionIDPositive)

	err := runKeyword(t, state, patternSendStopTx, map[string]any{
		"station": stationHandle, "transactionId": 1, "meterStop": meterStopValue, "reason": stopReasonNormal,
	})
	if err != nil {
		t.Fatal(err)
	}

	payload := requireSentCallPayload(t, station, "sendStopTransaction", actionStopTransaction)
	if payload["transactionId"] != float64(transactionIDPositive) {
		t.Errorf("transactionId = %v, want %d", payload["transactionId"], transactionIDPositive)
	}
}
