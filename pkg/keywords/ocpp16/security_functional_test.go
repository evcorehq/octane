// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// Patterns and values of the security log, signed firmware, security event
// and password keywords tested in this file.
const (
	patternOperatorAsksLog = "the operator asks the CSMS to send GetLog to station {station:string}" +
		" with logType {logType:string} and location {location:string}"
	patternCSMSSendGetLog = "the CSMS sends GetLog with logType {logType:string} and location {location:string}" +
		" to station {station:string} within {timeout:duration}"
	patternStationRespondsGetLog = "station {station:string} responds to GetLog with status {status:string}" +
		" and filename {filename:string}"
	patternSendLogStatus = "station {station:string} sends LogStatusNotification with status {status:string}"
	patternCSMSAcksLog   = "the CSMS acknowledges LogStatusNotification within {timeout:duration}"

	patternOperatorAsksFirmware = "the operator asks the CSMS to send SignedUpdateFirmware" +
		" to station {station:string} with location {location:string} and signature {signature:string}"
	patternCSMSSendFirmware = "the CSMS sends SignedUpdateFirmware with location {location:string}" +
		" and signature {signature:string} to station {station:string} within {timeout:duration}"
	patternStationRespondsFirmware = "station {station:string} responds to SignedUpdateFirmware" +
		" with status {status:string}"
	patternSendSignedStatus = "station {station:string} sends SignedFirmwareStatusNotification" +
		" with status {status:string}"
	patternCSMSAcksSignedStatus = "the CSMS acknowledges SignedFirmwareStatusNotification" +
		" within {timeout:duration}"

	patternSendSecurityEvent = "station {station:string} sends SecurityEventNotification with type {type:string}"
	patternCSMSAcksEvent     = "the CSMS acknowledges SecurityEventNotification within {timeout:duration}"

	patternOperatorNewPassword = "the operator asks the CSMS to give station {station:string} a new password"
	patternCSMSSendNewPassword = "the CSMS sends ChangeConfiguration with a new password" +
		" to station {station:string} within {timeout:duration}"
	patternStationStoresPassword = "station {station:string} stores the new password"

	logLocation       = "ftp://files.example.com/logs/"
	firmwareLocation  = "https://files.example.com/firmware.bin"
	firmwareSignature = "c2lnbmF0dXJl"
	logTypeSecurity   = "SecurityLog"
	requestID         = 7
	firstPassword     = "00112233445566778899aabbccddeeff"
)

func Test_operatorAsksLog(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())
	control := &mock.Controller{}
	state.SetControl(control)

	args := map[string]any{"station": stationHandle, "logType": "OtherLog", "location": logLocation}
	if err := runKeyword(t, state, patternOperatorAsksLog, args); err == nil {
		t.Error("want error for a logType outside the enumeration, got nil")
	}

	args["logType"] = logTypeSecurity

	if err := runKeyword(t, state, patternOperatorAsksLog, args); err != nil {
		t.Fatalf("operatorAsksLog: %v", err)
	}

	requireOneCommand(t, control, stationHandle, "GetLog",
		`{"logType":"SecurityLog","requestId":1,"log":{"remoteLocation":"ftp://files.example.com/logs/"}}`)
}

func Test_operatorAsksSignedFirmware(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())
	control := &mock.Controller{}
	state.SetControl(control)

	err := runKeyword(t, state, patternOperatorAsksFirmware, map[string]any{
		"station": stationHandle, "location": firmwareLocation, "signature": firmwareSignature,
	})
	if err != nil {
		t.Fatalf("operatorAsksSignedFirmware: %v", err)
	}

	firmware := valueAs[map[string]any](t, commandPayload(t, control, "SignedUpdateFirmware")["firmware"])

	for name, want := range map[string]string{
		"location":           firmwareLocation,
		"signature":          firmwareSignature,
		"signingCertificate": lifecycle.TestCertificate(),
		"retrieveDateTime":   currentTimeValid,
	} {
		if firmware[name] != want {
			t.Errorf("firmware.%s: want %q, got %v", name, want, firmware[name])
		}
	}
}

// uploadCase is a CSMS request whose requestId a later status notification
// of the station repeats.
type uploadCase struct {
	action     string
	payload    map[string]any
	receive    string
	want       map[string]any
	respond    string
	answer     map[string]any
	notify     string
	notifyCall string
	status     string
}

