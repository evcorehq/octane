// SPDX-License-Identifier: MIT

package primitive

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// errConnectionNotOpen is the sentinel wrapped by assertConnectionOpen when
// the station exists but [api.Station.IsOpen] reports false.
var errConnectionNotOpen = errors.New("connection is not open")

// errConnectionNotClosed is the sentinel wrapped by assertConnectionClosed
// when the station exists but [api.Station.IsOpen] reports true.
var errConnectionNotClosed = errors.New("connection is not closed")

// assertConnectionOpen implements the assertion keyword:
//
//	the connection on station {station:string} is open
//
// It returns an error if the named station is not registered in state
// or if its connection reports as closed.
func assertConnectionOpen(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")

	sta, err := state.Station(handle)
	if err != nil {
		return fmt.Errorf(
			"primitive: assert connection open for %q: %w",
			handle,
			err,
		)
	}

	if !sta.IsOpen() {
		return fmt.Errorf(
			"primitive: station %q: %w",
			handle,
			errConnectionNotOpen,
		)
	}

	// ctx is intentionally unused: IsOpen() is synchronous and never
	// blocks, so no cancellation check is needed here.
	_ = ctx

	return nil
}

// assertConnectionClosed implements the assertion keyword:
//
//	the connection on station {station:string} is closed
//
// It returns an error if the named station is not registered in state
// or if its connection reports as still open.
func assertConnectionClosed(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")

	sta, err := state.Station(handle)
	if err != nil {
		return fmt.Errorf(
			"primitive: assert connection closed for %q: %w",
			handle,
			err,
		)
	}

	if sta.IsOpen() {
		return fmt.Errorf(
			"primitive: station %q: %w",
			handle,
			errConnectionNotClosed,
		)
	}

	// ctx is intentionally unused: IsOpen() is synchronous and never
	// blocks, so no cancellation check is needed here.
	_ = ctx

	return nil
}
