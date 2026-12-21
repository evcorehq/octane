// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// ── sendStartTransaction tests ────────────────────────────────────────────────

// Test_sendStartTransaction_sendsCALLFrameWithAllFields verifies that the keyword
// sends a CALL frame with action="StartTransaction" and all required payload fields.
func Test_sendStartTransaction_sendsCALLFrameWithAllFields(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{
		msgTypeCallResult, "octane-starttransaction-1",
		map[string]any{
			"transactionId": float64(transactionIDPositive),
			"idTagInfo":     map[string]any{"status": statusAccepted},
		},
	})
	state := newState(t, station)

	fn := resolveFunc(t, patternSendStartTx)
	args := api.NewArgs(map[string]any{
		"station":     stationHandle,
		"connectorId": connectorIDOne,
		"idTag":       idTagValue,
		"meterStart":  meterStartValue,
	})

	err := fn(context.Background(), state, args)
	if err != nil {
		t.Fatalf("sendStartTransaction: unexpected error: %v", err)
	}

	payload := requireSentCallPayload(
		t,
		station,
		"sendStartTransaction",
		actionStartTransaction,
	)
	if payload["connectorId"] != float64(connectorIDOne) {
		t.Errorf(
			"payload.connectorId: want %d, got %v",
			connectorIDOne,
			payload["connectorId"],
		)
	}

	if payload["idTag"] != idTagValue {
		t.Errorf("payload.idTag: want %q, got %v", idTagValue, payload["idTag"])
	}

	if payload["meterStart"] != float64(meterStartValue) {
		t.Errorf(
			"payload.meterStart: want %d, got %v",
			meterStartValue,
			payload["meterStart"],
		)
	}

	if _, exists := payload["timestamp"]; !exists {
		t.Error("payload missing timestamp field")
	}
}

// ── csmsRespondsToStartTransaction tests ──────────────────────────────────────

// Test_csmsRespondsToStartTransaction_acceptsAccepted verifies that the keyword
// passes when the CALLRESULT contains a positive transactionId and accepted status.
func Test_csmsRespondsToStartTransaction_acceptsAccepted(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-starttransaction-1",
		map[string]any{
			"transactionId": float64(transactionIDPositive),
			"idTagInfo":     map[string]any{"status": statusAccepted},
		},
	})

	sendFn := resolveFunc(t, patternSendStartTx)
	sendArgs := api.NewArgs(map[string]any{
		"station":     stationHandle,
		"connectorId": connectorIDOne,
		"idTag":       idTagValue,
		"meterStart":  meterStartValue,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf("sendStartTransaction: %v", err)
	}

	respondFn := resolveFunc(t, patternCSMSRespondsStartTx)
	respondArgs := api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	})

	err := respondFn(context.Background(), state, respondArgs)
	if err != nil {
		t.Errorf("csmsRespondsToStartTransaction: want nil, got %v", err)
	}
}

// Test_csmsRespondsToStartTransaction_stashesTransactionId verifies that after
// a successful response, the transactionId is stashed under transactionIDKey.
func Test_csmsRespondsToStartTransaction_stashesTransactionId(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-starttransaction-1",
		map[string]any{
			"transactionId": float64(transactionIDPositive),
			"idTagInfo":     map[string]any{"status": statusAccepted},
		},
	})

	sendFn := resolveFunc(t, patternSendStartTx)
	sendArgs := api.NewArgs(map[string]any{
		"station":     stationHandle,
		"connectorId": connectorIDOne,
		"idTag":       idTagValue,
		"meterStart":  meterStartValue,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf("sendStartTransaction: %v", err)
	}

	respondFn := resolveFunc(t, patternCSMSRespondsStartTx)
	respondArgs := api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	})

	if err := respondFn(context.Background(), state, respondArgs); err != nil {
		t.Fatalf("csmsRespondsToStartTransaction: %v", err)
	}

	// transactionIDKey = "ocpp16:transaction_id"
	val, ok := state.Pop("ocpp16:transaction_id")
	if !ok {
		t.Fatal("transactionId: want stashed value, got nothing")
	}

	txID, ok := val.(int)
	if !ok {
		t.Fatalf("transactionId stash: want int, got %T", val)
	}

	if txID != transactionIDPositive {
		t.Errorf(
			"transactionId stash: want %d, got %d",
			transactionIDPositive,
			txID,
		)
	}
}

