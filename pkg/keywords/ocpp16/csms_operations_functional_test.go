// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/ocpp16"
)

// Patterns and values of the CSMS-initiated keywords tested in this file.
const (
	patternCSMSSendCancelReservation = "the CSMS sends CancelReservation with reservationId" +
		" {reservationId:int} to station {station:string} within {timeout:duration}"
	patternStationRespondsCancelReservation = "station {station:string} responds to" +
		" CancelReservation with status {status:string}"
	patternCSMSSendChangeConfiguration = "the CSMS sends ChangeConfiguration with key" +
		" {key:string} and value {value:string} to station {station:string} within {timeout:duration}"
	patternStationRespondsChangeConfiguration = "station {station:string} responds to" +
		" ChangeConfiguration with status {status:string}"
	patternCSMSSendGetConfiguration = "the CSMS sends GetConfiguration to station" +
		" {station:string} within {timeout:duration}"
	patternStationRespondsGetConfiguration = "station {station:string} responds to" +
		" GetConfiguration with {count:int} configuration keys"
	patternCSMSSendReserveNow = "the CSMS sends ReserveNow with connectorId {connectorId:int}" +
		" and idTag {idTag:string} to station {station:string} within {timeout:duration}"
	patternStationRespondsReserveNow = "station {station:string} responds with ReserveNow.conf" +
		" status {status:string}"
	patternCSMSAcceptsReserveNow = "the CSMS accepts the response without error within" +
		" {timeout:duration}"
	patternDisconnect = "Disconnect station {station:string}"

	actionCancelReservationTest   = "CancelReservation"
	actionChangeConfigurationTest = "ChangeConfiguration"
	actionGetConfigurationTest    = "GetConfiguration"
	actionReserveNowTest          = "ReserveNow"

	reservationIDOne      = 7
	reservationIDOther    = 8
	configKeyHeartbeat    = "HeartbeatInterval"
	configKeyOther        = "MeterValueSampleInterval"
	configValue300        = "300"
	configValueOther      = "60"
	configurationKeyCount = 2
	msgTypeCallErrorTest  = float64(4)
	callErrorCodeTest     = "GenericError"
	callErrorDescription  = "rejected"
	reserveAcceptTimeout  = 50 * time.Millisecond
)

// runKeyword resolves pattern and runs it with values on state.
func runKeyword(t *testing.T, state api.State, pattern string, values map[string]any) error {
	t.Helper()

	return resolveFunc(t, pattern)(context.Background(), state, api.NewArgs(values))
}

// requireStashedCall checks that the keyword stashed csmsUniqueID for action.
func requireStashedCall(t *testing.T, state *mock.State, key string) {
	t.Helper()

	val, ok := state.Pop(key)
	if !ok {
		t.Fatalf("want a stashed uniqueID under %q, got nothing", key)
	}

	if val != csmsUniqueID {
		t.Errorf("stashed uniqueID: want %q, got %v", csmsUniqueID, val)
	}
}

func Test_csmsSendsCancelReservation(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		got     int
		wantErr bool
	}{
		{name: "matching reservationId", got: reservationIDOne, wantErr: false},
		{name: "other reservationId", got: reservationIDOther, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, actionCancelReservationTest,
				map[string]any{"reservationId": float64(tc.got)},
			})
			state := newState(t, station)

			err := runKeyword(t, state, patternCSMSSendCancelReservation, map[string]any{
				"reservationId": reservationIDOne,
				"station":       stationHandle,
				"timeout":       defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsCancelReservation: err = %v, wantErr %v", err, tc.wantErr)
			}

			if !tc.wantErr {
				requireStashedCall(t, state, "ocpp16:csms_call:"+stationHandle+":"+actionCancelReservationTest)
			}
		})
	}
}

func Test_stationRespondsToCancelReservation(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	respond := map[string]any{"station": stationHandle, "status": statusAccepted}

	if err := runKeyword(t, state, patternStationRespondsCancelReservation, respond); err == nil {
		t.Error("stationRespondsToCancelReservation: want error without a pending CALL, got nil")
	}

	state.Stash("ocpp16:csms_call:"+stationHandle+":"+actionCancelReservationTest, csmsUniqueID)

	if err := runKeyword(t, state, patternStationRespondsCancelReservation, respond); err != nil {
		t.Fatalf("stationRespondsToCancelReservation: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsToCancelReservation")
	if payload["status"] != statusAccepted {
		t.Errorf("payload.status: want %q, got %v", statusAccepted, payload["status"])
	}
}

func Test_csmsSendsChangeConfiguration(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		key     string
		value   string
		wantErr bool
	}{
		{name: "matching key and value", key: configKeyHeartbeat, value: configValue300, wantErr: false},
		{name: "other key", key: configKeyOther, value: configValue300, wantErr: true},
		{name: "other value", key: configKeyHeartbeat, value: configValueOther, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, actionChangeConfigurationTest,
				map[string]any{"key": tc.key, "value": tc.value},
			})
			state := newState(t, station)

			err := runKeyword(t, state, patternCSMSSendChangeConfiguration, map[string]any{
				"key":     configKeyHeartbeat,
				"value":   configValue300,
				"station": stationHandle,
				"timeout": defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsChangeConfiguration: err = %v, wantErr %v", err, tc.wantErr)
			}

			other, _ := errors.AsType[ocpp16.OtherValueError](err)
			if tc.value == configValueOther && other.Value != configValueOther {
				t.Errorf("the error does not hold the other value: %v", err)
			}

			if !tc.wantErr {
				requireStashedCall(t, state, "ocpp16:csms_call:"+stationHandle+":"+actionChangeConfigurationTest)
			}
		})
	}
}

