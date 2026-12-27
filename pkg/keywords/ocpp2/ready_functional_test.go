// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"encoding/json"
	"slices"
	"testing"
)

const (
	readyLocalList  = `station "CP01" is ready to answer GetLocalListVersion {"versionNumber": 0}`
	callLocalList   = `[2,"c2","GetLocalListVersion",{}]`
	answerLocalList = `[3,"c2",{"versionNumber":0}]`
	quietStation    = `the CSMS sends nothing to station "CP01" for 10 milliseconds`
)

// A CSMS may ask for information at any moment. The station answers what it is
// ready to answer, and the step still gets the CALL that it waits for.
func Test_stationReadyToAnswer(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, readyLocalList)

	for range 2 {
		s.csms(t, callLocalList)
	}

	s.csms(t, callReset)
	s.pass(t, expectReset)

	if got := sentTexts(t, s); !slices.Equal(got, []string{answerLocalList, answerLocalList}) {
		t.Errorf("sent %v, want two answers", got)
	}

	s.pass(t, `station "CP01" answers Reset {"status": "Accepted"}`)
}

// A CALL that came before an answer gets its own answer later.
func Test_stationReadyToAnswer_keptCall(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, readyLocalList, sendHeartbeat)
	s.csms(t, callLocalList)
	s.csms(t, answerTime)
	s.pass(t, `the CSMS answers {"currentTime": "<any>"} within 1 second`, quietStation)

	if got := s.sent(t); got != answerLocalList {
		t.Errorf("sent %s, want %s", got, answerLocalList)
	}
}

// The station does not answer a CALL that is not valid, whatever answer it has.
func Test_stationReadyToAnswer_invalidCall(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, readyLocalList)
	s.csms(t, `[2,"c2","GetLocalListVersion",{"other":1}]`)
	s.csms(t, callReset)
	s.fail(t, expectReset, "not valid")
}

// The step decides first: it takes a CALL that it expects, and the station does
// not answer it by itself.
func Test_stationReadyToAnswer_expectedCall(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, `station "CP01" is ready to answer Reset {"status": "Rejected"}`)
	s.csms(t, `[2,"c1","Reset",{"type":"Immediate"}]`)
	s.csms(t, `[2,"c2","Reset",{"type":"OnIdle"}]`)
	s.pass(t, expectReset, `station "CP01" answers Reset {"status": "Accepted"}`)

	want := []string{`[3,"c1",{"status":"Rejected"}]`, `[3,"c2",{"status":"Accepted"}]`}
	if got := sentTexts(t, s); !slices.Equal(got, want) {
		t.Errorf("sent %v, want %v", got, want)
	}
}

// A CSMS sends some CALLs by itself, so every station answers them.
func Test_stationReadyToAnswer_usual(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ call, answer string }{
		{`"CostUpdated",{"totalCost":1.5,"transactionId":"tx"}`, `{}`},
		{`"GetBaseReport",{"requestId":1,"reportBase":"FullInventory"}`, `{"status":"Rejected"}`},
		{`"GetChargingProfiles",{"requestId":1,"chargingProfile":{}}`, `{"status":"NoProfiles"}`},
		{`"GetDisplayMessages",{"requestId":1}`, `{"status":"Unknown"}`},
	} {
		s := newScript()
		s.csms(t, `[2,"c0",`+test.call+`]`)
		s.csms(t, callReset)
		s.pass(t, expectReset)
		s.csms(t, `[2,"c3",`+test.call+`]`)
		s.pass(t, quietStation)

		want := []string{`[3,"c0",` + test.answer + `]`, `[3,"c3",` + test.answer + `]`}
		if got := sentTexts(t, s); !slices.Equal(got, want) {
			t.Errorf("sent %v, want %v", got, want)
		}
	}
}

// The station does not answer by itself what the step waits for.
func Test_stationReadyToAnswer_usualExpected(t *testing.T) {
	t.Parallel()

	const callReport = `[2,"c1","GetBaseReport",{"requestId":1,"reportBase":"FullInventory"}]`

	s := newScript()
	s.csms(t, callReport)
	s.pass(t, `the CSMS sends GetBaseReport to station "CP01" within 1 second`)
	s.csms(t, callReport)
	s.fail(t, `the CSMS sends GetBaseReport {"reportBase": "SummaryInventory"} to station "CP01" within 1 second`,
		"reportBase is FullInventory, want SummaryInventory")
}

func Test_stationReadyToAnswer_fails(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.fail(t, `station "CP01" is ready to answer Reset {"status": "Maybe"}`, "status")
	s.pass(t, readyLocalList)
	s.csms(t, `[2,"c1","ClearCache",{}]`)
	s.fail(t, expectReset, "the CSMS sent only: ClearCache")
	s.csms(t, `[2,"c1","ClearCache",{}]`)
	s.fail(t, quietStation, "want no message of the CSMS, got: CALL ClearCache")

	s.station.SetSendError(errDown)
	s.csms(t, callLocalList)
	s.fail(t, expectReset, "answer to GetLocalListVersion")
}

// sentTexts returns the messages of the station, in JSON.
func sentTexts(t *testing.T, s script) []string {
	t.Helper()

	frames := s.station.SentFrames()
	texts := make([]string, len(frames))

	for index, frame := range frames {
		text, err := json.Marshal(frame)
		if err != nil {
			t.Fatal(err)
		}

		texts[index] = string(text)
	}

	return texts
}
