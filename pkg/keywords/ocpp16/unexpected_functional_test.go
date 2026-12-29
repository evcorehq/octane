// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	unexpectedHash = `{"hashAlgorithm":"SHA256","issuerNameHash":"aa","issuerKeyHash":"bb","serialNumber":"1"}`
	unexpectedLog  = `{"remoteLocation":"https://example.com"}`
	unexpectedFirm = `{"location":"https://example.com","retrieveDateTime":"2026-01-02T04:00:00Z",` +
		`"signingCertificate":"pem","signature":"c2ln"}`
	unexpectedProfile = `{"chargingProfileId":1,"stackLevel":0,"chargingProfilePurpose":"TxDefaultProfile",` +
		`"chargingProfileKind":"Relative","chargingSchedule":{"chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":[{"startPeriod":0,"limit":6}]}}`
	answerRejected = `{"status":"Rejected"}`
)

// queueCall queues a CSMS CALL with the message id csmsUniqueID.
func queueCall(t *testing.T, station *mock.Station, action, request string) {
	t.Helper()
	queueCallWithID(t, station, csmsUniqueID, action, request)
}

// queueNextCall is [queueCall] with a message id of its own.
func queueNextCall(t *testing.T, station *mock.Station, action, request string) {
	t.Helper()
	queueCallWithID(t, station, newCSMSID(), action, request)
}

func queueCallWithID(t *testing.T, station *mock.Station, id, action, request string) {
	t.Helper()

	var payload map[string]any
	if err := json.Unmarshal([]byte(request), &payload); err != nil {
		t.Fatalf("request %s: %v", request, err)
	}

	station.QueueFrame([]any{msgTypeCall, id, action, payload})
}

// Test_unexpectedCall_answered verifies that the station answers every CALL that
// a CSMS can send, and that the step still gets the one that it waits for.
func Test_unexpectedCall_answered(t *testing.T) {
	t.Parallel()

	for _, call := range []struct{ action, request, answer string }{
		{"CancelReservation", `{"reservationId":1}`, answerRejected},
		{"CertificateSigned", `{"certificateChain":"pem"}`, answerRejected},
		{"ChangeAvailability", `{"connectorId":0,"type":"Inoperative"}`, answerRejected},
		{"ChangeConfiguration", `{"key":"HeartbeatInterval","value":"60"}`, answerRejected},
		{"ClearCache", `{}`, answerRejected},
		{"ClearChargingProfile", `{}`, `{"status":"Unknown"}`},
		{"DataTransfer", `{"vendorId":"v"}`, `{"status":"UnknownVendorId"}`},
		{"DeleteCertificate", `{"certificateHashData":` + unexpectedHash + `}`, `{"status":"NotFound"}`},
		{"ExtendedTriggerMessage", `{"requestedMessage":"Heartbeat"}`, answerRejected},
		{"GetCompositeSchedule", `{"connectorId":1,"duration":60}`, answerRejected},
		{"GetConfiguration", `{}`, `{}`},
		{"GetConfiguration", `{"key":["HeartbeatInterval"]}`, `{"unknownKey":["HeartbeatInterval"]}`},
		{"GetDiagnostics", `{"location":"ftp://example.com"}`, `{}`},
		{"GetInstalledCertificateIds", `{"certificateType":"CentralSystemRootCertificate"}`, `{"status":"NotFound"}`},
		{"GetLocalListVersion", `{}`, `{"listVersion":0}`},
		{"GetLog", `{"logType":"SecurityLog","requestId":1,"log":` + unexpectedLog + `}`, answerRejected},
		{"InstallCertificate", `{"certificateType":"CentralSystemRootCertificate","certificate":"pem"}`, answerRejected},
		{"RemoteStartTransaction", `{"idTag":"A1"}`, answerRejected},
		{"RemoteStopTransaction", `{"transactionId":1}`, answerRejected},
		{
			"ReserveNow",
			`{"connectorId":1,"expiryDate":"2026-01-02T04:00:00Z","idTag":"A1","reservationId":1}`, answerRejected,
		},
		{"SendLocalList", `{"listVersion":1,"updateType":"Full"}`, `{"status":"Failed"}`},
		{"SetChargingProfile", `{"connectorId":1,"csChargingProfiles":` + unexpectedProfile + `}`, answerRejected},
		{"SignedUpdateFirmware", `{"requestId":1,"firmware":` + unexpectedFirm + `}`, answerRejected},
		{"TriggerMessage", `{"requestedMessage":"Heartbeat"}`, answerRejected},
		{"UnlockConnector", `{"connectorId":1}`, `{"status":"UnlockFailed"}`},
		{"UpdateFirmware", `{"location":"ftp://example.com","retrieveDate":"2026-01-02T04:00:00Z"}`, `{}`},
	} {
		t.Run(call.action, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			queueCall(t, station, call.action, call.request)
			queueNextCall(t, station, actionReset, `{"type":"Soft"}`)

			if err := expectSoftReset(t, station, defaultTimeout); err != nil {
				t.Fatal(err)
			}

			requireSent(t, station, call.answer)
		})
	}

	// Reset itself, while the step waits for another CALL.
	station := mock.NewMockStation()
	queueCall(t, station, actionReset, `{"type":"Hard"}`)
	queueNextCall(t, station, "ClearCache", `{}`)

	err := runKeyword(t, newState(t, station), patternCSMSSendClearCache, map[string]any{
		"station": stationHandle, "timeout": defaultTimeout,
	})
	if err != nil {
		t.Fatal(err)
	}

	requireSent(t, station, answerRejected)
}

