// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// The station gives the CSMS a second to read its answer, before it sends the
// message that belongs to it (ADR 0036).
func Test_stationSends_afterAnswer(t *testing.T) {
	t.Parallel()

	clk := &recordingClock{now: time.Time{}, sleeps: nil}
	state := newState(t, mock.NewMockStation())
	state.SetClock(clk)
	state.Stash("ocpp16:csms_call:"+stationHandle+":"+actionCancelReservationTest, csmsUniqueID)

	send := map[string]any{"station": stationHandle}
	if err := runKeyword(t, state, patternSendHeartbeat, send); err != nil {
		t.Fatal(err)
	}

	if len(clk.sleeps) != 0 {
		t.Errorf("the station waited %v without an answer before", clk.sleeps)
	}

	err := runKeyword(t, state, patternStationRespondsCancelReservation,
		map[string]any{"station": stationHandle, "status": statusAccepted})
	if err != nil {
		t.Fatal(err)
	}

	if err := runKeyword(t, state, patternSendHeartbeat, send); err != nil {
		t.Fatal(err)
	}

	if want := []time.Duration{time.Second}; !reflect.DeepEqual(clk.sleeps, want) {
		t.Errorf("the station waited %v after its answer, want %v", clk.sleeps, want)
	}
}
