// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsEnqueuesChangeAvailability implements:
//
//	the CSMS sends ChangeAvailability with connectorId {connectorId:int} and type {availType:string} to station {station:string} within {timeout:duration}
//
// It waits for a ChangeAvailability CALL, reads it as
// ChangeAvailability.req (OCPP 1.6 section 6.7), checks connectorId and
// type, and stashes the uniqueID for the subsequent response keyword.
func csmsEnqueuesChangeAvailability(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	connectorID := args.Int("connectorId")
	availType := args.String("availType")
	station := args.String("station")
	timeout := args.Duration("timeout")

	req, err := receiveCSMSRequest[changeavailability.Req](
		ctx, state, station, ocpp16json.ActionChangeAvailability, timeout,
	)
	if err != nil {
		return err
	}

	if got := int(req.ConnectorId().Value()); got != connectorID {
		return fmt.Errorf(
			"ocpp16: station %q: ChangeAvailability connectorId: want %d, got %d",
			station, connectorID, got,
		)
	}

	if got := req.Type().String(); got != availType {
		return fmt.Errorf(
			"ocpp16: station %q: ChangeAvailability type: want %q, got %q",
			station, availType, got,
		)
	}

	return nil
}

// stationRespondsToChangeAvailability implements:
//
//	station {station:string} responds to ChangeAvailability with status {status:string}
//
// It sends a ChangeAvailability.conf (OCPP 1.6 section 6.8) with the given
// status for the pending ChangeAvailability CALL. A status that is not an
// AvailabilityStatus (section 7.3) fails the step before anything is sent.
func stationRespondsToChangeAvailability(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	status := args.String("status")

	conf, err := changeavailability.NewConf(changeavailability.ConfFields{
		Status: ocpp16types.AvailabilityStatus(status),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: ChangeAvailability.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionChangeAvailability, conf)
}