// Test_unexpectedCall_namedInError verifies that a step whose CALL does not come
// names the ones that came.
func Test_unexpectedCall_namedInError(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	queueCall(t, station, "ClearCache", `{}`)
	queueNextCall(t, station, "GetConfiguration", `{}`)

	err := expectSoftReset(t, station, 10*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "the CSMS sent only: ClearCache, GetConfiguration") {
		t.Errorf("error = %v, want the CALLs that came", err)
	}
}

// Test_unexpectedCall_notAllowed verifies that the step fails on a CALL that
// breaks OCPP: one with a wrong payload, or one that only a station sends.
func Test_unexpectedCall_notAllowed(t *testing.T) {
	t.Parallel()

	for action, want := range map[string]string{
		"ChangeConfiguration": "the request is not valid",
		"Heartbeat":           `sent "Heartbeat", which a CSMS does not send`,
	} {
		station := mock.NewMockStation()
		queueCall(t, station, action, `{}`)

		err := expectSoftReset(t, station, defaultTimeout)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want it to contain %q", action, err, want)
		}

		if sent := station.SentFrames(); len(sent) != 0 {
			t.Errorf("%s: sent %v, want nothing", action, sent)
		}
	}
}

// Test_unexpectedCall_sendFails verifies that the step fails when the station
// cannot answer.
func Test_unexpectedCall_sendFails(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.SetSendError(errAdapterDown)
	queueCall(t, station, "ClearCache", `{}`)

	err := expectSoftReset(t, station, defaultTimeout)
	if err == nil || !strings.Contains(err.Error(), "answer to ClearCache, which no step expects") {
		t.Errorf("error = %v, want the answer that failed", err)
	}
}

func expectSoftReset(t *testing.T, station *mock.Station, timeout time.Duration) error {
	t.Helper()

	return runKeyword(t, newState(t, station), patternCSMSSendReset, map[string]any{
		"resetType": resetTypeSoft, "station": stationHandle, "timeout": timeout,
	})
}

// requireSent checks the only message of station: the CALLRESULT with payload.
func requireSent(t *testing.T, station *mock.Station, payload string) {
	t.Helper()

	sent, err := json.Marshal(station.SentFrames())
	if err != nil {
		t.Fatal(err)
	}

	var got, want any
	if err := json.Unmarshal(sent, &got); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal([]byte(`[[3,"`+csmsUniqueID+`",`+payload+`]]`), &want); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("sent %v, want %v", got, want)
	}
}

// Test_unexpectedCall_otherKeys verifies that a CSMS may set and read keys for
// its own needs while a step waits for the one of the operator.
func Test_unexpectedCall_otherKeys(t *testing.T) {
	t.Parallel()

	const change = `the CSMS sends ChangeConfiguration with key {key:string} and value {value:string} ` +
		`to station {station:string} within {timeout:duration}`

	for _, test := range []struct{ action, step, other, wanted string }{
		{
			"ChangeConfiguration", change,
			`{"key":"HeartbeatInterval","value":"60"}`, `{"key":"MeterValueSampleInterval","value":"30"}`,
		},
		{
			"ChangeConfiguration", change,
			`{"key":"MeterValueSampleInterval","value":"60"}`, `{"key":"MeterValueSampleInterval","value":"30"}`,
		},
		{
			"ChangeConfiguration", patternCSMSSendNewPassword,
			`{"key":"HeartbeatInterval","value":"60"}`, `{"key":"AuthorizationKey","value":"` + firstPassword + `"}`,
		},
		{
			"GetConfiguration",
			`the CSMS sends GetConfiguration with key {key:string} to station {station:string} within {timeout:duration}`,
			`{}`, `{"key":["MeterValueSampleInterval"]}`,
		},
	} {
		station := mock.NewMockStation()
		queueCall(t, station, test.action, test.other)
		queueNextCall(t, station, test.action, test.wanted)

		err := runKeyword(t, newState(t, station), test.step, map[string]any{
			"station": stationHandle, "timeout": defaultTimeout,
			"key": "MeterValueSampleInterval", "value": "30",
		})
		if err != nil {
			t.Errorf("%s: %v", test.action, err)
		}

		if sent := len(station.SentFrames()); sent != 1 {
			t.Errorf("%s: sent %d messages, want the answer to the first one", test.action, sent)
		}
	}
}

// Test_repeatedMessageID verifies that a CALL with the message id of an earlier
// one on the same connection fails the step (OCPP-J 1.6 section 4.1.4).
func Test_repeatedMessageID(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	queueCall(t, station, "ClearCache", `{}`)
	queueCall(t, station, actionReset, `{"type":"Soft"}`)

	var broken *api.RequirementError

	err := expectSoftReset(t, station, defaultTimeout)
	if !errors.As(err, &broken) || broken.Requirement != "OCPP-J 1.6 section 4.1.4" {
		t.Errorf("error = %v, want a breach of section 4.1.4", err)
	}
}

// Test_heldCall_notAllowed verifies that a CALL that breaks OCPP fails the step
// that waits for an answer: perhaps no later step reads the CALL.
func Test_heldCall_notAllowed(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ action, request, want string }{
		{"GetConfiguration", `{"keys":1}`, "OCPP 1.6 section 6.23"},
		{"Heartbeat", `{}`, "OCPP-J 1.6 section 4.2"},
	} {
		station := mock.NewMockStation()
		state := newState(t, station)

		if err := runKeyword(t, state, patternSendHeartbeat, map[string]any{"station": stationHandle}); err != nil {
			t.Fatal(err)
		}

		queueCall(t, station, test.action, test.request)

		var broken *api.RequirementError

		err := runKeyword(t, state, patternCSMSRespondsHB, map[string]any{"timeout": defaultTimeout})
		if !errors.As(err, &broken) || broken.Requirement != test.want {
			t.Errorf("%s: error = %v, want a breach of %s", test.action, err, test.want)
		}
	}
}
