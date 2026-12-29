// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/transport"
)

// subprotocolOfferKey is the stash key under which offerSubprotocols
// keeps the outcome of the last opening handshake for the two checks
// that follow it.
const subprotocolOfferKey = "lifecycle:subprotocol_offer"

var (
	errNoSubprotocolOffer = api.MissingStepError(
		"no subprotocol offer; call 'station {station} offers subprotocols {subprotocols} to the CSMS' first",
	)
	errEmptySubprotocolList = fmt.Errorf("%w: the subprotocol list is empty", api.ErrSetup)
)

// subprotocolOffer is the outcome of one opening handshake.
type subprotocolOffer struct {
	station   string
	requested []string
	// selected is the subprotocol the CSMS chose. It is set only when
	// the handshake completed with a subprotocol from the offered list.
	selected string
	// err is the dial error, or nil when the handshake completed.
	err error
}

// offerSubprotocols returns the keyword function, for stations of version, of:
//
//	station {station:string} offers subprotocols {subprotocols:string} to the CSMS
//
// It opens a WebSocket to the CSMS for the station and sends the
// comma-separated subprotocols, in order, in the Sec-WebSocket-Protocol
// header (OCPP-J 1.6 section 3.1.2). The step itself never fails on
// the CSMS's answer: it records the outcome for the next step to check.
// When the CSMS selects one of the offered subprotocols, the
// connection stays open and the station is registered, so later steps
// can use it. The station has the default security profile of the run (ADR 0048).
func offerSubprotocols(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		return offer(ctx, state, args, version)
	}
}

func offer(ctx context.Context, state api.State, args api.Args, version api.OCPPVersion) error {
	handle := args.String("station")

	requested := splitSubprotocols(args.String("subprotocols"))
	if len(requested) == 0 {
		return fmt.Errorf("lifecycle: station %q: %w", handle, errEmptySubprotocolList)
	}

	url, options, err := defaultDial(state, version, handle)
	if err != nil {
		return fmt.Errorf("lifecycle: station %q: %w", handle, err)
	}

	options.Subprotocols = requested

	outcome := &subprotocolOffer{station: handle, requested: requested}

	sta, err := transport.Dial(ctx, url, options)
	if err != nil {
		outcome.err = explainRefusal(state, err)
		state.Logf(
			"station %q offered subprotocols %v: handshake did not complete: %v",
			handle, requested, err,
		)
	} else {
		outcome.selected = sta.Subprotocol()
		state.RegisterStation(handle, sta)
		state.Logf(
			"station %q offered subprotocols %v: CSMS selected %q",
			handle, requested, outcome.selected,
		)
	}

	state.Stash(subprotocolOfferKey, outcome)

	return nil
}

// csmsAcceptsNoSubprotocol implements:
//
//	the CSMS accepts none of the offered subprotocols
//
// OCPP-J 1.6 section 3.2 says that a Central System that does not agree
// to any offered subprotocol MUST complete the handshake without a
// Sec-WebSocket-Protocol header and then close the connection. The step
// passes only on such an answer. It fails when the CSMS selects a
// subprotocol, when it refuses the upgrade with an HTTP status other
// than 101, and when the handshake failed for another reason, such as
// an unreachable CSMS. The step does not check that the CSMS then
// closes the connection: OCTANE closes it itself.
func csmsAcceptsNoSubprotocol(
	_ context.Context,
	state api.State,
	_ api.Args,
) error {
	offer, err := popSubprotocolOffer(state)
	if err != nil {
		return err
	}

	if offer.err == nil {
		return fmt.Errorf(
			"lifecycle: station %q: CSMS selected subprotocol %q from %v, want none",
			offer.station, offer.selected, offer.requested,
		)
	}

	if mismatch, ok := errors.AsType[*transport.SubprotocolMismatchError](offer.err); ok {
		if mismatch.Got == "" {
			return nil
		}

		return fmt.Errorf(
			"lifecycle: station %q: CSMS selected subprotocol %q, which was not offered (%v)",
			offer.station, mismatch.Got, offer.requested,
		)
	}

	return fmt.Errorf(
		"lifecycle: station %q: want a completed handshake without a subprotocol (OCPP-J 1.6 section 3.2): %w",
		offer.station, offer.err,
	)
}

// csmsSelectsSubprotocol implements:
//
//	the CSMS selects subprotocol {subprotocol:string}
//
// It passes when the handshake completed and the CSMS named the given
// subprotocol in its Sec-WebSocket-Protocol response header (OCPP-J 1.6
// section 3.2).
func csmsSelectsSubprotocol(
	_ context.Context,
	state api.State,
	args api.Args,
) error {
	want := args.String("subprotocol")

	offer, err := popSubprotocolOffer(state)
	if err != nil {
		return err
	}

	if offer.err != nil {
		return fmt.Errorf(
			"lifecycle: station %q: offered %v, want CSMS to select %q: %w",
			offer.station, offer.requested, want, offer.err,
		)
	}

	if offer.selected != want {
		return fmt.Errorf(
			"lifecycle: station %q: CSMS selected subprotocol %q, want %q",
			offer.station, offer.selected, want,
		)
	}

	return nil
}

// popSubprotocolOffer takes the outcome stored by offerSubprotocols.
func popSubprotocolOffer(state api.State) (*subprotocolOffer, error) {
	val, ok := state.Pop(subprotocolOfferKey)
	if !ok {
		return nil, fmt.Errorf("lifecycle: %w", errNoSubprotocolOffer)
	}

	offer, ok := val.(*subprotocolOffer)
	if !ok {
		return nil, fmt.Errorf(
			"lifecycle: stash key %q holds %T, want *subprotocolOffer",
			subprotocolOfferKey, val,
		)
	}

	return offer, nil
}

// splitSubprotocols splits a comma-separated list and drops blanks.
func splitSubprotocols(list string) []string {
	parts := strings.Split(list, ",")
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}

	return slices.DeleteFunc(parts, func(part string) bool { return part == "" })
}
