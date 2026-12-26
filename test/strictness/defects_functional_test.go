// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package strictness_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/runner"
)

// The two stories take the number of the story, which names its station too, and
// the second one takes the tag of the version before it.
const (
	storyBoot16 = `Meta
    Name:      Boot and heartbeat
    Id:        heartbeat_%[1]d
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: The station boots and sends a heartbeat
    Given the operator has registered station "CP%[1]d"
    When  station "CP%[1]d" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    When  station "CP%[1]d" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 5 seconds
    When  station "CP%[1]d" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 1 seconds
`

	storyBoot2 = `Meta
    Name:      Boot and heartbeat
    Id:        heartbeat_%[1]d
    Tags:      %[2]s, helper
    Stations:  1
    Timeout:   10s

Scenario: The station boots and sends a heartbeat
    Given the operator has registered station "CP%[1]d"
    When  station "CP%[1]d" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    When  station "CP%[1]d" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted"} within 5 seconds
    When  station "CP%[1]d" sends Heartbeat
    Then  the CSMS answers within 1 seconds
`
)

// defect is one way to answer a Heartbeat.
type defect struct {
	name   string
	answer func(got call) []message
}

// defects lists answers to a Heartbeat that break OCPP-J or the schema of the
// message in every OCPP version.
func defects() []defect {
	heartbeat := func() string { return `{"currentTime":"` + now() + `"}` }

	return []defect{
		{"no answer", func(call) []message { return nil }},
		{"no JSON", func(call) []message { return text(`Heartbeat accepted`) }},
		{
			"JSON cut in the middle",
			func(got call) []message { return text(`[3,` + got.uniqueID + `,{"currentTime":"`) },
		},
		{"text after the message", func(got call) []message {
			return text(`[3,` + got.uniqueID + `,` + heartbeat() + `]]`)
		}},
		{"no array", func(got call) []message { return text(heartbeat()) }},
		{"empty array", func(call) []message { return text(`[]`) }},
		{"binary message", func(got call) []message {
			return []message{{websocket.MessageBinary, `[3,` + got.uniqueID + `,` + heartbeat() + `]`}}
		}},
		{"message id of no CALL", func(call) []message { return text(`[3,"other",` + heartbeat() + `]`) }},
		{"message id is a number", func(call) []message { return text(`[3,1,` + heartbeat() + `]`) }},
		{"message id in capitals", func(got call) []message {
			return result(call{uniqueID: strings.ToUpper(got.uniqueID)}, heartbeat())
		}},
		{"message type is a text", func(got call) []message {
			return text(`["3",` + got.uniqueID + `,` + heartbeat() + `]`)
		}},
		{
			"message type unknown",
			func(got call) []message { return text(`[9,` + got.uniqueID + `,` + heartbeat() + `]`) },
		},
		{"CALL as the answer", func(got call) []message {
			return text(`[2,` + got.uniqueID + `,"Heartbeat",` + heartbeat() + `]`)
		}},
		{"no payload", func(got call) []message { return text(`[3,` + got.uniqueID + `]`) }},
		{"payload is a list", func(got call) []message { return result(got, `[`+heartbeat()+`]`) }},
		{"payload is a text", func(got call) []message { return result(got, `"ok"`) }},
		{"payload is null", func(got call) []message { return result(got, `null`) }},
		{
			"one element too many",
			func(got call) []message { return text(`[3,` + got.uniqueID + `,` + heartbeat() + `,{}]`) },
		},
		{"CALLERROR", func(got call) []message { return text(`[4,` + got.uniqueID + `,"InternalError","",{}]`) }},
		{"required field missing", func(got call) []message { return result(got, `{}`) }},
		{"required field null", func(got call) []message { return result(got, `{"currentTime":null}`) }},
		{"required field empty", func(got call) []message { return result(got, `{"currentTime":""}`) }},
		{"field name in other case", func(got call) []message { return result(got, `{"CurrentTime":"`+now()+`"}`) }},
		{"field of a wrong type", func(got call) []message { return result(got, `{"currentTime":1766750000}`) }},
		{"no dateTime", func(got call) []message { return result(got, `{"currentTime":"today"}`) }},
		{
			"dateTime with no such day",
			func(got call) []message { return result(got, `{"currentTime":"2026-02-30T00:00:00Z"}`) },
		},
		{"field that the schema does not have", func(got call) []message {
			return result(got, `{"currentTime":"`+now()+`","extra":1}`)
		}},
	}
}

// strays lists messages that break OCPP-J, each before the right answer. The
// right answer must not hide them.
func strays() []defect {
	before := func(name string, kind websocket.MessageType, content string) defect {
		return defect{name + " before the answer", func(got call) []message {
			return append([]message{{kind, content}}, rightAnswer(got)...)
		}}
	}

	return []defect{
		before("no JSON", websocket.MessageText, `Heartbeat accepted`),
		before("JSON cut in the middle", websocket.MessageText, `[3,"1",{"currentTime":"`),
		before("JSON object", websocket.MessageText, `{"currentTime":"2026-01-01T00:00:00Z"}`),
		before("JSON null", websocket.MessageText, `null`),
		before("empty message", websocket.MessageText, ``),
		before("text after the array", websocket.MessageText, `[3,"1",{}]]`),
		before("binary message", websocket.MessageBinary, `[3,"1",{}]`),
		before("answer to no CALL", websocket.MessageText, `[3,"other",{}]`),
	}
}

func rightAnswer(got call) []message {
	return result(got, `{"currentTime":"`+now()+`"}`)
}

// TestDefectsFailTheStory proves that a story sees each defect of a CSMS, in
// each OCPP version, and passes without a defect.
func TestDefectsFailTheStory(t *testing.T) {
	t.Parallel()

	// The first story has no defect: it proves that the others fail because
	// of theirs.
	cases := slices.Concat([]defect{{"no defect", rightAnswer}}, defects(), strays())

	for version, write := range bootStories() {
		t.Run(version, func(t *testing.T) {
			t.Parallel()

			for number, got := range runCases(t, write, cases) {
				want, failure := runner.StatusFailed, runner.FailureWire
				if number == 0 {
					want, failure = runner.StatusPassed, ""
				}

				if got.Status != want || got.Failure != failure {
					t.Errorf("%s: status %v, failure %q; want %v, %q: %v",
						cases[number].name, got.Status, got.Failure, want, failure, got.Findings)
				}
			}
		})
	}
}
