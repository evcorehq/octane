// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsEnqueuesCancelReservation implements:
//
//	the CSMS sends CancelReservation with reservationId {reservationId:int} to station {station:string} within {timeout:duration}
//
// It waits for a CancelReservation CALL, reads it as
// CancelReservation.req (OCPP 1.6 section 6.5), checks reservationId, and
// stashes the uniqueID for the subsequent response keyword.
func csmsEnqueuesCancelReservation(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	return expectCancelReservation(
		ctx, state, args.String("station"), args.Int("reservationId"), args.Duration("timeout"),
	)
}

// expectCancelReservation waits for a CancelReservation CALL for
// reservationID on the station.
func expectCancelReservation(
	ctx context.Context,
	state api.State,
	station string,
	reservationID int,
	timeout time.Duration,
) error {
	req, err := receiveCSMSRequest[cancelreservation.Req](
		ctx, state, station, ocpp16json.ActionCancelReservation, timeout,
	)
	if err != nil {
		return err
	}

	if got := int(req.ReservationId().Value()); got != reservationID {
		return fmt.Errorf(
			"ocpp16: station %q: CancelReservation reservationId: want %d, got %d",
			station, reservationID, got,
		)
	}

	return nil
}

// stationRespondsToCancelReservation implements:
//
//	station {station:string} responds to CancelReservation with status {status:string}
//
// It sends a CancelReservation.conf (OCPP 1.6 section 6.6) with the given
// status for the pending CancelReservation CALL. A status that is not a
// CancelReservationStatus (section 7.5) fails the step before anything is
// sent.
func stationRespondsToCancelReservation(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	status := args.String("status")

	conf, err := cancelreservation.NewConf(cancelreservation.ConfFields{
		Status: ocpp16types.CancelReservationStatus(status),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: CancelReservation.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionCancelReservation, conf)
}