func Test_csmsSendsChangeConfiguration_errorWithoutValue(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{
		msgTypeCall, csmsUniqueID, actionChangeConfigurationTest,
		map[string]any{"key": configKeyHeartbeat},
	})
	state := newState(t, station)

	err := runKeyword(t, state, patternCSMSSendChangeConfiguration, map[string]any{
		"key":     configKeyHeartbeat,
		"value":   configValue300,
		"station": stationHandle,
		"timeout": defaultTimeout,
	})
	if err == nil {
		t.Error("csmsSendsChangeConfiguration: want error for a missing value, got nil")
	}
}

func Test_stationRespondsToChangeConfiguration(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	respond := map[string]any{"station": stationHandle, "status": statusRejected}

	if err := runKeyword(t, state, patternStationRespondsChangeConfiguration, respond); err == nil {
		t.Error("stationRespondsToChangeConfiguration: want error without a pending CALL, got nil")
	}

	state.Stash("ocpp16:csms_call:"+stationHandle+":"+actionChangeConfigurationTest, csmsUniqueID)

	if err := runKeyword(t, state, patternStationRespondsChangeConfiguration, respond); err != nil {
		t.Fatalf("stationRespondsToChangeConfiguration: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsToChangeConfiguration")
	if payload["status"] != statusRejected {
		t.Errorf("payload.status: want %q, got %v", statusRejected, payload["status"])
	}
}

func Test_getConfiguration_roundTrip(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{
		msgTypeCall, csmsUniqueID, actionGetConfigurationTest, map[string]any{},
	})
	state := newState(t, station)

	err := runKeyword(t, state, patternCSMSSendGetConfiguration, map[string]any{
		"station": stationHandle,
		"timeout": defaultTimeout,
	})
	if err != nil {
		t.Fatalf("csmsSendsGetConfiguration: %v", err)
	}

	err = runKeyword(t, state, patternStationRespondsGetConfiguration, map[string]any{
		"station": stationHandle,
		"count":   configurationKeyCount,
	})
	if err != nil {
		t.Fatalf("stationRespondsWithGetConfiguration: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsWithGetConfiguration")

	keys, ok := payload["configurationKey"].([]any)
	if !ok || len(keys) != configurationKeyCount {
		t.Fatalf("configurationKey: want %d entries, got %v", configurationKeyCount, payload["configurationKey"])
	}

	first, ok := keys[0].(map[string]any)
	if !ok || first["key"] != "ConfigKey1" {
		t.Errorf("configurationKey[0]: want key ConfigKey1, got %v", keys[0])
	}
}

func Test_stationRespondsWithGetConfiguration_errorWithNoStash(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())

	err := runKeyword(t, state, patternStationRespondsGetConfiguration, map[string]any{
		"station": stationHandle,
		"count":   configurationKeyCount,
	})
	if err == nil {
		t.Error("stationRespondsWithGetConfiguration: want error without a pending CALL, got nil")
	}
}

func Test_csmsSendsReserveNow(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		connector int
		idTag     string
		wantErr   bool
	}{
		{name: "matching fields", connector: connectorIDOne, idTag: idTagValue, wantErr: false},
		{name: "other connector", connector: connectorIDTwo, idTag: idTagValue, wantErr: true},
		{name: "other idTag", connector: connectorIDOne, idTag: idTagOther, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, actionReserveNowTest,
				reserveNowPayload(tc.connector, tc.idTag),
			})
			state := newState(t, station)

			err := runKeyword(t, state, patternCSMSSendReserveNow, map[string]any{
				"connectorId": connectorIDOne,
				"idTag":       idTagValue,
				"station":     stationHandle,
				"timeout":     defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsReserveNow: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// A reservation that ended before the station gets it reserves nothing (OCPP 1.6
// section 5.13).
func Test_csmsSendsReserveNow_expired(t *testing.T) {
	t.Parallel()

	payload := reserveNowPayload(connectorIDOne, idTagValue)
	payload["expiryDate"] = currentTimeValid

	station := mock.NewMockStation()
	station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionReserveNowTest, payload})

	err := runKeyword(t, newState(t, station), patternCSMSSendReserveNow, map[string]any{
		"connectorId": connectorIDOne, "idTag": idTagValue, "station": stationHandle, "timeout": defaultTimeout,
	})
	if err == nil || !strings.Contains(err.Error(), "expiryDate") {
		t.Errorf("error %v, want one about expiryDate", err)
	}
}