func uploadCases(t *testing.T) map[string]uploadCase {
	t.Helper()

	return map[string]uploadCase{
		"log": {
			action: "GetLog",
			payload: map[string]any{
				"logType": logTypeSecurity, "requestId": requestID,
				"log": map[string]any{"remoteLocation": logLocation},
			},
			receive:    patternCSMSSendGetLog,
			want:       map[string]any{"logType": logTypeSecurity, "location": logLocation},
			respond:    patternStationRespondsGetLog,
			answer:     map[string]any{"status": statusAccepted, "filename": "CP01-security.log"},
			notify:     patternSendLogStatus,
			notifyCall: "LogStatusNotification",
			status:     "Uploading",
		},
		"firmware": {
			action: "SignedUpdateFirmware",
			payload: map[string]any{"requestId": requestID, "firmware": map[string]any{
				"location": firmwareLocation, "retrieveDateTime": currentTimeValid,
				"signingCertificate": lifecycle.TestCertificate(), "signature": firmwareSignature,
			}},
			receive:    patternCSMSSendFirmware,
			want:       map[string]any{"location": firmwareLocation, "signature": firmwareSignature},
			respond:    patternStationRespondsFirmware,
			answer:     map[string]any{"status": statusAccepted},
			notify:     patternSendSignedStatus,
			notifyCall: "SignedFirmwareStatusNotification",
			status:     "SignatureVerified",
		},
	}
}

// receiveUpload queues the CSMS request and runs the keyword that waits for
// it.
func receiveUpload(t *testing.T, state *mock.State, station *mock.Station, tc uploadCase) error {
	t.Helper()

	station.QueueFrame([]any{msgTypeCall, csmsUniqueID, tc.action, tc.payload})

	tc.want["station"] = stationHandle
	tc.want["timeout"] = defaultTimeout

	return runKeyword(t, state, tc.receive, tc.want)
}

func Test_uploadRequest_roundTrip(t *testing.T) {
	t.Parallel()

	for name, tc := range uploadCases(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)

			if err := receiveUpload(t, state, station, tc); err != nil {
				t.Fatalf("receive keyword: %v", err)
			}

			tc.answer["station"] = stationHandle
			if err := runKeyword(t, state, tc.respond, tc.answer); err != nil {
				t.Fatalf("respond keyword: %v", err)
			}

			payload := requireSentCallResultPayload(t, station, "respond keyword")
			if payload["status"] != statusAccepted || payload["filename"] != tc.answer["filename"] {
				t.Errorf("payload: want %v, got %v", tc.answer, payload)
			}
		})
	}
}

// Test_uploadStatus_repeatsRequestID verifies that the status notification
// has the requestId of the request that started the work (Security
// Whitepaper sections 5.13 and 5.19), and that the station cannot send one
// before such a request.
func Test_uploadStatus_repeatsRequestID(t *testing.T) {
	t.Parallel()

	for name, tc := range uploadCases(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)
			args := map[string]any{"station": stationHandle, "status": tc.status}

			if err := runKeyword(t, state, tc.notify, args); err == nil {
				t.Error("notify keyword: want error before the CSMS asked, got nil")
			}

			if err := receiveUpload(t, state, station, tc); err != nil {
				t.Fatalf("receive keyword: %v", err)
			}

			if err := runKeyword(t, state, tc.notify, args); err != nil {
				t.Fatalf("notify keyword: %v", err)
			}

			payload := requireSentCallPayload(t, station, "notify keyword", tc.notifyCall)
			if payload["status"] != tc.status || payload["requestId"] != float64(requestID) {
				t.Errorf("payload: want status %q and requestId %d, got %v", tc.status, requestID, payload)
			}
		})
	}
}

func Test_uploadRequest_otherValues(t *testing.T) {
	t.Parallel()

	const other = "other"

	for _, tc := range []struct{ request, field string }{
		{request: "log", field: "logType"},
		{request: "log", field: "location"},
		{request: "firmware", field: "location"},
		{request: "firmware", field: "signature"},
	} {
		t.Run(tc.request+" "+tc.field, func(t *testing.T) {
			t.Parallel()

			upload := uploadCases(t)[tc.request]
			upload.want[tc.field] = other
			station := mock.NewMockStation()

			if err := receiveUpload(t, newState(t, station), station, upload); err == nil {
				t.Errorf("want error for another %s, got nil", tc.field)
			}
		})
	}
}

