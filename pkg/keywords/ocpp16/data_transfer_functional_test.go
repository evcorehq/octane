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
	patternSendDataTransfer      = "station {station:string} sends DataTransfer with vendorId {vendorId:string}"
	patternCSMSRespondsToDataXfr = "the CSMS responds to DataTransfer with status {status:string} within {timeout:duration}"
	actionDataTransfer           = "DataTransfer"
	dataTransferMsgID            = "octane-datatransfer-1"
	vendorIDValue                = "org.example.unknown"
	statusUnknownVendorID        = "UnknownVendorId"
)

// runDataTransfer sends a DataTransfer.req, answers it with conf and runs
// the response check for wantStatus.
func runDataTransfer(t *testing.T, conf []any, wantStatus string) (*mock.Station, error) {
	t.Helper()

	station := mock.NewMockStation()
	station.QueueFrame(conf)
	state := newState(t, station)

	err := resolveFunc(t, patternSendDataTransfer)(context.Background(), state, api.NewArgs(map[string]any{
		"station":  stationHandle,
		"vendorId": vendorIDValue,
	}))
	if err != nil {
		t.Fatalf("send: unexpected error: %v", err)
	}

	return station, resolveFunc(
		t,
		patternCSMSRespondsToDataXfr,
	)(
		context.Background(),
		state,
		api.NewArgs(map[string]any{
			"status":  wantStatus,
			"timeout": defaultTimeout,
		}),
	)
}

// OCPP 1.6 sections 4.3 and 6.15: the request carries the vendorId; an
// unknown vendor gets status UnknownVendorId.
func Test_dataTransfer_unknownVendor(t *testing.T) {
	t.Parallel()

	station, err := runDataTransfer(t, []any{
		msgTypeCallResult, dataTransferMsgID, map[string]any{"status": statusUnknownVendorID},
	}, statusUnknownVendorID)
	if err != nil {
		t.Fatalf("respond: want nil, got %v", err)
	}

	payload := requireSentCallPayload(t, station, "send", actionDataTransfer)
	if payload["vendorId"] != vendorIDValue {
		t.Errorf("payload.vendorId: want %q, got %v", vendorIDValue, payload["vendorId"])
	}

	if _, ok := payload["messageId"]; ok {
		t.Error("payload.messageId: want absent")
	}
}

func Test_dataTransfer_otherStatusFails(t *testing.T) {
	t.Parallel()

	_, err := runDataTransfer(t, []any{
		msgTypeCallResult, dataTransferMsgID, map[string]any{"status": statusAccepted},
	}, statusUnknownVendorID)
	if err == nil {
		t.Fatal("respond: want error for status Accepted, got nil")
	}
}

// Section 7.23 lists the DataTransferStatus values.
func Test_dataTransfer_invalidConfFails(t *testing.T) {
	t.Parallel()

	_, err := runDataTransfer(t, []any{
		msgTypeCallResult, dataTransferMsgID, map[string]any{"status": "Unknown"},
	}, statusUnknownVendorID)
	if err == nil {
		t.Fatal("respond: want error for a status outside section 7.23, got nil")
	}
}

func Test_dataTransfer_errors(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())

	err := resolveFunc(t, patternCSMSRespondsToDataXfr)(context.Background(), state, api.NewArgs(map[string]any{
		"status":  statusUnknownVendorID,
		"timeout": defaultTimeout,
	}))
	if err == nil {
		t.Error("respond without a request: want error, got nil")
	}

	tooLong := string(make([]byte, 256))

	err = resolveFunc(t, patternSendDataTransfer)(context.Background(), state, api.NewArgs(map[string]any{
		"station":  stationHandle,
		"vendorId": tooLong,
	}))
	if err == nil {
		t.Error("send with a vendorId over 255 characters: want error, got nil")
	}
}