// reserveNowPayload returns a ReserveNow.req payload with every required
// field (OCPP 1.6 section 6.37).
func reserveNowPayload(connectorID int, idTag string) map[string]any {
	return map[string]any{
		"connectorId":   float64(connectorID),
		"expiryDate":    reservationEnd,
		"idTag":         idTag,
		"reservationId": float64(transactionIDPositive),
	}
}

// reserveNowResponded runs the ReserveNow CALL and the station's response on
// station, and returns the state, ready for the accept keyword.
func reserveNowResponded(t *testing.T, station *mock.Station) *mock.State {
	t.Helper()

	station.QueueFrame([]any{
		msgTypeCall, csmsUniqueID, actionReserveNowTest,
		reserveNowPayload(connectorIDOne, idTagValue),
	})
	state := newState(t, station)

	err := runKeyword(t, state, patternCSMSSendReserveNow, map[string]any{
		"connectorId": connectorIDOne,
		"idTag":       idTagValue,
		"station":     stationHandle,
		"timeout":     defaultTimeout,
	})
	if err != nil {
		t.Fatalf("csmsSendsReserveNow: %v", err)
	}

	err = runKeyword(t, state, patternStationRespondsReserveNow, map[string]any{
		"station": stationHandle,
		"status":  statusAccepted,
	})
	if err != nil {
		t.Fatalf("stationRespondsWithReserveNow: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsWithReserveNow")
	if payload["status"] != statusAccepted {
		t.Errorf("payload.status: want %q, got %v", statusAccepted, payload["status"])
	}

	return state
}

func Test_csmsAcceptsReserveResponse_noCallError(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := reserveNowResponded(t, station)

	// No frame follows the response: the timeout means the CSMS accepted it.
	err := runKeyword(t, state, patternCSMSAcceptsReserveNow, map[string]any{
		"timeout": reserveAcceptTimeout,
	})
	if err != nil {
		t.Errorf("csmsAcceptsReserveResponse: want nil, got %v", err)
	}
}

func Test_csmsAcceptsReserveResponse_callError(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := reserveNowResponded(t, station)

	station.QueueFrame([]any{
		msgTypeCallErrorTest, csmsUniqueID, callErrorCodeTest, callErrorDescription, map[string]any{},
	})

	err := runKeyword(t, state, patternCSMSAcceptsReserveNow, map[string]any{
		"timeout": defaultTimeout,
	})
	if err == nil {
		t.Error("csmsAcceptsReserveResponse: want error for a CALLERROR, got nil")
	}
}

// The CSMS may send a command before the CALLERROR.
func Test_csmsAcceptsReserveResponse_callErrorAfterACall(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := reserveNowResponded(t, station)

	station.QueueFrame([]any{msgTypeCall, "csms-002", actionClearCache, map[string]any{}})
	station.QueueFrame([]any{
		msgTypeCallErrorTest, csmsUniqueID, callErrorCodeTest, callErrorDescription, map[string]any{},
	})

	err := runKeyword(t, state, patternCSMSAcceptsReserveNow, map[string]any{"timeout": defaultTimeout})
	if err == nil {
		t.Error("csmsAcceptsReserveResponse: want error for a CALLERROR after a CALL, got nil")
	}

	err = runKeyword(t, state, patternCSMSSendClearCache, map[string]any{
		"station": stationHandle, "timeout": defaultTimeout,
	})
	if err != nil {
		t.Errorf("the CALL is lost for the next step: %v", err)
	}
}

// A run that stops proves nothing about the CSMS.
func Test_csmsAcceptsReserveResponse_stoppedRun(t *testing.T) {
	t.Parallel()

	state := reserveNowResponded(t, mock.NewMockStation())

	ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancel()

	err := resolveFunc(t, patternCSMSAcceptsReserveNow)(ctx, state, api.NewArgs(map[string]any{
		"timeout": defaultTimeout,
	}))
	if err == nil {
		t.Error("csmsAcceptsReserveResponse: want error when the run ends first, got nil")
	}
}

func Test_reserveNow_errorsWithoutPriorStep(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())

	err := runKeyword(t, state, patternStationRespondsReserveNow, map[string]any{
		"station": stationHandle,
		"status":  statusAccepted,
	})
	if err == nil {
		t.Error("stationRespondsWithReserveNow: want error without a pending CALL, got nil")
	}

	err = runKeyword(t, state, patternCSMSAcceptsReserveNow, map[string]any{
		"timeout": defaultTimeout,
	})
	if err == nil {
		t.Error("csmsAcceptsReserveResponse: want error without a pending response, got nil")
	}
}

func Test_disconnectStation(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := runKeyword(t, state, patternDisconnect, map[string]any{"station": stationHandle}); err != nil {
		t.Fatalf("disconnectStation: %v", err)
	}

	if station.IsOpen() {
		t.Error("station is open after Disconnect")
	}
}
