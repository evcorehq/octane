// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"crypto/tls"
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
// subprotocol of version, registers the resulting station in the runtime
// under the given handle, and stashes the handle and the time that it took for the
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

		address := stationURL(baseURL, StationID(state, handle))

		start := state.Now()

		sta, err := transport.Dial(ctx, address, transport.DialOptions{
			Subprotocols: []string{version.Subprotocol()},
			TLSConfig:    &tls.Config{RootCAs: state.Security().RootCAs, MinVersion: tls.VersionTLS12},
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
		state.Stash(connectingStationKey, openedConnection{station: handle, took: state.Now().Sub(start)})
		state.Logf("station %q connected via OCPP-J to %s", handle, address)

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
// its handle, because a CSMS can want the identity in the certificate (ADR 0046).
func StationID(state api.State, station string) string {
	key := ownCertificateKey(station)
	if _, ok := state.Pop(key); ok {
		state.Stash(key, true)

		return station
	}

	return state.StationID(station)
}

// stationURL returns the connection URL of station at a CSMS endpoint. The
// identity is percent-encoded (OCPP-J 1.6 section 3.1.1).
func stationURL(endpoint, station string) string {
	return strings.TrimRight(endpoint, "/") + "/" + url.PathEscape(station)
}
