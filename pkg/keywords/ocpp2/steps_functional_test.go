// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	sendHeartbeat = `station "CP01" sends Heartbeat`
	answerTime    = `[3,"octane-heartbeat-hegozy2b7k-1",{"currentTime":"2026-01-02T03:04:05Z"}]`
	expectReset   = `the CSMS sends Reset {"type": "OnIdle"} to station "CP01" within 1 second`
	callReset     = `[2,"c1","Reset",{"type":"OnIdle"}]`
)

// A station sends a CALL with the payload of the story, and the CSMS answers
// it.
func Test_stationSends_andCSMSAnswers(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, `station "CP01" sends StatusNotification
		{"timestamp": "<now-5s>", "connectorStatus": "Available", "evseId": 1, "connectorId": 2}`)

	want := `[2,"octane-statusnotific-hegozy2b7k-1","StatusNotification",` +
		`{"connectorId":2,"connectorStatus":"Available","evseId":1,"timestamp":"2026-01-02T03:04:00Z"}]`
	if got := s.sent(t); got != want {
		t.Errorf("sent %s, want %s", got, want)
	}

	s.csms(t, `[3,"octane-statusnotific-hegozy2b7k-1",{}]`)
	s.pass(t, `the CSMS answers within 1 second`)
	s.fail(t, `the CSMS answers within 1 second`, "send one first")
}

// What a story says must be a message of OCPP 2.0.1.
func Test_stationSends_refuses(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]string{
		`station "CP01" sends StartTransaction`:                              "no such message",
		`station "CP01" sends Authorize {"idToken": {"idToken": "A"}}`:       "type",
		`station "CP01" sends Authorize {"idToken": "<any>"}`:                "only an expected payload",
		`station "CP01" sends Authorize {"idToken": [{"idToken": "<a|b>"}]}`: "only an expected payload",
		`station "CP01" sends Heartbeat []`:                                  "JSON object",
		`station "CP01" sends Heartbeat null`:                                "JSON object",
		`station "CP01" sends Heartbeat {}{}`:                                "JSON object",
		`station "CP01" answers Reset {"status": "Accepted"}`:                "expect one first",
		`the operator asks the CSMS to send Reboot to station "CP01"`:        "no such message",
		`the operator asks the CSMS to send Reset to station "CP01"`:         "type",
		`the operator asks the CSMS to send Reset [1] to station "CP01"`:     "JSON object",
		`the CSMS answers with error "SecurityError" within 1 second`:        "send one first",
	} {
		newScript().fail(t, text, want)
	}
}

// The answers that fail the step.
func Test_csmsAnswers_fails(t *testing.T) {
	t.Parallel()

	const anyAnswer, anyError = `the CSMS answers within 1 second`, `the CSMS answers with error "SecurityError" within 1 second`

	for name, test := range map[string]struct{ message, step, want string }{
		"other id":     {`[3,"x",{"currentTime":"2026-01-02T03:04:05Z"}]`, anyAnswer, "another message id"},
		"bad payload":  {`[3,"octane-heartbeat-hegozy2b7k-1",{}]`, anyAnswer, "currentTime"},
		"error":        {`[4,"octane-heartbeat-hegozy2b7k-1","InternalError","broken",{}]`, anyAnswer, "InternalError: broken"},
		"other error":  {`[4,"octane-heartbeat-hegozy2b7k-1","InternalError","",{}]`, anyError, "want SecurityError"},
		"no error":     {answerTime, anyError, "want a CALLERROR"},
		"no message":   {`[9,"octane-heartbeat-hegozy2b7k-1"]`, anyAnswer, "parse"},
		"wrong value":  {answerTime, `the CSMS answers {"currentTime": "x"} within 1 second`, "currentTime is"},
		"no object":    {answerTime, `the CSMS answers [] within 1 second`, "JSON object"},
		"no such word": {answerTime, `the CSMS answers {"interval": 1} within 1 second`, "interval is missing"},
	} {
		s := newScript()
		s.pass(t, sendHeartbeat)
		s.csms(t, test.message)
		t.Log(name)
		s.fail(t, test.step, test.want)
	}
}

