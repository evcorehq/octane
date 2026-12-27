// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Patterns and values of the charging profile keywords tested in this file.
const (
	patternOperatorSetsProfile = "the operator asks the CSMS to send SetChargingProfile" +
		" {chargingProfileId:int} with purpose {purpose:string} and stackLevel {stackLevel:int}" +
		" and limit {limit:string} for connector {connectorId:int} to station {station:string}" +
		" for {duration:duration}"
	patternCSMSSetsProfile = "the CSMS sends SetChargingProfile with purpose {purpose:string}" +
		" and stackLevel {stackLevel:int} for connector {connectorId:int}" +
		" to station {station:string} within {timeout:duration}"
	patternProfile           = "the charging profile of station {station:string}"
	patternProfileAbsolute   = patternProfile + " has an absolute schedule with limit {limit:string}"
	patternProfileSchedule   = patternProfile + " has an absolute or relative schedule"
	patternProfileOwnID      = patternProfile + " has a chargingProfileId of its own"
	patternRespondSetProfile = "station {station:string} responds to SetChargingProfile" +
		" with status {status:string}"
	patternOperatorRemoteStartProfile = "the operator asks the CSMS to send RemoteStartTransaction" +
		" for idTag {idTag:string} and connector {connectorId:int} to station {station:string}" +
		" with a charging profile with limit {limit:string} for {duration:duration}"
	patternRemoteStartHasProfile = "the RemoteStartTransaction to station {station:string} has a charging profile"
	patternRemoteStart           = "the CSMS sends RemoteStartTransaction with connectorId {connectorId:int}" +
		" and idTag {idTag:string} to station {station:string} within {timeout:duration}"

	actionSetChargingProfile  = "SetChargingProfile"
	actionRemoteStartWithCP   = "RemoteStartTransaction"
	transactionStashKey       = "ocpp16:transaction_id:" + stationHandle
	purposeStation            = "ChargePointMaxProfile"
	purposeDefault            = "TxDefaultProfile"
	purposeTransaction        = "TxProfile"
	fieldProfileKind          = "chargingProfileKind"
	fieldProfilePurpose       = "chargingProfilePurpose"
	fieldProfileTransactionID = "transactionId"
	fieldSchedule             = "chargingSchedule"
	limitSixAmperes           = "6.0"
	limitOther                = "7"
	profileIDOne              = 1
	profileIDTwo              = 2
	stackLevelLowest          = 0
	scheduleSeconds           = 3600
)

// chargingProfile returns an absolute TxDefaultProfile (OCPP 1.6 section
// 7.8) with the changes on top. A nil value removes a field.
func chargingProfile(id int, changes map[string]any) map[string]any {
	profile := map[string]any{
		"chargingProfileId": float64(id),
		"stackLevel":        float64(stackLevelLowest),
		fieldProfilePurpose: purposeDefault,
		fieldProfileKind:    "Absolute",
		"validFrom":         currentTimeValid,
		"validTo":           "2024-01-01T13:00:00Z",
		fieldSchedule:       chargingSchedule(nil),
	}

	return changed(profile, changes)
}

// chargingSchedule returns a schedule (section 7.13) with the changes on
// top.
func chargingSchedule(changes map[string]any) map[string]any {
	return changed(map[string]any{
		"duration":         float64(scheduleSeconds),
		"startSchedule":    currentTimeValid,
		"chargingRateUnit": "A",
		"chargingSchedulePeriod": []any{
			map[string]any{"startPeriod": float64(0), "limit": float64(6)},
		},
	}, changes)
}

// changed returns object with the changes on top.
func changed(object, changes map[string]any) map[string]any {
	maps.Copy(object, changes)
	maps.DeleteFunc(object, func(_ string, value any) bool { return value == nil })

	return object
}

// receiveProfile queues a SetChargingProfile CALL with profile for
// connector 1 and runs the keyword that waits for it.
func receiveProfile(
	t *testing.T,
	state *mock.State,
	station *mock.Station,
	profile map[string]any,
	want map[string]any,
) error {
	t.Helper()

	station.QueueFrame([]any{
		msgTypeCall, nextIDOf(state), actionSetChargingProfile,
		map[string]any{"connectorId": float64(connectorIDOne), "csChargingProfiles": profile},
	})

	return runKeyword(t, state, patternCSMSSetsProfile, changed(map[string]any{
		"purpose":     purposeDefault,
		"stackLevel":  stackLevelLowest,
		"connectorId": connectorIDOne,
		"station":     stationHandle,
		"timeout":     defaultTimeout,
	}, want))
}

