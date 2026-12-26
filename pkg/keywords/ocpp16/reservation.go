// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/reservenow"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// fieldParentIDTag is the parentIdTag argument and field (OCPP 1.6 section
// 6.37).
const fieldParentIDTag = "parentIdTag"

// errNoReservation is returned by the keywords for "the reservation" when
// the station received no ReserveNow.req in this scenario.
var errNoReservation = api.MissingStepError("ocpp16: no reservation: the station received no ReserveNow.req")

// operatorAsksReservation implements:
//
//	the operator asks the CSMS to reserve connector {connectorId:int} of station {station:string} for idTag {idTag:string} with reservationId {reservationId:int} for {duration:duration}
//	the operator asks the CSMS to reserve connector {connectorId:int} of station {station:string} for idTag {idTag:string} and parentIdTag {parentIdTag:string} with reservationId {reservationId:int} for {duration:duration}
//
// It builds a ReserveNow.req (OCPP 1.6 section 6.37) whose expiryDate is the
// time of the injected clock plus duration and, with a control endpoint,
// asks the CSMS to send it through the control contract (ADR 0021). Without
// one it logs the operator action for a person.
func operatorAsksReservation(ctx context.Context, state api.State, args api.Args) error {
	req, err := newReserveNowReq(state, args)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: ReserveNow.req: %w", err)
	}

	return operatorAsksRequest(ctx, state, args.String("station"), ocpp16json.ActionReserveNow, req)
}

// newReserveNowReq builds the ReserveNow.req that the operator asks for.
func newReserveNowReq(state api.State, args api.Args) (reservenow.Req, error) {
	connector, err := newInteger(fieldConnectorID, args.Int(fieldConnectorID))
	if err != nil {
		return reservenow.Req{}, err
	}

	reservation, err := newInteger("reservationId", args.Int("reservationId"))
	if err != nil {
		return reservenow.Req{}, err
	}

	token, err := newIDToken(args.String(fieldIDTag))
	if err != nil {
		return reservenow.Req{}, err
	}

	parent, err := parentArgument(args)
	if err != nil {
		return reservenow.Req{}, err
	}

	expiry, err := newDateTime(state.Now().Add(args.Duration("duration")))
	if err != nil {
		return reservenow.Req{}, fmt.Errorf("expiryDate: %w", err)
	}

	req, err := reservenow.NewReq(reservenow.ReqFields{
		ConnectorId:   connector,
		ExpiryDate:    expiry,
		IdTag:         token,
		ParentIdTag:   parent,
		ReservationId: reservation,
	})
	if err != nil {
		return reservenow.Req{}, fmt.Errorf("build: %w", err)
	}

	return req, nil
}

// parentArgument returns the parentIdTag of the step, or nil when the step
// names none.
func parentArgument(args api.Args) (*ocpp16types.IdToken, error) {
	if !args.Has(fieldParentIDTag) {
		return nil, nil //nolint:nilnil // nil is an optional field that is absent
	}

	parent, err := newIDToken(args.String(fieldParentIDTag))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fieldParentIDTag, err)
	}

	return &parent, nil
}

// reservationExpires implements:
//
//	the reservation of station {station:string} expires within {timeout:duration}
//
// It waits on the injected clock until the expiryDate of the ReserveNow.req
// that the station received: a reservation ends at that time (OCPP 1.6
// section 5.13). An expiryDate later than timeout from now fails the step at
// once.
func reservationExpires(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	timeout := args.Duration("timeout")

	reservation, err := currentReservation(state, station)
	if err != nil {
		return err
	}

	expiry := reservation.ExpiryDate()

	left := expiry.Value().Sub(state.Now())
	if left > timeout {
		return fmt.Errorf(
			"ocpp16: station %q: ReserveNow expiryDate %s: want at most %s from now, got %s",
			station, expiry, timeout, left,
		)
	}

	if left > 0 {
		if err := state.Sleep(ctx, left); err != nil {
			return fmt.Errorf("ocpp16: station %q: wait for expiryDate: %w", station, err)
		}
	}

	state.Logf("station %q: the reservation expired at %s", station, expiry)

	return nil
}

// operatorCancelsReservation implements:
//
//	the operator asks the CSMS to send CancelReservation for the reservation to station {station:string}
//
// It builds a CancelReservation.req (OCPP 1.6 section 6.5) with the
// reservationId of the ReserveNow.req that the station received, and asks the
// CSMS to send it as operatorAsksReservation does.
func operatorCancelsReservation(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	reservation, err := currentReservation(state, station)
	if err != nil {
		return err
	}

	req := cancelreservation.NewReq(cancelreservation.ReqFields{
		ReservationId: reservation.ReservationId(),
	})

	return operatorAsksRequest(ctx, state, station, ocpp16json.ActionCancelReservation, req)
}

// csmsCancelsReservation implements:
//
//	the CSMS sends CancelReservation for the reservation to station {station:string} within {timeout:duration}
//
// It is csmsEnqueuesCancelReservation with the reservationId of the
// ReserveNow.req that the station received (OCPP 1.6 section 5.1).
func csmsCancelsReservation(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	reservation, err := currentReservation(state, station)
	if err != nil {
		return err
	}

	return expectCancelReservation(
		ctx, state, station, int(reservation.ReservationId().Value()), args.Duration("timeout"),
	)
}

// startReservedTransaction implements:
//
//	station {station:string} starts a transaction on connector {connectorId:int} with idTag {idTag:string} and meterStart {meterStart:int} for the reservation
//
// It is sendStartTransaction with the reservationId of the ReserveNow.req
// that the station received: a transaction that ends a reservation carries
// it (OCPP 1.6 section 4.8).
func startReservedTransaction(ctx context.Context, state api.State, args api.Args) error {
	reservation, err := currentReservation(state, args.String("station"))
	if err != nil {
		return err
	}

	reservationID := reservation.ReservationId()

	return startTransaction(ctx, state, args, &reservationID)
}

// currentReservation returns the last ReserveNow.req that the station
// received, and leaves it for the next step.
func currentReservation(state api.State, station string) (reservenow.Req, error) {
	val, ok := state.Pop(reservationKey(station))
	if !ok {
		return reservenow.Req{}, errNoReservation
	}

	state.Stash(reservationKey(station), val)

	reservation, ok := val.(reservenow.Req)
	if !ok {
		return reservenow.Req{}, fmt.Errorf(
			"ocpp16: station %q: reservation stash has unexpected type %T", station, val,
		)
	}

	return reservation, nil
}

// operatorAsksRequest asks the CSMS to send req to the station through the
// control contract (ADR 0021), or logs the operator action for a person.
func operatorAsksRequest[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
	req P,
) error {
	payload, err := ocpp16json.EncodePayload(req)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: encode %s.req: %w", action, err)
	}

	return lifecycle.OperatorStep(
		state,
		fmt.Sprintf("ask the CSMS to send %s to station %q with payload %s", action, station, payload),
		func(control api.Controller) error {
			return control.SendCommand(ctx, station, string(action), payload)
		},
	)
}

// newDateTime returns instant as an OCPP 1.6 dateTime in UTC (sections 3.14
// and 3.15).
func newDateTime(instant time.Time) (ocpp16types.DateTime, error) {
	dateTime, err := ocpp16types.NewDateTime(instant.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return ocpp16types.DateTime{}, fmt.Errorf("dateTime: %w", err)
	}

	return dateTime, nil
}
