// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	patternCSMSSendRemoteStopRunning = "the CSMS sends RemoteStopTransaction for the running transaction" +
		" to station {station:string} within {timeout:duration}"
	patternOperatorRemoteStopRunning = "the operator asks the CSMS to send RemoteStopTransaction for the running transaction" +
		" to station {station:string}"
	patternCSMSSendGetConfigNoKey = "the CSMS sends GetConfiguration with no key" +
		" to station {station:string} within {timeout:duration}"
	patternCSMSSendGetConfigKey = "the CSMS sends GetConfiguration with key {key:string}" +
		" to station {station:string} within {timeout:duration}"
	patternStationRespondsGetConfigKeyValue = "station {station:string} responds to GetConfiguration" +
		" with key {key:string} and value {value:string}"
)

// Test_csmsCallBeforeAnswer_isKeptForTheNextStep verifies that a CSMS CALL
// that arrives before the CALLRESULT the station waits for does not fail
// the step, and that the next CSMS step reads it (OCPP-J 1.6 section 4.1.1).
func Test_csmsCallBeforeAnswer_isKeptForTheNextStep(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionReset, map[string]any{"type": resetTypeSoft}})

	if err := bootConf(t, state, station, bootConfPayload(float64(heartbeatIntervalInRange))); err != nil {
		t.Fatalf("csmsRespondsWithStatus with a CSMS CALL first: %v", err)
	}

	err := runKeyword(t, state, patternCSMSSendReset, map[string]any{
		"resetType": resetTypeSoft,
		"station":   stationHandle,
		"timeout":   defaultTimeout,
	})
	if err != nil {
		t.Fatalf("csmsEnqueuesReset: want the kept Reset CALL, got %v", err)
	}

	requireStashedCall(t, state, "ocpp16:csms_call:"+stationHandle+":"+actionReset)
}

// runningTransaction runs StartTransaction against a queued
// StartTransaction.conf with transactionIDPositive.
func runningTransaction(t *testing.T, station *mock.Station) *mock.State {
	t.Helper()

	state := newState(t, station)

	if err := startConf(t, state, station, float64(transactionIDPositive)); err != nil {
		t.Fatalf("csmsRespondsToStartTransaction: %v", err)
	}

	return state
}

// Test_csmsSendsRemoteStopForRunningTransaction verifies that the keyword
// checks the transactionId against the running transaction.
func Test_csmsSendsRemoteStopForRunningTransaction(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		transactionID int
		wantErr       bool
	}{
		{name: "running transaction", transactionID: transactionIDPositive, wantErr: false},
		{name: "other transaction", transactionID: transactionIDPositive + 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := runningTransaction(t, station)

			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, actionRemoteStopTransaction,
				map[string]any{"transactionId": float64(tc.transactionID)},
			})

			err := runKeyword(t, state, patternCSMSSendRemoteStopRunning, map[string]any{
				"station": stationHandle,
				"timeout": defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsRemoteStopForRunningTransaction: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// Test_runningTransactionKeywords_failWithoutTransaction verifies that both
// "running transaction" keywords fail when no transaction was started.
func Test_runningTransactionKeywords_failWithoutTransaction(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())

	err := runKeyword(t, state, patternCSMSSendRemoteStopRunning, map[string]any{
		"station": stationHandle,
		"timeout": defaultTimeout,
	})
	if err == nil {
		t.Error("csmsSendsRemoteStopForRunningTransaction: want error without a transaction, got nil")
	}

	err = runKeyword(t, state, patternOperatorRemoteStopRunning, map[string]any{"station": stationHandle})
	if err == nil {
		t.Error("operatorAsksRemoteStopForRunningTransaction: want error without a transaction, got nil")
	}
}

// Test_operatorAsksRemoteStopForRunningTransaction verifies that the
// operator step sends the RemoteStopTransaction.req of the running
// transaction through the control contract, and keeps the transactionId
// for StopTransaction.
func Test_operatorAsksRemoteStopForRunningTransaction(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := runningTransaction(t, station)
	control := &mock.Controller{}
	state.SetControl(control)

	err := runKeyword(t, state, patternOperatorRemoteStopRunning, map[string]any{"station": stationHandle})
	if err != nil {
		t.Fatalf("operatorAsksRemoteStopForRunningTransaction: %v", err)
	}

	want := []string{stationHandle, actionRemoteStopTransaction, `{"transactionId":42}`}

	calls := control.Calls()
	if len(calls) != 1 || calls[0].Operation != "SendCommand" || !slices.Equal(calls[0].Args, want) {
		t.Errorf("control calls = %+v, want one SendCommand with %v", calls, want)
	}

	if _, ok := state.Pop("ocpp16:transaction_id"); !ok {
		t.Error("the operator step removed the running transactionId")
	}
}

// Test_csmsSendsGetConfiguration_keys verifies the key checks of the
// GetConfiguration keywords (OCPP 1.6 section 6.23).
func Test_csmsSendsGetConfiguration_keys(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		pattern string
		payload map[string]any
		wantErr bool
	}{
		{name: "no key, none sent", pattern: patternCSMSSendGetConfigNoKey, payload: map[string]any{}, wantErr: false},
		{
			name: "no key, one sent", pattern: patternCSMSSendGetConfigNoKey,
			payload: map[string]any{"key": []any{configKeyHeartbeat}}, wantErr: true,
		},
		{
			name: "key, same key in other case", pattern: patternCSMSSendGetConfigKey,
			payload: map[string]any{"key": []any{"heartbeatinterval"}}, wantErr: false,
		},
		{name: "key, none sent", pattern: patternCSMSSendGetConfigKey, payload: map[string]any{}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			station.QueueFrame([]any{msgTypeCall, csmsUniqueID, "GetConfiguration", tc.payload})
			state := newState(t, station)

			err := runKeyword(t, state, tc.pattern, map[string]any{
				"key":     configKeyHeartbeat,
				"station": stationHandle,
				"timeout": defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// Test_stationRespondsToGetConfigurationWithKeyValue verifies that the
// keyword answers with one read-write key and its value.
func Test_stationRespondsToGetConfigurationWithKeyValue(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	state.Stash("ocpp16:csms_call:"+stationHandle+":GetConfiguration", csmsUniqueID)

	err := runKeyword(t, state, patternStationRespondsGetConfigKeyValue, map[string]any{
		"key":     configKeyHeartbeat,
		"station": stationHandle,
		"value":   "300",
	})
	if err != nil {
		t.Fatalf("stationRespondsToGetConfigurationWithKeyValue: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsToGetConfigurationWithKeyValue")

	keys, ok := payload["configurationKey"].([]any)
	if !ok || len(keys) != 1 {
		t.Fatalf("configurationKey = %v, want one key", payload["configurationKey"])
	}

	key, ok := keys[0].(map[string]any)
	readonly, isBool := key["readonly"].(bool)

	if !ok || !isBool || readonly || key["key"] != configKeyHeartbeat || key["value"] != "300" {
		t.Errorf("configurationKey[0] = %v, want HeartbeatInterval=300, read-write", keys[0])
	}
}
