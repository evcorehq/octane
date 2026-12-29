// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Patterns and values of the reservation keywords tested in this file.
const (
	patternOperatorReserves = "the operator asks the CSMS to reserve connector {connectorId:int}" +
		" of station {station:string} for idTag {idTag:string}" +
		" with reservationId {reservationId:int} for {duration:duration}"
	patternOperatorReservesParent = "the operator asks the CSMS to reserve connector {connectorId:int}" +
		" of station {station:string} for idTag {idTag:string} and parentIdTag {parentIdTag:string}" +
		" with reservationId {reservationId:int} for {duration:duration}"
	patternCSMSSendReserveNowParent = "the CSMS sends ReserveNow with connectorId {connectorId:int}" +
		" and idTag {idTag:string} and parentIdTag {parentIdTag:string}" +
		" to station {station:string} within {timeout:duration}"
	patternReservationExpires = "the reservation of station {station:string} expires" +
		" within {timeout:duration}"
	patternOperatorCancelsReservation = "the operator asks the CSMS to send CancelReservation" +
		" for the reservation to station {station:string}"
	patternCSMSCancelsReservation = "the CSMS sends CancelReservation for the reservation" +
		" to station {station:string} within {timeout:duration}"
	patternStartReservedTx = "station {station:string} starts a transaction on connector" +
		" {connectorId:int} with idTag {idTag:string} and meterStart {meterStart:int}" +
		" for the reservation"

	idTagParent          = "FAMILY01"
	reservationLength    = 30 * time.Second
	reservationTolerance = time.Minute
)

