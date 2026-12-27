// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Patterns and values of the local list keywords tested in this file.
const (
	patternCSMSSendGetLocalListVersion = "the CSMS sends GetLocalListVersion" +
		" to station {station:string} within {timeout:duration}"
	patternStationRespondsLocalListVersion = "station {station:string} responds to" +
		" GetLocalListVersion with listVersion {listVersion:int}"
	patternOperatorSendsLocalList = "the operator asks the CSMS to send SendLocalList" +
		" to station {station:string} with listVersion {listVersion:int}" +
		" and updateType {updateType:string} for idTag {idTag:string}"
	patternCSMSSendLocalList = "the CSMS sends SendLocalList with updateType {updateType:string}" +
		" to station {station:string} within {timeout:duration}"
	patternLocalListHas = "the local list update of station {station:string} has" +
		" idTag {idTag:string} with status {status:string}"
	patternLocalListHasOnly = "the local list update of station {station:string} has only" +
		" idTag {idTag:string} with status {status:string}"
	patternLocalListVersionHigher = "the listVersion of the local list update of station" +
		" {station:string} is higher than before"
	patternStationRespondsLocalList = "station {station:string} responds to SendLocalList" +
		" with status {status:string}"

	actionGetLocalListVersion = "GetLocalListVersion"
	actionSendLocalList       = "SendLocalList"
	updateTypeFull            = "Full"
	updateTypeDifferential    = "Differential"
	idTagSecond               = "DDEEFF"
	listVersionOne            = 1
)

// localListEntry returns an AuthorizationData (OCPP 1.6 section 7.1).
func localListEntry(idTag, status string) map[string]any {
	return map[string]any{"idTag": idTag, "idTagInfo": map[string]any{"status": status}}
}

// receiveLocalList queues a SendLocalList CALL and runs the keyword that
// waits for it with wantType.
func receiveLocalList(
	t *testing.T,
	state *mock.State,
	station *mock.Station,
	wantType, updateType string,
	listVersion int,
	entries ...any,
) error {
	t.Helper()

	station.QueueFrame([]any{
		msgTypeCall, nextIDOf(state), actionSendLocalList,
		map[string]any{
			"listVersion":            float64(listVersion),
			"localAuthorizationList": entries,
			"updateType":             updateType,
		},
	})

	return runKeyword(t, state, patternCSMSSendLocalList, map[string]any{
		"updateType": wantType,
		"station":    stationHandle,
		"timeout":    defaultTimeout,
	})
}

func Test_getLocalListVersion_roundTrip(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionGetLocalListVersion, map[string]any{}})

	err := runKeyword(t, state, patternCSMSSendGetLocalListVersion, map[string]any{
		"station": stationHandle,
		"timeout": defaultTimeout,
	})
	if err != nil {
		t.Fatalf("csmsSendsGetLocalListVersion: %v", err)
	}

	err = runKeyword(t, state, patternStationRespondsLocalListVersion, map[string]any{
		"station":     stationHandle,
		"listVersion": -1,
	})
	if err != nil {
		t.Fatalf("stationRespondsToGetLocalListVersion: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsToGetLocalListVersion")
	if payload["listVersion"] != float64(-1) {
		t.Errorf("payload.listVersion: want -1, got %v", payload["listVersion"])
	}
}

// Test_operatorSendsLocalList verifies the SendLocalList.req of the operator
// step (OCPP 1.6 section 6.41), and that a value that is no UpdateType fails
// before the CSMS is asked anything.
func Test_operatorSendsLocalList(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())
	control := &mock.Controller{}
	state.SetControl(control)

	args := map[string]any{
		"station":     stationHandle,
		"listVersion": listVersionOne,
		"updateType":  "Partial",
		"idTag":       idTagValue,
	}

	if err := runKeyword(t, state, patternOperatorSendsLocalList, args); err == nil {
		t.Error("operatorSendsLocalList: want error for updateType Partial, got nil")
	}

	args["updateType"] = updateTypeFull

	if err := runKeyword(t, state, patternOperatorSendsLocalList, args); err != nil {
		t.Fatalf("operatorSendsLocalList: %v", err)
	}

	requireOneCommand(t, control, stationHandle, actionSendLocalList,
		`{"listVersion":1,"localAuthorizationList":`+
			`[{"idTag":"AABBCC","idTagInfo":{"status":"Accepted"}}],"updateType":"Full"}`)
}

