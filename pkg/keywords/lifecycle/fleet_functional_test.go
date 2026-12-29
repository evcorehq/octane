// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const patternFleet = "a fleet of {count:int} stations charges at the CSMS"

var errRefused = errors.New("a fleet runs")

func twoStations() map[string]any { return map[string]any{"count": 2} }

// fleetState returns a state with a clock that does not wait.
func fleetState(server *mock.Fleet) *mock.State {
	state := mock.NewMockState()
	state.SetClock(clock.Real())
	state.SetFleet(server)

	return state
}

// The step tells the CSMS about each station, and waits until each has a
// transaction.
func Test_lifecycle_fleetCharges(t *testing.T) {
	t.Parallel()

	server := &mock.Fleet{Statuses: []api.FleetStatus{{Transactions: 1}, {Transactions: 2}}}
	operator := &mock.Controller{}
	state := fleetState(server)
	state.SetControl(operator)

	// The stations of a fleet have no credentials, whatever the default is.
	state.SetSecurity(api.Security{StationPassword: stationPassword, DefaultProfile: api.SecurityProfileBasicAuth})

	if err := run(t, state, patternFleet, twoStations()); err != nil {
		t.Fatal(err)
	}

	if got := server.Started(); !slices.Equal(got, []int{2}) {
		t.Errorf("fleets of %v stations, want one of 2", got)
	}

	calls := operator.Calls()
	operations := make([]string, len(calls))

	for index, call := range calls {
		operations[index] = call.Operation + " " + call.Args[0]

		if call.Operation == "RegisterStation" && call.Args[2] != "0" {
			t.Errorf("%s has security profile %s, want 0", call.Args[0], call.Args[2])
		}
	}

	want := []string{
		"RegisterStation FLEET1", "ProvisionIDToken TOKEN1",
		"RegisterStation FLEET2", "ProvisionIDToken TOKEN2",
	}
	if !slices.Equal(operations, want) {
		t.Errorf("operator steps %v, want %v", operations, want)
	}

	if got, err := server.StopFleet(t.Context()); err != nil || got.Transactions != 2 {
		t.Errorf("%d looks at the fleet, %v; want 2", got.Transactions, err)
	}
}

func Test_lifecycle_fleetCharges_errors(t *testing.T) {
	t.Parallel()

	stopped := &mock.Fleet{Statuses: []api.FleetStatus{{Down: 1, Reason: "FLEET1: no boot"}}}

	if err := run(t, fleetState(stopped), patternFleet, twoStations()); err == nil {
		t.Error("a station stopped: no error")
	}

	refused := &mock.Fleet{Err: errRefused}

	err := run(t, fleetState(refused), patternFleet, twoStations())
	if !errors.Is(err, errRefused) || !errors.Is(err, api.ErrSetup) {
		t.Errorf("a refused start: %v", err)
	}
}

// Without a fleet server the story is skipped.
func Test_lifecycle_fleetCharges_noServer(t *testing.T) {
	t.Parallel()

	err := run(t, mock.NewMockState(), patternFleet, twoStations())
	if !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("got %v, want ErrNotSupported", err)
	}
}

// onlyTokens is an adapter that cannot register a station, as one before a
// CSMS that takes every station.
type onlyTokens struct{ *mock.Controller }

func (onlyTokens) RegisterStation(context.Context, string, api.StationRegistration) error {
	return api.ErrNotSupported
}

func Test_lifecycle_fleetCharges_unknownStations(t *testing.T) {
	t.Parallel()

	state := fleetState(&mock.Fleet{Statuses: []api.FleetStatus{{Transactions: 2}}})
	state.SetControl(onlyTokens{Controller: &mock.Controller{}})

	if err := run(t, state, patternFleet, twoStations()); err != nil {
		t.Error(err)
	}
}