func Test_operatorSetsChargingProfile(t *testing.T) {
	t.Parallel()

	const valid = `"chargingProfileKind":"Absolute","validFrom":"2024-01-01T12:00:00Z",` +
		`"validTo":"2024-01-01T13:00:00Z","chargingSchedule":{"duration":3600,` +
		`"startSchedule":"2024-01-01T12:00:00Z","chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":[{"startPeriod":0,"limit":6,"numberPhases":3}]}}}`

	for _, tc := range []struct {
		name        string
		purpose     string
		transaction int
		want        string
	}{
		{
			name: "default profile", purpose: purposeDefault, transaction: transactionIDPositive,
			want: `{"connectorId":1,"csChargingProfiles":{"chargingProfileId":1,` +
				`"stackLevel":0,"chargingProfilePurpose":"TxDefaultProfile",` + valid,
		},
		{
			name: "profile of the running transaction", purpose: purposeTransaction,
			transaction: transactionIDPositive,
			want: `{"connectorId":1,"csChargingProfiles":{"chargingProfileId":1,` +
				`"transactionId":42,"stackLevel":0,"chargingProfilePurpose":"TxProfile",` + valid,
		},
		{name: "no running transaction", purpose: purposeTransaction, transaction: transactionIDZero, want: ""},
		{name: "unknown purpose", purpose: "Other", transaction: transactionIDZero, want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			state := newState(t, mock.NewMockStation())
			control := &mock.Controller{}
			state.SetControl(control)

			if tc.transaction != transactionIDZero {
				state.Stash(transactionStashKey, tc.transaction)
			}

			err := runKeyword(t, state, patternOperatorSetsProfile, map[string]any{
				"chargingProfileId": profileIDOne,
				"purpose":           tc.purpose,
				"stackLevel":        stackLevelLowest,
				"limit":             limitSixAmperes,
				"connectorId":       connectorIDOne,
				"station":           stationHandle,
				"duration":          time.Hour,
			})
			if (err != nil) != (tc.want == "") {
				t.Fatalf("operatorSetsChargingProfile: %v", err)
			}

			if tc.want != "" {
				requireOneCommand(t, control, stationHandle, actionSetChargingProfile, tc.want)
			}
		})
	}
}

