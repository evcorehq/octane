// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// errNoPendingConnect is returned when the handshake step runs without a
// preceding "station connects to the CSMS" step in the same scenario.
var errNoPendingConnect = api.MissingStepError(
	"no pending connection; call 'station {station} connects to the CSMS' first",
)

// errHandshakeNotComplete is returned when the station's connection is
// not open at the point of the handshake assertion.
var errHandshakeNotComplete = errors.New("OCPP-J handshake did not complete")

// handshakeCompletes implements the keyword:
//
//	the OCPP-J handshake completes within {timeout:duration}
//
// It checks how long the opening handshake of the preceding "connects to the
// CSMS" step took, and that the connection is still open.
func handshakeCompletes(
	_ context.Context,
	state api.State,
	args api.Args,
) error {
	timeout := args.Duration("timeout")

	value, ok := state.Pop(connectingStationKey)
	if !ok {
		return fmt.Errorf("lifecycle: handshake: %w", errNoPendingConnect)
	}

	opened, ok := value.(openedConnection)
	if !ok {
		return fmt.Errorf("lifecycle: handshake: stash key %q holds %T", connectingStationKey, value)
	}

	handle, took := opened.station, opened.took.Round(time.Millisecond)

	if opened.took > timeout {
		return fmt.Errorf("lifecycle: station %q: the OCPP-J handshake took %s, want at most %s", handle, took, timeout)
	}

	sta, err := state.Station(handle)
	if err != nil {
		return fmt.Errorf("lifecycle: handshake for %q: %w", handle, err)
	}

	if !sta.IsOpen() {
		return fmt.Errorf(
			"lifecycle: station %q: %w",
			handle,
			errHandshakeNotComplete,
		)
	}

	state.Logf(
		"OCPP-J handshake complete for station %q (in %s)",
		handle,
		took,
	)

	return nil
}