// Test_csmsSendsLocalList verifies the checks on SendLocalList.req: the
// updateType of the step, a listVersion that is neither 0 nor -1 (section
// 6.41, errata), and idTagInfo in every entry of a full list (section 7.1).
func Test_csmsSendsLocalList(t *testing.T) {
	t.Parallel()

	entry := localListEntry(idTagValue, statusAccepted)

	for _, tc := range []struct {
		name       string
		updateType string
		version    int
		entry      map[string]any
		wantErr    bool
	}{
		{name: "full list", updateType: updateTypeFull, version: listVersionOne, entry: entry, wantErr: false},
		{name: "other updateType", updateType: updateTypeDifferential, version: listVersionOne, entry: entry, wantErr: true},
		{name: "listVersion 0", updateType: updateTypeFull, version: 0, entry: entry, wantErr: true},
		{name: "listVersion -1", updateType: updateTypeFull, version: -1, entry: entry, wantErr: true},
		{
			name: "full list without idTagInfo", updateType: updateTypeFull, version: listVersionOne,
			entry: map[string]any{"idTag": idTagValue}, wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()

			err := receiveLocalList(
				t, newState(t, station), station, updateTypeFull, tc.updateType, tc.version, tc.entry,
			)
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsLocalList: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// Test_localListEntries verifies the checks on the entries of an update.
func Test_localListEntries(t *testing.T) {
	t.Parallel()

	accepted := localListEntry("aabbcc", statusAccepted)
	blocked := localListEntry(idTagValue, statusBlocked)
	other := localListEntry(idTagSecond, statusAccepted)

	for _, tc := range []struct {
		name        string
		entries     []any
		wantErr     bool
		wantOnlyErr bool
	}{
		{name: "the idTag", entries: []any{accepted}, wantErr: false, wantOnlyErr: false},
		{name: "the idTag and another", entries: []any{other, accepted}, wantErr: false, wantOnlyErr: true},
		{name: "other status", entries: []any{blocked}, wantErr: true, wantOnlyErr: true},
		{name: "another idTag", entries: []any{other}, wantErr: true, wantOnlyErr: true},
		{name: "no idTagInfo", entries: []any{map[string]any{"idTag": idTagValue}}, wantErr: true, wantOnlyErr: true},
		{name: "empty list", entries: []any{}, wantErr: true, wantOnlyErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)

			err := receiveLocalList(
				t, state, station, updateTypeDifferential, updateTypeDifferential, listVersionOne, tc.entries...,
			)
			if err != nil {
				t.Fatalf("csmsSendsLocalList: %v", err)
			}

			args := map[string]any{"station": stationHandle, "idTag": idTagValue, "status": statusAccepted}

			if err := runKeyword(t, state, patternLocalListHas, args); (err != nil) != tc.wantErr {
				t.Errorf("localListHas: err = %v, wantErr %v", err, tc.wantErr)
			}

			if err := runKeyword(t, state, patternLocalListHasOnly, args); (err != nil) != tc.wantOnlyErr {
				t.Errorf("localListHasOnly: err = %v, wantErr %v", err, tc.wantOnlyErr)
			}
		})
	}
}

// Test_localListVersionIsHigher verifies the comparison with the update the
// station received before.
func Test_localListVersionIsHigher(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		versions []int
		wantErr  bool
	}{
		{name: "higher", versions: []int{1, 2}, wantErr: false},
		{name: "same", versions: []int{2, 2}, wantErr: true},
		{name: "lower", versions: []int{3, 2}, wantErr: true},
		{name: "first update", versions: []int{1}, wantErr: true},
		{name: "no update", versions: nil, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)

			for _, version := range tc.versions {
				err := receiveLocalList(
					t, state, station, updateTypeFull, updateTypeFull, version,
					localListEntry(idTagValue, statusAccepted),
				)
				if err != nil {
					t.Fatalf("csmsSendsLocalList: %v", err)
				}
			}

			err := runKeyword(t, state, patternLocalListVersionHigher, map[string]any{"station": stationHandle})
			if (err != nil) != tc.wantErr {
				t.Errorf("localListVersionIsHigher: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func Test_stationRespondsToSendLocalList(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	err := receiveLocalList(
		t, state, station, updateTypeFull, updateTypeFull, listVersionOne,
		localListEntry(idTagValue, statusAccepted),
	)
	if err != nil {
		t.Fatalf("csmsSendsLocalList: %v", err)
	}

	err = runKeyword(t, state, patternStationRespondsLocalList, map[string]any{
		"station": stationHandle, "status": statusRejected,
	})
	if err == nil {
		t.Error("stationRespondsToSendLocalList: want error, Rejected is no UpdateStatus, got nil")
	}

	err = runKeyword(t, state, patternStationRespondsLocalList, map[string]any{
		"station": stationHandle, "status": "Failed",
	})
	if err != nil {
		t.Fatalf("stationRespondsToSendLocalList: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsToSendLocalList")
	if payload["status"] != "Failed" {
		t.Errorf("payload.status: want Failed, got %v", payload["status"])
	}
}