func Test_csmsAnswersWithError(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, sendHeartbeat)
	s.csms(t, `[4,"octane-heartbeat-hegozy2b7k-1","SecurityError","",{}]`)
	s.pass(t, `the CSMS answers with error "SecurityError" within 1 second`)
}

// The operator asks for a message, the CSMS sends it, and the station answers.
func Test_csmsSends_andStationAnswers(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, `the operator asks the CSMS to send Reset {"type": "OnIdle"} to station "CP01"`)

	want := []string{"CP01", "Reset", `{"type":"OnIdle"}`, "2.0.1"}
	if calls := s.control.Calls(); len(calls) != 1 || !slices.Equal(calls[0].Args, want) {
		t.Errorf("control calls = %v, want one with %v", calls, want)
	}

	s.csms(t, callReset)
	s.pass(t, expectReset, `station "CP01" answers Reset {"status": "Accepted"}`)

	if got := s.sent(t); got != `[3,"c1",{"status":"Accepted"}]` {
		t.Errorf("sent %s", got)
	}

	s.csms(t, callReset)
	s.pass(t, `the CSMS sends Reset to station "CP01" within 1 second`)
	s.fail(t, `station "CP01" answers Reset {"status": "Maybe"}`, "status")
}

// A CSMS may send its own CALLs before it answers. The story reads them later,
// in the same order.
func Test_csmsAnswers_keepsEarlierCalls(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, sendHeartbeat)
	s.csms(t, callReset)
	s.csms(t, `[2,"c2","GetLocalListVersion",{}]`)
	s.csms(t, answerTime)
	s.pass(t,
		`the CSMS answers {"currentTime": "<any>"} within 1 second`,
		expectReset,
		`the CSMS sends GetLocalListVersion to station "CP01" within 1 second`,
	)
}

// A CALL belongs to the connection on which it came.
func Test_csmsSends_afterNewConnection(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, sendHeartbeat)
	s.csms(t, callReset)
	s.csms(t, answerTime)
	s.pass(t, `the CSMS answers within 1 second`)

	s.state.RegisterStation("CP01", mock.NewMockStation())
	s.fail(t, expectReset, "Reset")
}

