// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// errStationNotRegistered is returned by stationIsRegistered when the
// station connection is not open.
var errStationNotRegistered = errors.New(
	"station connection is not open; run station_boot_accepted first",
)

func registerPreconditionKeywords() {
	for pattern, keyword := range map[string]api.Func{
		"the CSMS is reachable":                              csmsIsReachable,
		"station {station:string} is registered to the CSMS": stationIsRegistered,
		"Disconnect station {station:string}":                disconnectStation,
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: anyVersion,
			Func:        keyword,
		})
	}
}

// csmsIsReachable implements:
//
//	the CSMS is reachable
//
// It validates that a CSMS endpoint has been configured. No actual
// network probe is made — the check is that the URL is non-empty.
func csmsIsReachable(
	_ context.Context,
	state api.State,
	_ api.Args,
) error {
	if state.CSMSBaseURL() == "" {
		return errNoCSMSEndpoint
	}

	return nil
}

// stationIsRegistered implements:
//
//	station {station:string} is registered to the CSMS
//
// It checks that the station's WebSocket connection is currently open.
// Registration (a completed BootNotification exchange) is implied by
// the dependency chain — the story that declares this keyword in its
// Background must depend on station_boot_accepted.
func stationIsRegistered(
	_ context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")

	sv, err := state.Station(handle)
	if err != nil {
		return fmt.Errorf("lifecycle: station %q: %w", handle, err)
	}

	if !sv.IsOpen() {
		return fmt.Errorf(
			"lifecycle: station %q: %w",
			handle,
			errStationNotRegistered,
		)
	}

	return nil
}

// disconnectStation implements:
//
//	Disconnect station {station:string}
//
// It closes the station's WebSocket connection. Used in Teardown sections
// to release the connection after each scenario completes.
func disconnectStation(
	_ context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")

	sv, err := state.Station(station)
	if err != nil {
		return fmt.Errorf("lifecycle: station %q: not connected: %w", station, err)
	}

	if err := sv.Close(); err != nil {
		return fmt.Errorf("lifecycle: station %q: close: %w", station, err)
	}

	state.Logf("station %q disconnected", station)

	return nil
}
