// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/ocpp201"
	"github.com/evcorehq/octane/pkg/keywords/ocpp21"
	"github.com/evcorehq/octane/pkg/keywords/primitive"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// TestMain registers all keyword packages once before any test runs.
func TestMain(m *testing.M) {
	primitive.Register()
	lifecycle.Register()
	ocpp201.Register()
	ocpp21.Register()
	m.Run()
}

// quickClock is a clock whose Sleep takes no time. It adds up the durations.
type quickClock struct {
	clock.Clock

	slept time.Duration
}

func (c *quickClock) Sleep(ctx context.Context, duration time.Duration) error {
	c.slept += duration

	return ctx.Err()
}

// script runs steps of one story on a station whose CSMS is scripted.
type script struct {
	version api.OCPPVersion
	state   *mock.State
	station *mock.Station
	control *mock.Controller
}

func newScript() script {
	s := script{
		version: api.OCPP201,
		state:   mock.NewMockState(),
		station: mock.NewMockStation(),
		control: new(mock.Controller),
	}
	s.state.SetNow(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	s.state.SetClock(&quickClock{Clock: clock.Real()})
	s.state.SetControl(s.control)
	s.state.RegisterStation("CP01", s.station)

	return s
}

// step runs one step, as a story writes it.
func (s script) step(t *testing.T, text string) error {
	t.Helper()

	match, err := registry.Resolve(text, s.version)
	if err != nil {
		t.Fatalf("Resolve(%s): %v", text, err)
	}

	return match.Keyword.Func(context.Background(), s.state, match.Args)
}

// pass runs steps that must pass.
func (s script) pass(t *testing.T, steps ...string) {
	t.Helper()

	for _, text := range steps {
		if err := s.step(t, text); err != nil {
			t.Fatalf("%s: %v", text, err)
		}
	}
}

// fail runs a step that must fail with an error that contains want.
func (s script) fail(t *testing.T, text, want string) {
	t.Helper()

	err := s.step(t, text)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%s: error = %v, want it to contain %q", text, err, want)
	}
}

// csms queues a message of the CSMS, written in JSON.
func (s script) csms(t *testing.T, message string) {
	t.Helper()

	var frame []any

	// A number keeps its text, as on the wire.
	decoder := json.NewDecoder(strings.NewReader(message))
	decoder.UseNumber()

	if err := decoder.Decode(&frame); err != nil {
		t.Fatalf("message %s: %v", message, err)
	}

	s.station.QueueFrame(frame)
}

// sent returns the last message of the station, in JSON.
func (s script) sent(t *testing.T) string {
	t.Helper()

	frames := s.station.SentFrames()
	if len(frames) == 0 {
		t.Fatal("the station sent nothing")
	}

	text, err := json.Marshal(frames[len(frames)-1])
	if err != nil {
		t.Fatal(err)
	}

	return string(text)
}

var errDown = errors.New("connection down")
