// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Patterns and values of the ClearChargingProfile and GetCompositeSchedule
// keywords tested in this file.
const (
	patternOperatorClearsByID = "the operator asks the CSMS to send ClearChargingProfile" +
		" for the charging profile with purpose {purpose:string} to station {station:string}"
	patternClearsByID = "the CSMS sends ClearChargingProfile for the charging profile" +
		" with purpose {purpose:string} to station {station:string} within {timeout:duration}"
	patternClearsByCriteria = "the CSMS sends ClearChargingProfile with purpose {purpose:string}" +
		" and stackLevel {stackLevel:int} for connector {connectorId:int}" +
		" to station {station:string} within {timeout:duration}"
	patternClearsAll = "the CSMS sends ClearChargingProfile for all charging profiles" +
		" to station {station:string} within {timeout:duration}"
	patternRespondClear = "station {station:string} responds to ClearChargingProfile" +
		" with status {status:string}"
	patternCSMSComposite = "the CSMS sends GetCompositeSchedule with duration {duration:int}" +
		" and chargingRateUnit {chargingRateUnit:string} for connector {connectorId:int}" +
		" to station {station:string} within {timeout:duration}"
	patternRespondComposite = "station {station:string} responds to GetCompositeSchedule" +
		" with limit {limit:string}"

	actionClearChargingProfile = "ClearChargingProfile"
	actionGetCompositeSchedule = "GetCompositeSchedule"
	compositeSeconds           = 300
)

// Test_operatorClearsProfileByID verifies that the request holds only the id
// of the profile with the purpose of the step.
func Test_operatorClearsProfileByID(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	control := &mock.Controller{}
	state.SetControl(control)

	args := map[string]any{"purpose": purposeDefault, "station": stationHandle}

	if err := runKeyword(t, state, patternOperatorClearsByID, args); err == nil {
		t.Error("operatorClearsProfileByID: want error without a profile, got nil")
	}

	if err := receiveProfile(t, state, station, chargingProfile(profileIDTwo, nil), nil); err != nil {
		t.Fatalf("csmsSendsSetChargingProfile: %v", err)
	}

	if err := runKeyword(t, state, patternOperatorClearsByID, args); err != nil {
		t.Fatalf("operatorClearsProfileByID: %v", err)
	}

	requireOneCommand(t, control, stationHandle, actionClearChargingProfile, `{"id":2}`)
}

// Test_csmsClearsProfiles verifies that each keyword takes a request with
// exactly the fields of its step (OCPP 1.6 section 6.13).
func Test_csmsClearsProfiles(t *testing.T) {
	t.Parallel()

	criteria := map[string]any{
		"connectorId":       float64(connectorIDOne),
		fieldProfilePurpose: purposeDefault,
		"stackLevel":        float64(stackLevelLowest),
	}

	for _, tc := range []struct {
		name    string
		payload map[string]any
		pattern string
	}{
		{name: "by id", payload: map[string]any{"id": float64(profileIDTwo)}, pattern: patternClearsByID},
		{name: "by criteria", payload: criteria, pattern: patternClearsByCriteria},
		{name: "all", payload: map[string]any{}, pattern: patternClearsAll},
		{name: "other id", payload: map[string]any{"id": float64(profileIDOne)}, pattern: ""},
	} {
		for _, pattern := range []string{patternClearsByID, patternClearsByCriteria, patternClearsAll} {
			t.Run(tc.name+"/"+pattern, func(t *testing.T) {
				t.Parallel()

				station := mock.NewMockStation()
				state := newState(t, station)

				err := receiveProfile(t, state, station, chargingProfile(profileIDTwo, nil), nil)
				if err != nil {
					t.Fatalf("csmsSendsSetChargingProfile: %v", err)
				}

				// The answer below repeats the id of the first CALL.
				state.Pop("ocpp16:csms_ids:" + stationHandle)
				station.QueueFrame([]any{msgTypeCall, nextIDOf(state), actionClearChargingProfile, tc.payload})

				err = runKeyword(t, state, pattern, map[string]any{
					"purpose": purposeDefault, "stackLevel": stackLevelLowest,
					"connectorId": connectorIDOne, "station": stationHandle, "timeout": defaultTimeout,
				})
				if (err == nil) != (pattern == tc.pattern) {
					t.Fatalf("err = %v, want pass %v", err, pattern == tc.pattern)
				}

				if err == nil {
					requireAnswer(t, state, station, patternRespondClear, "Unknown")
				}
			})
		}
	}
}

// Test_getCompositeSchedule_roundTrip verifies the checks on the request and
// the schedule of the answer (OCPP 1.6 sections 6.21 and 6.22).
func Test_getCompositeSchedule_roundTrip(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	respond := map[string]any{"station": stationHandle, "limit": limitSixAmperes}
	if err := runKeyword(t, state, patternRespondComposite, respond); err == nil {
		t.Error("stationRespondsWithCompositeSchedule: want error without a CALL, got nil")
	}

	for id, unit := range []any{"W", nil, "A"} {
		station.QueueFrame([]any{
			msgTypeCall, []string{"csms-003", "csms-002", csmsUniqueID}[id], actionGetCompositeSchedule,
			changed(map[string]any{
				"connectorId": float64(connectorIDOne), "duration": float64(compositeSeconds),
			}, map[string]any{"chargingRateUnit": unit}),
		})

		err := runKeyword(t, state, patternCSMSComposite, map[string]any{
			"duration": compositeSeconds, "chargingRateUnit": "A",
			"connectorId": connectorIDOne, "station": stationHandle, "timeout": defaultTimeout,
		})
		if (err == nil) != (unit == "A") {
			t.Fatalf("csmsSendsGetCompositeSchedule: unit %v: %v", unit, err)
		}
	}

	if err := runKeyword(t, state, patternRespondComposite, respond); err != nil {
		t.Fatalf("stationRespondsWithCompositeSchedule: %v", err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsWithCompositeSchedule")
	if payload["status"] != statusAccepted || payload["scheduleStart"] != currentTimeValid {
		t.Errorf("payload: %v", payload)
	}

	schedule, ok := payload[fieldSchedule].(map[string]any)
	if !ok || schedule["duration"] != float64(compositeSeconds) || schedule["startSchedule"] != nil {
		t.Errorf("chargingSchedule: %v", payload[fieldSchedule])
	}
}

// The station answers in the unit that the CSMS asks for.
func Test_getCompositeSchedule_unitOfTheRequest(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionGetCompositeSchedule, map[string]any{
		"connectorId": float64(connectorIDOne), "duration": float64(compositeSeconds), "chargingRateUnit": "W",
	}})

	err := runKeyword(t, state, patternCSMSComposite, map[string]any{
		"duration": compositeSeconds, "chargingRateUnit": "W",
		"connectorId": connectorIDOne, "station": stationHandle, "timeout": defaultTimeout,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = runKeyword(t, state, patternRespondComposite, map[string]any{"station": stationHandle, "limit": "1380.0"})
	if err != nil {
		t.Fatal(err)
	}

	payload := requireSentCallResultPayload(t, station, "stationRespondsWithCompositeSchedule")

	schedule, ok := payload[fieldSchedule].(map[string]any)
	if !ok || schedule["chargingRateUnit"] != "W" {
		t.Errorf("chargingSchedule: %v, want the unit W", payload[fieldSchedule])
	}
}