// A mistake in the story breaks no requirement of the CSMS.
func Test_storyMistakes_areSetup(t *testing.T) {
	t.Parallel()

	for name, step := range map[string]string{
		"no JSON":                `the CSMS sends Reset {"type": } to station "CP01" within 1 second`,
		"a time to expect":       `the CSMS sends Reset {"type": "<now+60s>"} to station "CP01" within 1 second`,
		"an end inside a list":   `the CSMS sends Reset {"type": ["<none>", "x"]} to station "CP01" within 1 second`,
		"an invalid message":     `station "CP01" sends Heartbeat {"other": 1}`,
		"an invalid answer":      `station "CP01" is ready to answer Reset {"status": "Maybe"}`,
		"an invalid operation":   `the operator asks the CSMS to send Reset {"type": "Now"} to station "CP01"`,
		"an answer to a SEND":    `station "CP01" is ready to answer NotifyPeriodicEventStream {"id": 1}`,
		"an unknown message":     `station "CP01" sends Reboot`,
		"an unknown command":     `the CSMS sends Reboot to station "CP01" within 1 second`,
		"an unknown operation":   `the operator asks the CSMS to send Reboot to station "CP01"`,
		"an upload to nowhere":   `station "CP01" uploads a file to "ftp://x" and gets HTTP status 200`,
		"an expected location":   `station "CP01" uploads a file to "<any>" and gets HTTP status 200`,
		"an expectation to send": `station "CP01" sends Authorize {"idToken": {"idToken": "<any>", "type": "Central"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := newScript21()
			s.csms(t, callReset)

			if err := s.step(t, step); !errors.Is(err, api.ErrSetup) {
				t.Errorf("error %v, want ErrSetup", err)
			}
		})
	}
}

func Test_csmsSends_fails(t *testing.T) {
	t.Parallel()

	for message, want := range map[string]string{
		`[2,"c1","ClearCache",{}]`:              "the CSMS sent only: ClearCache",
		`[2,"c1","Reset",{"type":"Immediate"}]`: "type is Immediate, want OnIdle",
		`[2,"c1","Reset",{"type":"Now"}]`:       "type",
		`[3,"c1",{}]`:                           "want a CALL of the CSMS",
	} {
		s := newScript()
		s.csms(t, message)
		s.fail(t, expectReset, want)
	}

	s := newScript()
	s.csms(t, `[2,"c1","Reboot",{}]`)
	s.fail(t, `the CSMS sends Reboot to station "CP01" within 1 second`, "no such message")
}

// A CALL that breaks OCPP fails the step that waits for an answer: perhaps no
// later step reads the CALL.
func Test_csmsAnswers_afterAWrongCall(t *testing.T) {
	t.Parallel()

	for call, want := range map[string]string{
		`"Reset",{"type":"Nonsense"}`: "Part 4 section 4.1.7",
		`"Heartbeat",{}`:              "Part 4 section 4.1.7",
		`"Reboot",{}`:                 "Part 4 section 4.1.7",
	} {
		s := newScript()
		s.pass(t, sendHeartbeat)
		s.csms(t, `[2,"c1",`+call+`]`)
		s.csms(t, answerTime)

		var broken *api.RequirementError

		err := s.step(t, `the CSMS answers within 1 second`)
		if !errors.As(err, &broken) || broken.Requirement != want {
			t.Errorf("%s: error %v, want a breach of %s", call, err, want)
		}
	}
}

// A message id stands for one message, on each connection of the station. The CSMS
// may send that message again.
func Test_csmsSends_repeatedMessageID(t *testing.T) {
	t.Parallel()

	const answer = `station "CP01" answers Reset {"status": "Accepted"}`

	s := newScript()
	s.csms(t, callReset)
	s.pass(t, expectReset, answer)

	again := mock.NewMockStation()
	s.state.RegisterStation("CP01", again)
	s.station = again
	s.csms(t, callReset)
	s.pass(t, expectReset, answer)

	s.csms(t, strings.Replace(callReset, "OnIdle", "Immediate", 1))
	s.fail(t, expectReset, "used the message id for another message")
}

// Two runs of a story give a message two ids (Part 4, section 4.1.4).
func Test_stationSends_newMessageIDs(t *testing.T) {
	t.Parallel()

	first, second := newScript(), newScript()
	second.state.SetNow(second.state.Now().Add(time.Second))

	first.pass(t, sendHeartbeat)
	second.pass(t, sendHeartbeat)

	if first.sent(t) == second.sent(t) {
		t.Errorf("both runs sent %s", first.sent(t))
	}
}

// The error about a list of the CSMS holds no password.
func Test_csmsSends_hidesCredentials(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.csms(t, `[2,"c1","SetVariables",{"setVariableData":[{"attributeValue":"Chosen_Secret1",`+
		`"component":{"name":"SecurityCtrlr"},"variable":{"name":"BasicAuthPassword"}}]}]`)

	err := s.step(t, `the CSMS sends SetVariables {"setVariableData": [{"attributeValue": "300"}]}`+
		` to station "CP01" within 1 second`)
	if err == nil || strings.Contains(err.Error(), "Chosen_Secret1") {
		t.Errorf("error %v, want one without the password", err)
	}
}

// A connection that fails, or none at all, fails the step.
func Test_steps_connectionFails(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, sendHeartbeat)
	s.station.SetSendError(errDown)
	s.station.SetExpectError(errDown)
	s.fail(t, sendHeartbeat, errDown.Error())
	s.fail(t, expectReset, errDown.Error())
	s.fail(t, `the CSMS answers within 1 second`, errDown.Error())

	s = newScript()
	s.pass(t, sendHeartbeat)
	s.station.SetExpectError(errDown)
	s.fail(t, `the CSMS answers with error "SecurityError" within 1 second`, errDown.Error())
}

// An operator action that the adapter cannot do skips the story.
func Test_operatorAsks_notSupported(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.state.SetControl(&mock.Controller{Err: api.ErrNotSupported})

	err := s.step(t, `the operator asks the CSMS to send ClearCache to station "CP01"`)
	if !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("error = %v, want %v", err, api.ErrNotSupported)
	}
}
