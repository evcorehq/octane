// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/transport"
)

// errNoCSMSEndpoint is returned when state.CSMSBaseURL() is empty.
var errNoCSMSEndpoint = fmt.Errorf(
	"%w: no CSMS endpoint configured; run with --csms-endpoint", api.ErrSetup,
)

// connectingStationKey is the stash key used to pass the station handle
// from the connect step to the subsequent handshake assertion step.
const connectingStationKey = "lifecycle:connecting_station"

// openedConnection is what the connect step keeps for the handshake step.
type openedConnection struct {
	station string
	// took is how long the opening handshake took.
	took time.Duration
}

// connectToCSMS returns the keyword function, for stations of version, of:
//
//	station {station:string} connects to the CSMS
//
// It constructs the per-station WebSocket URL from state.CSMSBaseURL() and
// the station handle (e.g. "ws://localhost:9210/CP01"), dials with the
// subprotocol of version and the default security profile of the run (ADR 0048),
// registers the resulting station in the runtime
// under the given handle, and stashes the handle and the time that it took for the
// "the OCPP-J handshake completes" assertion step.
func connectToCSMS(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		handle := args.String("station")

		address, options, err := defaultDial(state, version, handle)
		if err != nil {
			return fmt.Errorf("lifecycle: station %q: %w", handle, err)
		}

		start := state.Now()

		sta, err := transport.Dial(ctx, address, options)
		if err != nil {
			return fmt.Errorf(
				"lifecycle: station %q: connect to CSMS at %s: %w",
				handle,
				address,
				explainRefusal(state, err),
			)
		}

		state.RegisterStation(handle, sta)
		state.Stash(connectingStationKey, openedConnection{station: handle, took: state.Now().Sub(start)})
		state.Logf(
			"station %q connected via OCPP-J to %s with security profile %d",
			handle, address, state.Security().DefaultProfile,
		)

		return nil
	}
}

// ownCertificateKey is the stash key that says that the station has a client
// certificate.
func ownCertificateKey(station string) string {
	return "lifecycle:keeps-handle:" + station
}

// StationID returns the identity with which the station connects to the CSMS and
// which the control contract names. A station with a client certificate keeps
// the identity of the run, because a CSMS can want it in the certificate (ADR
// 0046). With security profile 3 as the default, each station has one (ADR 0048).
func StationID(state api.State, station string) string {
	security := state.Security()
	if security.DefaultProfile == api.SecurityProfileClientCertificate {
		return security.Identity(station)
	}

	key := ownCertificateKey(station)
	if _, ok := state.Pop(key); ok {
		state.Stash(key, true)

		return security.Identity(station)
	}

	return state.StationID(station)
}

// stationURL returns the connection URL of station at a CSMS endpoint. The
// identity is percent-encoded, and is the last part of the path (OCPP-J 1.6
// section 3.1.1). A query of the endpoint stays after it.
func stationURL(endpoint, station string) string {
	path, query, hasQuery := strings.Cut(endpoint, "?")
	address := strings.TrimRight(path, "/") + "/" + url.PathEscape(station)

	if hasQuery {
		address += "?" + query
	}

	return address
}