// Test_csmsSendsSetChargingProfile verifies the checks on the request: the
// fields that the step names, and the transactionId of a TxProfile (OCPP
// 1.6 section 3.13.1).
func Test_csmsSendsSetChargingProfile(t *testing.T) {
	t.Parallel()

	transactionProfile := func(transactionID any) map[string]any {
		return chargingProfile(profileIDOne, map[string]any{
			fieldProfilePurpose: purposeTransaction, fieldProfileTransactionID: transactionID,
		})
	}
	wantTransaction := map[string]any{"purpose": purposeTransaction}

	for _, tc := range []struct {
		name    string
		profile map[string]any
		want    map[string]any
		wantErr bool
	}{
		{name: "default profile", profile: chargingProfile(profileIDOne, nil), want: nil, wantErr: false},
		{
			name: "other connector", profile: chargingProfile(profileIDOne, nil),
			want: map[string]any{"connectorId": connectorIDTwo}, wantErr: true,
		},
		{
			name: "other purpose", profile: chargingProfile(profileIDOne, nil),
			want: map[string]any{"purpose": purposeStation}, wantErr: true,
		},
		{
			name: "other stackLevel", profile: chargingProfile(profileIDOne, nil),
			want: map[string]any{"stackLevel": stackLevelLowest + 1}, wantErr: true,
		},
		{
			name: "transactionId in a default profile",
			profile: chargingProfile(profileIDOne, map[string]any{
				fieldProfileTransactionID: float64(transactionIDPositive),
			}),
			want: nil, wantErr: true,
		},
		{
			name: "running transaction", profile: transactionProfile(float64(transactionIDPositive)),
			want: wantTransaction, wantErr: false,
		},
		{
			name: "other transaction", profile: transactionProfile(float64(transactionIDPositive + 1)),
			want: wantTransaction, wantErr: true,
		},
		{name: "no transactionId", profile: transactionProfile(nil), want: wantTransaction, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)
			state.Stash(transactionStashKey, transactionIDPositive)

			err := receiveProfile(t, state, station, tc.profile, tc.want)
			if (err != nil) != tc.wantErr {
				t.Errorf("csmsSendsSetChargingProfile: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// Test_chargingProfileSchedule verifies the two keywords for the schedule of
// a profile (OCPP 1.6 sections 7.8, 7.9 and 7.13).
func Test_chargingProfileSchedule(t *testing.T) {
	t.Parallel()

	relative := func(start any) map[string]any {
		return map[string]any{
			fieldProfileKind: "Relative", "validFrom": nil, "validTo": nil,
			fieldSchedule: chargingSchedule(map[string]any{"startSchedule": start}),
		}
	}

	for _, tc := range []struct {
		name         string
		changes      map[string]any
		limit        string
		wantAbsolute bool
		wantEither   bool
	}{
		{name: "absolute", changes: nil, limit: limitSixAmperes, wantAbsolute: true, wantEither: true},
		{name: "other limit", changes: nil, limit: limitOther, wantAbsolute: false, wantEither: true},
		{
			name:    "limit in watts",
			changes: map[string]any{fieldSchedule: chargingSchedule(map[string]any{"chargingRateUnit": "W"})},
			limit:   limitSixAmperes, wantAbsolute: false, wantEither: true,
		},
		{name: "limit is no decimal", changes: nil, limit: "six", wantAbsolute: false, wantEither: true},
		{
			name: "absolute without validTo", changes: map[string]any{"validTo": nil},
			limit: limitSixAmperes, wantAbsolute: false, wantEither: false,
		},
		{
			name:    "absolute without duration",
			changes: map[string]any{fieldSchedule: chargingSchedule(map[string]any{"duration": nil})},
			limit:   limitSixAmperes, wantAbsolute: false, wantEither: false,
		},
		{
			name: "relative", changes: relative(nil),
			limit: limitSixAmperes, wantAbsolute: false, wantEither: true,
		},
		{
			name: "relative with startSchedule", changes: relative(currentTimeValid),
			limit: limitSixAmperes, wantAbsolute: false, wantEither: false,
		},
		{
			name:    "recurring",
			changes: map[string]any{fieldProfileKind: "Recurring", "recurrencyKind": "Daily"},
			limit:   limitSixAmperes, wantAbsolute: false, wantEither: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)

			err := receiveProfile(t, state, station, chargingProfile(profileIDOne, tc.changes), nil)
			if err != nil {
				t.Fatalf("csmsSendsSetChargingProfile: %v", err)
			}

			args := map[string]any{"station": stationHandle, "limit": tc.limit}

			err = runKeyword(t, state, patternProfileAbsolute, args)
			if (err == nil) != tc.wantAbsolute {
				t.Errorf("absolute: err = %v, want pass %v", err, tc.wantAbsolute)
			}

			err = runKeyword(t, state, patternProfileSchedule, map[string]any{"station": stationHandle})
			if (err == nil) != tc.wantEither {
				t.Errorf("absolute or relative: err = %v, want pass %v", err, tc.wantEither)
			}

			// A profile that has an absolute schedule but fails above has another limit.
			wantLimit := tc.wantAbsolute || tc.name == "relative"

			err = runKeyword(t, state, patternProfileSchedule+" with limit {limit:string}", args)
			if (err == nil) != wantLimit {
				t.Errorf("absolute or relative with limit: err = %v, want pass %v", err, wantLimit)
			}
		})
	}
}

func Test_chargingProfileIDIsUnique(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	for index, step := range []struct {
		id      int
		wantErr bool
	}{
		{id: profileIDOne, wantErr: false},
		{id: profileIDTwo, wantErr: false},
		{id: profileIDOne, wantErr: true},
	} {
		if err := receiveProfile(t, state, station, chargingProfile(step.id, nil), nil); err != nil {
			t.Fatalf("profile %d: %v", index, err)
		}

		err := runKeyword(t, state, patternProfileOwnID, map[string]any{"station": stationHandle})
		if (err != nil) != step.wantErr {
			t.Errorf("profile %d: err = %v, wantErr %v", index, err, step.wantErr)
		}
	}
}

func Test_chargingProfile_errorsWithoutProfile(t *testing.T) {
	t.Parallel()

	for _, pattern := range []string{
		patternProfileAbsolute, patternProfileSchedule, patternProfileOwnID, patternRemoteStartHasProfile,
	} {
		err := runKeyword(t, newState(t, mock.NewMockStation()), pattern, map[string]any{
			"station": stationHandle, "limit": limitSixAmperes,
		})
		if err == nil {
			t.Errorf("%s: want error without a profile, got nil", pattern)
		}
	}
}

// requireAnswer runs the keyword that answers a CSMS CALL: a status that the
// spec does not have fails before anything is sent.
func requireAnswer(t *testing.T, state api.State, station *mock.Station, pattern, status string) {
	t.Helper()

	args := map[string]any{"station": stationHandle, "status": "Other"}
	if err := runKeyword(t, state, pattern, args); err == nil {
		t.Errorf("%s: want error for status Other, got nil", pattern)
	}

	args["status"] = status
	if err := runKeyword(t, state, pattern, args); err != nil {
		t.Fatalf("%s: %v", pattern, err)
	}

	payload := requireSentCallResultPayload(t, station, pattern)
	if payload["status"] != status {
		t.Errorf("payload.status: want %q, got %v", status, payload["status"])
	}
}

func Test_stationRespondsToSetChargingProfile(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	if err := receiveProfile(t, state, station, chargingProfile(profileIDOne, nil), nil); err != nil {
		t.Fatalf("csmsSendsSetChargingProfile: %v", err)
	}

	requireAnswer(t, state, station, patternRespondSetProfile, "NotSupported")
}

func Test_operatorAsksRemoteStartWithProfile(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())
	control := &mock.Controller{}
	state.SetControl(control)

	args := map[string]any{
		"idTag": idTagValue, "connectorId": connectorIDOne, "station": stationHandle,
		"limit": "six", "duration": time.Hour,
	}

	if err := runKeyword(t, state, patternOperatorRemoteStartProfile, args); err == nil {
		t.Error("operatorAsksRemoteStartWithProfile: want error for limit six, got nil")
	}

	args["limit"] = limitSixAmperes

	if err := runKeyword(t, state, patternOperatorRemoteStartProfile, args); err != nil {
		t.Fatalf("operatorAsksRemoteStartWithProfile: %v", err)
	}

	requireOneCommand(t, control, stationHandle, actionRemoteStartWithCP,
		`{"connectorId":1,"idTag":"AABBCC","chargingProfile":{"chargingProfileId":1,"stackLevel":0,`+
			`"chargingProfilePurpose":"TxProfile","chargingProfileKind":"Absolute",`+
			`"validFrom":"2024-01-01T12:00:00Z","validTo":"2024-01-01T13:00:00Z",`+
			`"chargingSchedule":{"duration":3600,"startSchedule":"2024-01-01T12:00:00Z",`+
			`"chargingRateUnit":"A",`+
			`"chargingSchedulePeriod":[{"startPeriod":0,"limit":6,"numberPhases":3}]}}}`)
}

// A remote start without a profile breaks the rule. Without a remote start the
// step has nothing to check.
func Test_remoteStartHasProfile_missing(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionRemoteStartWithCP, map[string]any{
		"connectorId": float64(connectorIDOne), "idTag": idTagValue,
	}})

	state := newState(t, station)
	args := map[string]any{
		"connectorId": connectorIDOne, "idTag": idTagValue, "station": stationHandle, "timeout": defaultTimeout,
	}

	err := runKeyword(t, state, patternRemoteStartHasProfile, args)
	if _, isMissing := errors.AsType[api.MissingStepError](err); !isMissing {
		t.Errorf("without a remote start: error %v, want a missing step", err)
	}

	if err := runKeyword(t, state, patternRemoteStart, args); err != nil {
		t.Fatal(err)
	}

	err = runKeyword(t, state, patternRemoteStartHasProfile, args)
	if _, isMissing := errors.AsType[api.MissingStepError](err); err == nil || isMissing {
		t.Errorf("without a profile: error %v, want a failure of the CSMS", err)
	}
}

