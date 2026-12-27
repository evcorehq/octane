// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner

import (
	"context"
	"errors"
	"testing"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// fakeStation records whether Close was called.
type fakeStation struct {
	closed bool
}

func (*fakeStation) Send(context.Context, []any) error { return nil }

func (*fakeStation) Expect(context.Context) ([]any, error) { return nil, nil }

func (*fakeStation) SendText(context.Context, []byte) error { return nil }

func (*fakeStation) ExpectText(context.Context) ([]byte, error) { return nil, nil }

func (f *fakeStation) Close() error {
	f.closed = true

	return nil
}

func (f *fakeStation) IsOpen() bool { return !f.closed }

func TestCloseStations_ClosesAndForgetsEveryStation(t *testing.T) {
	t.Parallel()

	state := newRunnerState(clock.Real(), "ws://localhost:9210", nil, api.Security{}, nil)
	replaced := &fakeStation{closed: false}
	first := &fakeStation{closed: false}
	second := &fakeStation{closed: false}

	state.RegisterStation("CP01", replaced)
	state.RegisterStation("CP01", first)
	state.RegisterStation("CP02", second)

	if got := state.closeStations(); got != 2 {
		t.Errorf("closeStations: closed %d stations, want 2", got)
	}

	if !replaced.closed {
		t.Error("the first connection of CP01 is still open")
	}

	if !first.closed || !second.closed {
		t.Errorf("closed: CP01=%t CP02=%t, want both true", first.closed, second.closed)
	}

	_, err := state.Station("CP01")
	if !errors.Is(err, errStationNotRegistered) {
		t.Errorf("Station(CP01) after closeStations: want errStationNotRegistered, got %v", err)
	}
}
