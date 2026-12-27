// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const askReset = `the operator asks the CSMS to send Reset {"type": "OnIdle"} to station "CP01"`

var errBusy = errors.New("a CALL to this station has no answer")

// busyCSMS refuses each command until the station has answered a CALL.
type busyCSMS struct {
	mock.Controller

	station *mock.Station
	// question is the CALL that the CSMS sends at its first refusal.
	question []any
	// refused counts the refusals.
	refused int
}

func (c *busyCSMS) SendCommand(_ context.Context, _, _ string, _ json.RawMessage) error {
	if len(c.station.SentFrames()) > 0 {
		return nil
	}

	if c.refused == 0 && c.question != nil {
		c.station.QueueFrame(c.question)
	}

	c.refused++

	return errBusy
}

// A CSMS sends no command while its own CALL has no answer (Part 4, section
// 4.1.1). So the station answers before the operator asks, and the operator asks
// again when that CALL came at the same time.
func Test_operatorAsks_afterTheCallsOfTheCSMS(t *testing.T) {
	t.Parallel()

	question := []any{2, "own", "GetLocalListVersion", map[string]any{}}

	// The CALL came before the answer to a Heartbeat.
	s := newScript()
	s.pass(t, sendHeartbeat)
	s.station.QueueFrame(question)
	s.csms(t, answerTime)
	s.pass(t, `the CSMS answers within 1 second`, askReset)

	if got, want := s.sent(t), `[3,"own",{"versionNumber":0}]`; !sameJSON(t, got, want) {
		t.Errorf("sent %s, want %s", got, want)
	}

	// The CALL comes while the operator asks.
	s = newScript()
	busy := &busyCSMS{station: s.station, question: question}
	s.state.SetControl(busy)
	s.pass(t, askReset)

	if busy.refused != 1 {
		t.Errorf("%d refusals, want 1", busy.refused)
	}

	// A CSMS that refuses for another reason keeps doing so.
	s = newScript()
	busy = &busyCSMS{station: s.station}
	s.state.SetControl(busy)

	if err := s.step(t, askReset); !errors.Is(err, errBusy) || busy.refused != 3 {
		t.Errorf("error %v after %d refusals, want 3 refusals", err, busy.refused)
	}
}

// The station keeps the CALLs that an operator asked for, in this step or in an
// earlier one, for the steps that expect them.
func Test_operatorAsks_keepsTheCallsThatItAskedFor(t *testing.T) {
	t.Parallel()

	const clearCache = `the CSMS sends ClearCache to station "CP01" within 1 second`

	s := newScript()
	s.csms(t, `[2,"c0","ClearCache",{}]`)
	s.pass(t, `the operator asks the CSMS to send ClearCache to station "CP01"`)
	s.csms(t, callReset)
	s.pass(t, askReset)

	if sent := s.station.SentFrames(); len(sent) != 0 {
		t.Errorf("sent %v, want nothing", sent)
	}

	s.pass(t, clearCache, expectReset, `station "CP01" answers Reset {"status": "Accepted"}`)

	// After the step that expects it, the operator did not ask for another one.
	s.csms(t, `[2,"c3","ClearCache",{}]`)
	s.pass(t, sendHeartbeat)
	s.answer(t, `{"currentTime":"2026-01-02T03:04:05Z"}`)
	s.pass(t, `the CSMS answers within 1 second`, askReset)

	if got := s.sent(t); !sameJSON(t, got, `[3,"c3",{"status":"Rejected"}]`) {
		t.Errorf("sent %s, want the answer to ClearCache", got)
	}
}

// A message that breaks OCPP fails the operator step too: no later step sees it.
func Test_operatorAsks_wrongMessage(t *testing.T) {
	t.Parallel()

	for message, want := range map[string]string{
		`[2,"c1","Heartbeat",{}]`: "Part 4 section 4.1.7",
		`[3,"c1",{}]`:             "Part 4 section 4.1.4",
	} {
		s := newScript()
		s.csms(t, message)

		err := errors.Join(s.step(t, askReset), s.step(t, expectReset))
		if got := api.BrokenRequirements(err); !slices.Equal(got, []string{want}) {
			t.Errorf("%s: requirements %v (%v), want %s", message, got, err, want)
		}
	}
}

// While a CALL of the station waits for its answer, the station leaves the answer
// for the step that expects it. A closed connection is for a later step too.
func Test_operatorAsks_doesNotRead(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, sendHeartbeat)
	s.csms(t, answerTime)
	s.pass(t, askReset, `the CSMS answers within 1 second`)

	s = newScript()
	s.station.SetExpectError(errDown)

	if err := s.station.Close(); err != nil {
		t.Fatal(err)
	}

	s.pass(t, askReset)

	if err := s.step(t, expectReset); err == nil || !strings.Contains(err.Error(), errDown.Error()) {
		t.Errorf("error %v, want %v", err, errDown)
	}
}