// Test_remoteStartHasProfile verifies that the profile of a remote start is
// a TxProfile without transactionId (OCPP 1.6 sections 5.11 and 6.33).
func Test_remoteStartHasProfile(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		profile map[string]any
		wantErr bool
	}{
		{name: "no profile", profile: nil, wantErr: true},
		{
			name:    "for the new transaction",
			profile: map[string]any{fieldProfilePurpose: purposeTransaction}, wantErr: false,
		},
		{
			name: "with transactionId",
			profile: map[string]any{
				fieldProfilePurpose: purposeTransaction, fieldProfileTransactionID: float64(transactionIDPositive),
			},
			wantErr: true,
		},
		{name: "other purpose", profile: map[string]any{fieldProfilePurpose: purposeDefault}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			payload := map[string]any{"connectorId": float64(connectorIDOne), "idTag": idTagValue}
			if tc.profile != nil {
				payload["chargingProfile"] = chargingProfile(profileIDOne, tc.profile)
			}

			station := mock.NewMockStation()
			station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionRemoteStartWithCP, payload})

			state := newState(t, station)
			args := map[string]any{
				"connectorId": connectorIDOne, "idTag": idTagValue,
				"station": stationHandle, "timeout": defaultTimeout,
			}

			startErr := runKeyword(t, state, patternRemoteStart, args)
			if startErr != nil && !tc.wantErr {
				t.Fatalf("csmsSendsRemoteStart: %v", startErr)
			}

			err := runKeyword(t, state, patternRemoteStartHasProfile, args)
			if (err != nil) != tc.wantErr {
				t.Errorf("remoteStartHasProfile: err = %v, wantErr %v", err, tc.wantErr)
			}

			if tc.wantErr {
				return
			}

			if err := runKeyword(t, state, patternProfileSchedule, args); err != nil {
				t.Errorf("profileIsAbsoluteOrRelative: %v", err)
			}
		})
	}
}
