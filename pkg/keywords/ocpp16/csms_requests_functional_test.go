// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// csmsRequest is a request of the CSMS, the values with which a step waits for
// it, and the step that answers it.
type csmsRequest struct {
	action, request, other string
	receive                string
	values                 map[string]any
	answer, status         string
}

func csmsRequests() []csmsRequest {
	return []csmsRequest{
		{
			action: actionReset, request: `{"type":"Soft"}`, other: `{"type":"Hard"}`,
			receive: patternCSMSSendReset, values: map[string]any{"resetType": resetTypeSoft},
			answer: patternStationRespondsReset, status: statusAccepted,
		},
		{
			action: actionClearCache, request: `{}`, receive: patternCSMSSendClearCache,
			answer: patternStationRespondsClearCache, status: statusAccepted,
		},
		{
			action: actionChangeAvailability, request: `{"connectorId":1,"type":"Operative"}`,
			other: `{"connectorId":2,"type":"Operative"}`, receive: patternCSMSSendAvail,
			values: map[string]any{"connectorId": connectorIDOne, "availType": statusOperative},
			answer: patternStationRespondsAvail, status: statusAccepted,
		},
		{
			action: actionUnlockConnector, request: `{"connectorId":1}`, other: `{"connectorId":2}`,
			receive: patternCSMSSendUnlock, values: map[string]any{"connectorId": connectorIDOne},
			answer: patternStationRespondsUnlock, status: statusUnlocked,
		},
		{
			action: actionRemoteStartTransaction, request: `{"connectorId":1,"idTag":"AABBCC"}`,
			other: `{"connectorId":1,"idTag":"ZZYYXX"}`, receive: patternCSMSSendRemoteStart,
			values: map[string]any{"connectorId": connectorIDOne, "idTag": idTagValue},
			answer: patternStationRespondsRemoteStart, status: statusAccepted,
		},
		{
			action: actionRemoteStopTransaction, request: `{"transactionId":42}`, other: `{"transactionId":43}`,
			receive: patternCSMSSendRemoteStop, values: map[string]any{"transactionId": transactionIDPositive},
			answer: patternStationRespondsRemoteStop, status: statusAccepted,
		},
	}
}

// receiveRequest runs the step that waits for test when the CSMS sends payload.
func receiveRequest(t *testing.T, state *mock.State, station *mock.Station, test csmsRequest, payload string) error {
	t.Helper()

	queueCall(t, station, test.action, payload)

	values := map[string]any{"station": stationHandle, "timeout": defaultTimeout}
	for name, value := range test.values {
		values[name] = value
	}

	return runKeyword(t, state, test.receive, values)
}

// Test_csmsRequest_roundTrip verifies that a step receives the request of the
// CSMS, and that the next one answers it with the message id of the request.
func Test_csmsRequest_roundTrip(t *testing.T) {
	t.Parallel()

	for _, test := range csmsRequests() {
		t.Run(test.action, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)

			if err := receiveRequest(t, state, station, test, test.request); err != nil {
				t.Fatal(err)
			}

			err := runKeyword(t, state, test.answer, map[string]any{"station": stationHandle, "status": test.status})
			if err != nil {
				t.Fatal(err)
			}

			requireSent(t, station, `{"status":"`+test.status+`"}`)
		})
	}
}

// Test_csmsRequest_otherValueFails verifies that a step refuses the request
// that it waits for when a field has another value.
func Test_csmsRequest_otherValueFails(t *testing.T) {
	t.Parallel()

	for _, test := range csmsRequests() {
		if test.other == "" {
			continue
		}

		station := mock.NewMockStation()

		if err := receiveRequest(t, newState(t, station), station, test, test.other); err == nil {
			t.Errorf("%s %s: want an error, got nil", test.action, test.other)
		}
	}
}
