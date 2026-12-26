// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/transport"
)

// errNoCSMSEndpoint is returned when state.CSMSBaseURL() is empty.
var errNoCSMSEndpoint = errors.New(
	"no CSMS endpoint configured; run with --csms-endpoint",
)

// connectingStationKey is the stash key used to pass the station handle
// from the connect step to the subsequent handshake assertion step.
const connectingStationKey = "lifecycle:connecting_station"

// connectToCSMS returns the keyword function, for stations of version, of:
//
//	station {station:string} connects to the CSMS
//
// It constructs the per-station WebSocket URL from state.CSMSBaseURL() and
// the station handle (e.g. "ws://localhost:9210/CP01"), dials with the
// subprotocol of version, registers the resulting station in the runtime
// under the given handle, and stashes the handle for the subsequent
// "the OCPP-J handshake completes" assertion step.
func connectToCSMS(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		handle := args.String("station")

		baseURL := state.CSMSBaseURL()
		if baseURL == "" {
			return fmt.Errorf(
				"lifecycle: station %q: %w",
				handle,
				errNoCSMSEndpoint,
			)
		}

		address := stationURL(baseURL, handle)

		sta, err := transport.Dial(ctx, address, transport.DialOptions{
			Subprotocols: []string{version.Subprotocol()},
		})
		if err != nil {
			return fmt.Errorf(
				"lifecycle: station %q: connect to CSMS at %s: %w",
				handle,
				address,
				err,
			)
		}

		state.RegisterStation(handle, sta)
		state.Stash(connectingStationKey, handle)
		state.Logf("station %q connected via OCPP-J to %s", handle, address)

		return nil
	}
}

// stationURL returns the address where the station connects to a CSMS (OCPP-J
// 1.6 section 3.1.1).
func stationURL(base, station string) string {
	return strings.TrimRight(base, "/") + "/" + station
}
