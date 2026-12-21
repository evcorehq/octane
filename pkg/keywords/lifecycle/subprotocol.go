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

// refusedUpgradeMarker is the text the WebSocket library puts in a dial
// error when the server answers the opening handshake with an HTTP
// status other than 101 Switching Protocols (RFC 6455 section 4.1).
const refusedUpgradeMarker = "expected handshake response status code 101"

var (
	errNoSubprotocolOffer = errors.New(
		"no subprotocol offer; call 'station {station} offers subprotocols {subprotocols} to the CSMS' first",
	)
	errEmptySubprotocolList = errors.New("the subprotocol list is empty")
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

// offerSubprotocols implements:
//
//	station {station:string} offers subprotocols {subprotocols:string} to the CSMS
//
// It opens a WebSocket to the CSMS for the station and sends the
// comma-separated subprotocols, in order, in the Sec-WebSocket-Protocol
// header (OCPP-J 1.6 section 3.1.2). The step itself never fails on
// the CSMS's answer: it records the outcome for the next step to check.
// When the CSMS selects one of the offered subprotocols, the
// connection stays open and the station is registered, so later steps
// can use it.
func offerSubprotocols(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")

	requested := splitSubprotocols(args.String("subprotocols"))
	if len(requested) == 0 {
		return fmt.Errorf("lifecycle: station %q: %w", handle, errEmptySubprotocolList)
	}

	baseURL := state.CSMSBaseURL()
	if baseURL == "" {
		return fmt.Errorf("lifecycle: station %q: %w", handle, errNoCSMSEndpoint)
	}

	stationURL := strings.TrimRight(baseURL, "/") + "/" + handle

	offer := &subprotocolOffer{station: handle, requested: requested}

	sta, err := transport.Dial(ctx, stationURL, transport.DialOptions{
		Subprotocols: requested,
	})
	if err != nil {
		offer.err = err
		state.Logf(
			"station %q offered subprotocols %v: handshake did not complete: %v",
			handle, requested, err,
		)
	} else {
		offer.selected = sta.Subprotocol()
		state.RegisterStation(handle, sta)
		state.Logf(
			"station %q offered subprotocols %v: CSMS selected %q",
			handle, requested, offer.selected,
		)
	}

	state.Stash(subprotocolOfferKey, offer)

	return nil
}

// csmsAcceptsNoSubprotocol implements:
//
//	the CSMS accepts none of the offered subprotocols
//
// OCPP-J 1.6 section 3.2 says that a Central System that does not agree
// to any offered subprotocol completes the handshake without a
// Sec-WebSocket-Protocol header and then closes the connection. The
// step passes in that case, and also when the CSMS refuses the upgrade
// with an HTTP status other than 101: either way no OCPP session
// starts. It fails when the CSMS selects a subprotocol, and when the
// handshake failed for another reason, such as an unreachable CSMS.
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

	if strings.Contains(offer.err.Error(), refusedUpgradeMarker) {
		return nil
	}

	return fmt.Errorf(
		"lifecycle: station %q: handshake failed for a reason other than the subprotocol: %w",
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
