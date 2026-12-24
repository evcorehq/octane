// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Patterns and values of the diagnostics, firmware status and trigger
// keywords tested in this file.
const (
	patternCSMSSendGetDiagnostics = "the CSMS sends GetDiagnostics with location" +
		" {location:string} to station {station:string} within {timeout:duration}"
	patternStationRespondsGetDiagnostics = "station {station:string} responds to GetDiagnostics" +
		" with fileName {fileName:string}"
	patternSendDiagnosticsStatus = "station {station:string} sends DiagnosticsStatusNotification" +
		" with status {status:string}"
	patternCSMSAcksDiagnosticsStatus = "the CSMS acknowledges DiagnosticsStatusNotification" +
		" within {timeout:duration}"
	patternSendFirmwareStatus = "station {station:string} sends FirmwareStatusNotification" +
		" with status {status:string}"
	patternCSMSAcksFirmwareStatus = "the CSMS acknowledges FirmwareStatusNotification" +
		" within {timeout:duration}"
	patternCSMSSendTrigger = "the CSMS sends TriggerMessage with requestedMessage" +
		" {requestedMessage:string} to station {station:string} within {timeout:duration}"
	patternCSMSSendTriggerConnector = "the CSMS sends TriggerMessage with requestedMessage" +
		" {requestedMessage:string} and connectorId {connectorId:int}" +
		" to station {station:string} within {timeout:duration}"
	patternStationRespondsTrigger = "station {station:string} responds to TriggerMessage" +
		" with status {status:string}"

	actionDiagnosticsStatus = "DiagnosticsStatusNotification"
	actionFirmwareStatus    = "FirmwareStatusNotification"
	diagnosticsLocation     = "ftp://files.example.com/diagnostics/"
	diagnosticsFile         = "CP01.log"
	statusIdle              = "Idle"
)

func Test_getDiagnostics_roundTrip(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		location string
		wantErr  bool
	}{
		{name: "same location", location: diagnosticsLocation, wantErr: false},
		{name: "other location", location: "ftp://other.example.com/", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, "GetDiagnostics", map[string]any{"location": tc.location},
			})
			state := newState(t, station)

			err := runKeyword(t, state, patternCSMSSendGetDiagnostics, map[string]any{
				"location": diagnosticsLocation,
				"station":  stationHandle,
				"timeout":  defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsGetDiagnostics: err = %v, wantErr %v", err, tc.wantErr)
			}

			if tc.wantErr {
				return
			}

			err = runKeyword(t, state, patternStationRespondsGetDiagnostics, map[string]any{
				"station": stationHandle, "fileName": diagnosticsFile,
			})
			if err != nil {
				t.Fatalf("stationRespondsToGetDiagnostics: %v", err)
			}

			payload := requireSentCallResultPayload(t, station, "stationRespondsToGetDiagnostics")
			if payload["fileName"] != diagnosticsFile {
				t.Errorf("payload.fileName: want %q, got %v", diagnosticsFile, payload["fileName"])
			}
		})
	}
}

// Test_uploadStatusNotifications verifies both upload status notifications:
// the request on the wire, the empty confirmation of the CSMS, and a status
// outside the enumeration, which is not sent.
func Test_uploadStatusNotifications(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		action string
		send   string
		acks   string
	}{
		{action: actionDiagnosticsStatus, send: patternSendDiagnosticsStatus, acks: patternCSMSAcksDiagnosticsStatus},
		{action: actionFirmwareStatus, send: patternSendFirmwareStatus, acks: patternCSMSAcksFirmwareStatus},
	} {
		t.Run(tc.action, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)
			timeout := map[string]any{"timeout": defaultTimeout}

			if err := runKeyword(t, state, tc.acks, timeout); err == nil {
				t.Error("acknowledge keyword: want error without a pending CALL, got nil")
			}

			err := runKeyword(t, state, tc.send, map[string]any{"station": stationHandle, "status": statusAccepted})
			if err == nil {
				t.Error("send keyword: want error for status Accepted, got nil")
			}

			err = runKeyword(t, state, tc.send, map[string]any{"station": stationHandle, "status": statusIdle})
			if err != nil {
				t.Fatalf("send keyword: %v", err)
			}

			payload := requireSentCallPayload(t, station, "send keyword", tc.action)
			if payload["status"] != statusIdle {
				t.Errorf("payload.status: want %q, got %v", statusIdle, payload["status"])
			}

			station.QueueFrame([]any{
				msgTypeCallResult, station.SentFrames()[firstFrameIndex][uniqueIDIndex], map[string]any{},
			})

			if err := runKeyword(t, state, tc.acks, timeout); err != nil {
				t.Errorf("acknowledge keyword: %v", err)
			}
		})
	}
}

// Test_csmsSendsTriggerMessage verifies the requestedMessage and connectorId
// checks. A step that names no connector accepts any (OCPP 1.6 section
// 5.17: a connectorId that does not matter to the message is ignored).
func Test_csmsSendsTriggerMessage(t *testing.T) {
	t.Parallel()

	withConnector := map[string]any{"requestedMessage": actionMeterValues, "connectorId": float64(connectorIDOne)}

	for _, tc := range []struct {
		name    string
		pattern string
		payload map[string]any
		wantErr bool
	}{
		{name: "message", pattern: patternCSMSSendTrigger, payload: withConnector, wantErr: false},
		{
			name: "other message", pattern: patternCSMSSendTrigger,
			payload: map[string]any{"requestedMessage": actionHeartbeat}, wantErr: true,
		},
		{name: "connector", pattern: patternCSMSSendTriggerConnector, payload: withConnector, wantErr: false},
		{
			name: "other connector", pattern: patternCSMSSendTriggerConnector,
			payload: map[string]any{"requestedMessage": actionMeterValues, "connectorId": float64(connectorIDTwo)},
			wantErr: true,
		},
		{
			name: "no connector", pattern: patternCSMSSendTriggerConnector,
			payload: map[string]any{"requestedMessage": actionMeterValues}, wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			station.QueueFrame([]any{msgTypeCall, csmsUniqueID, "TriggerMessage", tc.payload})

			args := map[string]any{
				"requestedMessage": actionMeterValues,
				"station":          stationHandle,
				"timeout":          defaultTimeout,
			}
			if tc.pattern == patternCSMSSendTriggerConnector {
				args["connectorId"] = connectorIDOne
			}

			err := runKeyword(t, newState(t, station), tc.pattern, args)
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsTriggerMessage: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func Test_stationRespondsToTriggerMessage(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	state.Stash("ocpp16:csms_call:"+stationHandle+":TriggerMessage", csmsUniqueID)

	err := runKeyword(t, state, patternStationRespondsTrigger, map[string]any{
		"station": stationHandle, "status": "NotSupported",
	})
	if err == nil {
		t.Error("stationRespondsToTriggerMessage: want error, NotSupported is no TriggerMessageStatus, got nil")
	}

	err = runKeyword(t, state, patternStationRespondsTrigger, map[string]any{
		"station": stationHandle, "status": "NotImplemented",
	})
	if err != nil {
		t.Fatalf("stationRespondsToTriggerMessage: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsToTriggerMessage")
	if payload["status"] != "NotImplemented" {
		t.Errorf("payload.status: want NotImplemented, got %v", payload["status"])
	}
}