func Test_signedFirmware_withoutCertificate(t *testing.T) {
	t.Parallel()

	upload := uploadCases(t)["firmware"]
	firmware := valueAs[map[string]any](t, upload.payload["firmware"])
	firmware["signingCertificate"] = "certificate"
	station := mock.NewMockStation()

	if err := receiveUpload(t, newState(t, station), station, upload); err == nil {
		t.Error("want error for a signingCertificate that is no PEM certificate, got nil")
	}
}

func Test_securityNotifications_acknowledged(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ request, send, field, value, acks string }{
		{request: "log", send: patternSendLogStatus, field: "status", value: "Uploaded", acks: patternCSMSAcksLog},
		{
			request: "firmware", send: patternSendSignedStatus, field: "status", value: "Installed",
			acks: patternCSMSAcksSignedStatus,
		},
		{
			request: "log", send: patternSendSecurityEvent, field: "type", value: "FirmwareUpdated",
			acks: patternCSMSAcksEvent,
		},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)

			if err := receiveUpload(t, state, station, uploadCases(t)[tc.request]); err != nil {
				t.Fatalf("receive keyword: %v", err)
			}

			err := runKeyword(t, state, tc.send, map[string]any{"station": stationHandle, tc.field: tc.value})
			if err != nil {
				t.Fatalf("send keyword: %v", err)
			}

			station.QueueFrame([]any{
				msgTypeCallResult, station.SentFrames()[firstFrameIndex][uniqueIDIndex], map[string]any{},
			})

			if err := runKeyword(t, state, tc.acks, map[string]any{"timeout": defaultTimeout}); err != nil {
				t.Errorf("acknowledge keyword: %v", err)
			}
		})
	}
}

func Test_securityEvent_request(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()

	err := runKeyword(t, newState(t, station), patternSendSecurityEvent, map[string]any{
		"station": stationHandle, "type": "InvalidCentralSystemCertificate",
	})
	if err != nil {
		t.Fatalf("sendSecurityEvent: %v", err)
	}

	payload := requireSentCallPayload(t, station, "sendSecurityEvent", "SecurityEventNotification")
	if payload["type"] != "InvalidCentralSystemCertificate" || payload["timestamp"] != currentTimeValid {
		t.Errorf("payload: want the type and time of the step, got %v", payload)
	}
}

func Test_operatorGivesNewPassword(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())
	control := &mock.Controller{}
	state.SetControl(control)

	args := map[string]any{"station": stationHandle}
	if err := runKeyword(t, state, patternOperatorNewPassword, args); err == nil {
		t.Error("want error without a station password, got nil")
	}

	security := api.Security{StationPassword: firstPassword}
	state.SetSecurity(security)

	if err := runKeyword(t, state, patternOperatorNewPassword, args); err != nil {
		t.Fatalf("operatorGivesNewPassword: %v", err)
	}

	requireOneCommand(t, control, stationHandle, "ChangeConfiguration",
		`{"key":"AuthorizationKey","value":"`+security.NextPassword()+`"}`)
}

// Test_csmsSendsNewPassword verifies the check on the length and the form of
// AuthorizationKey (requirement A00.FR.205), and that no error shows the
// password.
func Test_csmsSendsNewPassword(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, key, value string
		wantErr          bool
	}{
		{name: "16 bytes", key: "AuthorizationKey", value: strings.Repeat("0F", 16), wantErr: false},
		{name: "20 bytes", key: "authorizationkey", value: strings.Repeat("0f", 20), wantErr: false},
		{name: "15 bytes", key: "AuthorizationKey", value: strings.Repeat("0F", 15), wantErr: true},
		{name: "21 bytes", key: "AuthorizationKey", value: strings.Repeat("0F", 21), wantErr: true},
		{name: "no hexadecimal form", key: "AuthorizationKey", value: strings.Repeat("xy", 16), wantErr: true},
		{name: "other key", key: "HeartbeatInterval", value: strings.Repeat("0F", 16), wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)
			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, "ChangeConfiguration", map[string]any{"key": tc.key, "value": tc.value},
			})

			err := runKeyword(t, state, patternCSMSSendNewPassword, map[string]any{
				"station": stationHandle, "timeout": defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsNewPassword: err = %v, wantErr %v", err, tc.wantErr)
			}

			if err != nil && strings.Contains(err.Error(), tc.value) {
				t.Errorf("the error shows the password: %v", err)
			}

			err = runKeyword(t, state, patternStationStoresPassword, map[string]any{"station": stationHandle})
			if (err != nil) != tc.wantErr {
				t.Errorf("stationStoresNewPassword: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