// reservedStation returns the state of a station that received a ReserveNow
// CALL with the reservationId transactionIDPositive and the expiryDate
// reservationEnd.
func reservedStation(t *testing.T, station *mock.Station) *mock.State {
	t.Helper()

	station.QueueFrame([]any{
		msgTypeCall, newCSMSID(), actionReserveNowTest,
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

	return state
}

// requireOneCommand checks that the operator step sent one command of OCPP 1.6
// with want: the station, the action and the payload.
func requireOneCommand(t *testing.T, control *mock.Controller, want ...string) {
	t.Helper()

	want = append(want, "1.6")

	calls := control.Calls()
	if len(calls) != 1 || calls[0].Operation != "SendCommand" || !slices.Equal(calls[0].Args, want) {
		t.Errorf("control calls = %+v, want one SendCommand with %v", calls, want)
	}
}

// Test_operatorAsksReservation verifies the ReserveNow.req of the operator
// step (OCPP 1.6 section 6.37): expiryDate is the time of the clock plus the
// duration, and parentIdTag is there only when the step names one.
func Test_operatorAsksReservation(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		pattern string
		want    string
	}{
		{
			name:    "without parentIdTag",
			pattern: patternOperatorReserves,
			want: `{"connectorId":0,"expiryDate":"2024-01-01T12:00:30Z",` +
				`"idTag":"AABBCC","reservationId":7}`,
		},
		{
			name:    "with parentIdTag",
			pattern: patternOperatorReservesParent,
			want: `{"connectorId":0,"expiryDate":"2024-01-01T12:00:30Z",` +
				`"idTag":"AABBCC","parentIdTag":"FAMILY01","reservationId":7}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			state := newState(t, mock.NewMockStation())
			control := &mock.Controller{}
			state.SetControl(control)

			args := map[string]any{
				"connectorId":   0,
				"station":       stationHandle,
				"idTag":         idTagValue,
				"reservationId": reservationIDOne,
				"duration":      reservationLength,
			}
			if tc.pattern == patternOperatorReservesParent {
				args["parentIdTag"] = idTagParent
			}

			if err := runKeyword(t, state, tc.pattern, args); err != nil {
				t.Fatalf("operatorAsksReservation: %v", err)
			}

			requireOneCommand(t, control, stationHandle, actionReserveNowTest, tc.want)
		})
	}
}

// Test_operatorAsksReservation_invalidFields verifies that the step fails
// before it asks the CSMS anything when a field breaks section 6.37.
func Test_operatorAsksReservation_invalidFields(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		field string
		value any
	}{
		{name: "negative connectorId", field: "connectorId", value: -1},
		{name: "long idTag", field: "idTag", value: "ABCDEFGHIJKLMNOPQRSTU"},
		{name: "long parentIdTag", field: "parentIdTag", value: "ABCDEFGHIJKLMNOPQRSTU"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			state := newState(t, mock.NewMockStation())
			control := &mock.Controller{}
			state.SetControl(control)

			args := map[string]any{
				"connectorId":   connectorIDOne,
				"station":       stationHandle,
				"idTag":         idTagValue,
				"parentIdTag":   idTagParent,
				"reservationId": reservationIDOne,
				"duration":      reservationLength,
			}
			args[tc.field] = tc.value

			if err := runKeyword(t, state, patternOperatorReservesParent, args); err == nil {
				t.Error("operatorAsksReservation: want error, got nil")
			}

			if calls := control.Calls(); len(calls) != 0 {
				t.Errorf("control calls = %+v, want none", calls)
			}
		})
	}
}

// Test_csmsSendsReserveNowWithParent verifies the parentIdTag check.
func Test_csmsSendsReserveNowWithParent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		parent  string
		wantErr bool
	}{
		{name: "same parentIdTag", parent: idTagParent, wantErr: false},
		{name: "same parentIdTag in lower case", parent: "family01", wantErr: false},
		{name: "other parentIdTag", parent: idTagValue, wantErr: true},
		{name: "no parentIdTag", parent: "", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			payload := reserveNowPayload(connectorIDOne, idTagValue)
			if tc.parent != "" {
				payload["parentIdTag"] = tc.parent
			}

			station := mock.NewMockStation()
			station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionReserveNowTest, payload})

			err := runKeyword(t, newState(t, station), patternCSMSSendReserveNowParent, map[string]any{
				"connectorId": connectorIDOne,
				"idTag":       idTagValue,
				"parentIdTag": idTagParent,
				"station":     stationHandle,
				"timeout":     defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsReserveNowWithParent: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// recordingClock is a clock that records each Sleep and returns at once.
type recordingClock struct {
	now    time.Time
	sleeps []time.Duration
}

func (c *recordingClock) Now() time.Time { return c.now }

func (c *recordingClock) Sleep(_ context.Context, d time.Duration) error {
	c.sleeps = append(c.sleeps, d)

	return nil
}

func (c *recordingClock) After(time.Duration) <-chan time.Time {
	fired := make(chan time.Time, 1)
	fired <- c.now

	return fired
}

// Test_reservationExpires verifies that the keyword waits until expiryDate,
// and fails when expiryDate comes later than the step allows.
func Test_reservationExpires(t *testing.T) {
	t.Parallel()

	expiry := time.Date(testNowYear, 1, 1, testNowHour, 0, 30, 0, time.UTC) // reservationEnd

	for _, tc := range []struct {
		name       string
		before     time.Duration
		wantSleeps []time.Duration
		wantErr    bool
	}{
		{name: "in time", before: reservationLength, wantSleeps: []time.Duration{reservationLength}, wantErr: false},
		{name: "already past", before: -reservationLength, wantSleeps: nil, wantErr: false},
		{name: "too late", before: 2 * reservationTolerance, wantSleeps: nil, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			state := reservedStation(t, mock.NewMockStation())
			clk := &recordingClock{now: expiry, sleeps: nil}
			state.SetClock(clk)
			state.SetNow(expiry.Add(-tc.before))

			err := runKeyword(t, state, patternReservationExpires, map[string]any{
				"station": stationHandle,
				"timeout": reservationTolerance,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("reservationExpires: err = %v, wantErr %v", err, tc.wantErr)
			}

			if !slices.Equal(clk.sleeps, tc.wantSleeps) {
				t.Errorf("sleeps = %v, want %v", clk.sleeps, tc.wantSleeps)
			}
		})
	}
}

// Test_operatorCancelsReservation verifies that the operator step names the
// reservationId of the ReserveNow.req the station received.
func Test_operatorCancelsReservation(t *testing.T) {
	t.Parallel()

	state := reservedStation(t, mock.NewMockStation())
	control := &mock.Controller{}
	state.SetControl(control)

	err := runKeyword(t, state, patternOperatorCancelsReservation, map[string]any{"station": stationHandle})
	if err != nil {
		t.Fatalf("operatorCancelsReservation: %v", err)
	}

	requireOneCommand(t, control, stationHandle, actionCancelReservationTest, `{"reservationId":42}`)
}

// Test_csmsCancelsReservation verifies that the keyword checks the
// reservationId against the reservation of the station.
func Test_csmsCancelsReservation(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		reservationID int
		wantErr       bool
	}{
		{name: "same reservation", reservationID: transactionIDPositive, wantErr: false},
		{name: "other reservation", reservationID: reservationIDOther, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := reservedStation(t, station)

			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, actionCancelReservationTest,
				map[string]any{"reservationId": float64(tc.reservationID)},
			})

			err := runKeyword(t, state, patternCSMSCancelsReservation, map[string]any{
				"station": stationHandle,
				"timeout": defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsCancelsReservation: err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// Test_startReservedTransaction verifies that StartTransaction.req carries
// the reservationId of the reservation it ends (OCPP 1.6 section 4.8).
func Test_startReservedTransaction(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := reservedStation(t, station)

	err := runKeyword(t, state, patternStartReservedTx, map[string]any{
		"station":     stationHandle,
		"connectorId": connectorIDOne,
		"idTag":       idTagValue,
		"meterStart":  meterStartValue,
	})
	if err != nil {
		t.Fatalf("startReservedTransaction: %v", err)
	}

	payload := requireSentCallPayload(t, station, "startReservedTransaction", actionStartTransaction)
	if payload["reservationId"] != float64(transactionIDPositive) {
		t.Errorf("payload.reservationId: want %d, got %v", transactionIDPositive, payload["reservationId"])
	}
}

// Test_reservationKeywords_failWithoutReservation verifies that every
// keyword that uses the reservation fails when the station received none.
func Test_reservationKeywords_failWithoutReservation(t *testing.T) {
	t.Parallel()

	for _, pattern := range []string{
		patternReservationExpires,
		patternOperatorCancelsReservation,
		patternCSMSCancelsReservation,
		patternStartReservedTx,
	} {
		t.Run(pattern, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()

			err := runKeyword(t, newState(t, station), pattern, map[string]any{
				"station":     stationHandle,
				"timeout":     defaultTimeout,
				"connectorId": connectorIDOne,
				"idTag":       idTagValue,
				"meterStart":  meterStartValue,
			})
			if err == nil {
				t.Error("want error without a reservation, got nil")
			}

			if sent := station.SentFrames(); len(sent) != 0 {
				t.Errorf("sent frames = %v, want none", sent)
			}
		})
	}
}
