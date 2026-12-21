// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsEnqueuesUnlockConnector implements:
//
//	the CSMS sends UnlockConnector with connectorId {connectorId:int} to station {station:string} within {timeout:duration}
//
// It waits for an UnlockConnector CALL, reads it as UnlockConnector.req
// (OCPP 1.6 section 6.51), checks connectorId, and stashes the uniqueID
// for the subsequent response keyword.
func csmsEnqueuesUnlockConnector(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	connectorID := args.Int("connectorId")
	station := args.String("station")
	timeout := args.Duration("timeout")

	req, err := receiveCSMSRequest[unlockconnector.Req](
		ctx, state, station, ocpp16json.ActionUnlockConnector, timeout,
	)
	if err != nil {
		return err
	}

	if got := int(req.ConnectorId().Value()); got != connectorID {
		return fmt.Errorf(
			"ocpp16: station %q: UnlockConnector connectorId: want %d, got %d",
			station, connectorID, got,
		)
	}

	return nil
}

// stationRespondsToUnlockConnector implements:
//
//	station {station:string} responds to UnlockConnector with status {status:string}
//
// It sends an UnlockConnector.conf (OCPP 1.6 section 6.52) with the given
// status for the pending UnlockConnector CALL. A status that is not an
// UnlockStatus (section 7.47) fails the step before anything is sent.
func stationRespondsToUnlockConnector(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	status := args.String("status")

	conf, err := unlockconnector.NewConf(unlockconnector.ConfFields{
		Status: ocpp16types.UnlockStatus(status),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: UnlockConnector.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionUnlockConnector, conf)
}
