// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/reservenow"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsSendsReserveNow implements:
//
//	the CSMS sends ReserveNow with connectorId {connectorId:int} and idTag {idTag:string} to station {station:string} within {timeout:duration}
//	the CSMS sends ReserveNow with connectorId {connectorId:int} and idTag {idTag:string} and parentIdTag {parentIdTag:string} to station {station:string} within {timeout:duration}
//
// It waits for a ReserveNow CALL, reads it as ReserveNow.req (OCPP 1.6
// section 6.37), checks connectorId, idTag and, when the step names one,
// parentIdTag, and that expiryDate is not past. It stashes the uniqueID for the subsequent response keyword,
// and the request for the keywords for "the reservation". The idTags are
// compared without regard to case: IdToken is a CiString20Type (sections
// 2.2 and 7.28).
func csmsSendsReserveNow(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	connectorID := args.Int("connectorId")
	idTag := args.String("idTag")
	station := args.String("station")
	timeout := args.Duration("timeout")

	req, err := receiveCSMSRequest[reservenow.Req](ctx, state, station, ocpp16json.ActionReserveNow, timeout)
	if err != nil {
		return err
	}

	if got := int(req.ConnectorId().Value()); got != connectorID {
		return fmt.Errorf(
			"ocpp16: station %q: ReserveNow connectorId: want %d, got %d",
			station, connectorID, got,
		)
	}

	if got := req.IdTag().String(); !equalCiString(got, idTag) {
		return fmt.Errorf(
			"ocpp16: station %q: ReserveNow idTag: want %q, got %q",
			station, idTag, got,
		)
	}

	if err := checkParentIDTag(station, req, args); err != nil {
		return err
	}

	if expiry := req.ExpiryDate(); !expiry.Value().After(state.Now()) {
		return fmt.Errorf(
			"ocpp16: station %q: ReserveNow expiryDate: want a time in the future, got %s", station, expiry,
		)
	}

	state.Stash(reservationKey(station), req)

	return nil
}

// checkParentIDTag checks parentIdTag of req when the step names one.
func checkParentIDTag(station string, req reservenow.Req, args api.Args) error {
	if !args.Has(fieldParentIDTag) {
		return nil
	}

	want := args.String(fieldParentIDTag)

	parent := req.ParentIdTag()
	if parent == nil {
		return fmt.Errorf("ocpp16: station %q: ReserveNow parentIdTag: want %q, got none", station, want)
	}

	if got := parent.String(); !equalCiString(got, want) {
		return fmt.Errorf("ocpp16: station %q: ReserveNow parentIdTag: want %q, got %q", station, want, got)
	}

	return nil
}

// stationRespondsWithReserveNow implements:
//
//	station {station:string} responds with ReserveNow.conf status {status:string}
//
// It sends a ReserveNow.conf (OCPP 1.6 section 6.38) with the given status
// for the pending ReserveNow CALL, and stashes the correlation info for
// the subsequent CSMS-acceptance keyword. A status that is not a
// ReservationStatus (section 7.40) fails the step before anything is sent.
func stationRespondsWithReserveNow(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	status := args.String("status")

	conf, err := reservenow.NewConf(reservenow.ConfFields{
		Status: ocpp16types.ReservationStatus(status),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: ReserveNow.conf: %w", station, err)
	}

	uniqueID, err := popCSMSCallID(state, station, string(ocpp16json.ActionReserveNow))
	if err != nil {
		return err
	}

	if err := sendConfirmation(ctx, state, station, uniqueID, ocpp16json.ActionReserveNow, conf); err != nil {
		return err
	}

	state.Stash(reserveWaitingKey, &reserveWaiting{
		station:  station,
		uniqueID: uniqueID,
	})

	state.Logf(
		"station %q sent ReserveNow.conf (uniqueID=%s, status=%q)",
		station, uniqueID, status,
	)

	return nil
}

// csmsAcceptsReserveResponse implements:
//
//	the CSMS accepts the response without error within {timeout:duration}
//
// It waits for the whole duration to confirm that no CALLERROR for the
// ReserveNow.conf arrives from the CSMS: one with the uniqueID of the
// ReserveNow CALL is a failure. A CSMS CALL that arrives meanwhile is kept
// for the next CSMS step.
func csmsAcceptsReserveResponse(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	timeout := args.Duration("timeout")

	val, ok := state.Pop(reserveWaitingKey)
	if !ok {
		return api.MissingStepError(
			"ocpp16: no pending ReserveNow.conf; call stationRespondsWithReserveNow first",
		)
	}

	waiting, ok := val.(*reserveWaiting)
	if !ok || waiting == nil {
		return errors.New("ocpp16: reserveWaiting stash has unexpected type")
	}

	sv, err := state.Station(waiting.station)
	if err != nil {
		return fmt.Errorf(stationNotConnectedFormat, waiting.station, err)
	}

	subCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		message, err := readMessage(subCtx, sv, waiting.station)
		if err != nil {
			return handleReserveExpectError(ctx, state, waiting.station, err)
		}

		if call, ok := message.(ocpp16json.Call); ok {
			holdCall(state, waiting.station, call)
		}

		if refusal, ok := message.(ocpp16json.CallError); ok && refusal.UniqueId().String() == waiting.uniqueID {
			return fmt.Errorf(
				"ocpp16: station %q: CSMS rejected ReserveNow.conf with CALLERROR %s: %s",
				waiting.station, refusal.ErrorCode(), refusal.ErrorDescription(),
			)
		}

		state.Logf(
			"station %q: received a %s after ReserveNow.conf, not a CALLERROR for it",
			waiting.station, message.MessageType(),
		)
	}
}

// handleReserveExpectError returns nil when err is the end of the wait of the
// step: no CALLERROR came. The end of the run, ctx, proves nothing.
func handleReserveExpectError(ctx context.Context, state api.State, station string, err error) error {
	if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
		state.Logf("station %q: no CALLERROR within timeout (ReserveNow.conf accepted)", station)

		return nil
	}

	return fmt.Errorf("ocpp16: station %q: expect after ReserveNow.conf: %w", station, err)
}