// ── startTransactionAssignsPositiveTransactionID tests ───────────────────────

// startConf runs the StartTransaction send keyword and the CSMS response
// keyword against a queued StartTransaction.conf with the given
// transactionId, and returns the error of the response keyword.
func startConf(t *testing.T, state *mock.State, station *mock.Station, transactionID any) error {
	t.Helper()

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-starttransaction-1",
		map[string]any{
			"transactionId": transactionID,
			"idTagInfo":     map[string]any{"status": statusAccepted},
		},
	})

	sendFn := resolveFunc(t, patternSendStartTx)
	sendArgs := api.NewArgs(map[string]any{
		"station":     stationHandle,
		"connectorId": connectorIDOne,
		"idTag":       idTagValue,
		"meterStart":  meterStartValue,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf("sendStartTransaction: %v", err)
	}

	respondFn := resolveFunc(t, patternCSMSRespondsStartTx)

	return respondFn(context.Background(), state, api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	}))
}

// Test_startTransactionAssignsPositiveTransactionID_passesPositive verifies
// that the keyword passes when StartTransaction.conf has a positive
// transactionId.
func Test_startTransactionAssignsPositiveTransactionID_passesPositive(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := startConf(t, state, station, float64(transactionIDPositive)); err != nil {
		t.Fatalf("csmsRespondsToStartTransaction: %v", err)
	}

	fn := resolveFunc(t, patternPositiveTxID)

	if err := fn(context.Background(), state, api.NewArgs(map[string]any{})); err != nil {
		t.Errorf("startTransactionAssignsPositiveTransactionID: want nil, got %v", err)
	}
}

// Test_startTransactionAssignsPositiveTransactionID_failsZero verifies that
// the keyword returns an error when the transactionId is zero.
func Test_startTransactionAssignsPositiveTransactionID_failsZero(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := startConf(t, state, station, float64(transactionIDZero)); err != nil {
		t.Fatalf("csmsRespondsToStartTransaction: %v", err)
	}

	fn := resolveFunc(t, patternPositiveTxID)

	if err := fn(context.Background(), state, api.NewArgs(map[string]any{})); err == nil {
		t.Error("startTransactionAssignsPositiveTransactionID: want error for zero id, got nil")
	}
}

// Test_startTransactionAssignsPositiveTransactionID_failsWithoutConf
// verifies that the keyword returns an error when no StartTransaction.conf
// was received.
func Test_startTransactionAssignsPositiveTransactionID_failsWithoutConf(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternPositiveTxID)

	if err := fn(context.Background(), state, api.NewArgs(map[string]any{})); err == nil {
		t.Error("startTransactionAssignsPositiveTransactionID: want error without a StartTransaction.conf, got nil")
	}
}

// Test_csmsRespondsToStartTransaction_failsWithoutTransactionID verifies
// that a StartTransaction.conf without its required transactionId fails
// (OCPP 1.6 section 6.46).
func Test_csmsRespondsToStartTransaction_failsWithoutTransactionID(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-starttransaction-1",
		map[string]any{"idTagInfo": map[string]any{"status": statusAccepted}},
	})

	sendFn := resolveFunc(t, patternSendStartTx)
	sendArgs := api.NewArgs(map[string]any{
		"station":     stationHandle,
		"connectorId": connectorIDOne,
		"idTag":       idTagValue,
		"meterStart":  meterStartValue,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf("sendStartTransaction: %v", err)
	}

	respondFn := resolveFunc(t, patternCSMSRespondsStartTx)

	err := respondFn(context.Background(), state, api.NewArgs(map[string]any{
		"status":  statusAccepted,
		"timeout": defaultTimeout,
	}))
	if err == nil {
		t.Error("csmsRespondsToStartTransaction: want error without transactionId, got nil")
	}
}
