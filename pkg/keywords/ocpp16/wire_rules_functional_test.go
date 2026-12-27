// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// The confirmations of BootNotification and Heartbeat contain the current time of
// the Central System, because the station sets its clock with it (OCPP 1.6 sections
// 4.2 and 4.6). The clock of the test is at 12:00:00.
func Test_currentTime_isNow(t *testing.T) {
	t.Parallel()

	for currentTime, want := range map[string]string{
		"2024-01-01T11:55:00Z":      "",
		"2024-01-01T13:05:00+01:00": "",
		"2024-01-01T11:54:59Z":      "5m0s",
		"2024-01-01T12:05:01Z":      "5m0s",
		"2001-01-01T00:00:00Z":      "5m0s",
	} {
		station := mock.NewMockStation()
		state := newState(t, station)
		boot := bootConfPayload(float64(heartbeatIntervalInRange))
		boot["currentTime"] = currentTime

		if err := bootConf(t, state, station, boot); err != nil {
			t.Fatal(err)
		}

		checkCurrentTime(t, runKeyword(t, state, patternCurrentTime, map[string]any{}), currentTime, want)

		station = mock.NewMockStation()
		state = newState(t, station)

		if err := heartbeatConf(t, state, station, map[string]any{"currentTime": currentTime}); err != nil {
			t.Fatal(err)
		}

		checkCurrentTime(t, runKeyword(t, state, patternHBCurrentTime, map[string]any{}), currentTime, want)
	}
}

func checkCurrentTime(t *testing.T, err error, currentTime, want string) {
	t.Helper()

	if (err != nil) != (want != "") || !strings.Contains(fmt.Sprint(err), want) {
		t.Errorf("%s: error %v, want %q", currentTime, err, want)
	}
}

// MeterValues names the transaction that runs (OCPP 1.6 section 4.7). Connector 0
// is the main meter, which has none.
func Test_sendMeterValues_transactionID(t *testing.T) {
	t.Parallel()

	for connector, want := range map[int]any{0: nil, 1: float64(-2)} {
		station := mock.NewMockStation()
		state := newState(t, station)
		state.Stash("ocpp16:transaction_id:"+stationHandle, -2)

		err := runKeyword(t, state, patternSendMeterValues, map[string]any{
			"station": stationHandle, "connectorId": connector, "value": sampledValue,
		})
		if err != nil {
			t.Fatal(err)
		}

		payload := requireSentCallPayload(t, station, "sendMeterValues", actionMeterValues)
		if got := payload["transactionId"]; got != want {
			t.Errorf("connector %d: transactionId = %v, want %v", connector, got, want)
		}
	}
}

// After its answer the station has no CALL open. So each CALLRESULT and CALLERROR
// of the CSMS has a wrong message id (OCPP-J 1.6 section 4.1.4), but a CALLERROR
// with the id of the answer says that the CSMS refused it.
func Test_csmsAcceptsAnswer_noOtherAnswer(t *testing.T) {
	t.Parallel()

	for _, frame := range [][]any{
		{msgTypeCallResult, csmsUniqueID, map[string]any{}},
		{msgTypeCallErrorTest, "-1", "ProtocolError", "", map[string]any{}},
	} {
		station := mock.NewMockStation()
		state := reserveNowResponded(t, station)

		station.QueueFrame(frame)

		err := runKeyword(t, state, patternCSMSAcceptsReserveNow, map[string]any{"timeout": defaultTimeout})
		if got := api.BrokenRequirements(err); !slices.Equal(got, []string{"OCPP-J 1.6 section 4.1.4"}) {
			t.Errorf("%v: requirements %v (%v), want section 4.1.4", frame, got, err)
		}
	}
}
