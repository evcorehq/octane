// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const sendStream = `station "CP01" sends NotifyPeriodicEventStream
	{"id": 1, "pending": 0, "basetime": "<now>", "data": [{"t": 0, "v": "230"}]}`

func newScript21() script {
	s := newScript()
	s.version = api.OCPP21

	return s
}

// A message without a response goes in a SEND, and no answer is expected.
func Test_stationSends_aSend(t *testing.T) {
	t.Parallel()

	s := newScript21()
	s.pass(t, sendStream)

	want := `[6,"octane-notifyperiodiceventstrea-1","NotifyPeriodicEventStream",` +
		`{"basetime":"2026-01-02T03:04:05Z","data":[{"t":0,"v":"230"}],"id":1,"pending":0}]`
	if got := s.sent(t); got != want {
		t.Errorf("sent %s, want %s", got, want)
	}

	s.fail(t, `the CSMS answers within 1 second`, "send one first")
}

// The CSMS refuses the answer of the station with a CALLRESULTERROR. It is not
// the message that the next step wants.
func Test_csmsSends_aCallResultError(t *testing.T) {
	t.Parallel()

	s := newScript21()
	s.csms(t, `[5,"c1","FormatViolation","",{}]`)
	s.fail(t, expectReset, "want a CALL of the CSMS, got a CALLRESULTERROR")
}

// Each version has its own messages.
func Test_messagesOfTheVersion(t *testing.T) {
	t.Parallel()

	const asksTariff = `the operator asks the CSMS to send GetTariffs {"evseId": 1} to station "CP01"`

	newScript21().pass(t, asksTariff)
	newScript().fail(t, asksTariff, `OCPP 2.0.1, "GetTariffs"`)
}
