// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsEnqueuesRemoteStart implements:
//
//	the CSMS sends RemoteStartTransaction with connectorId {connectorId:int} and idTag {idTag:string} to station {station:string} within {timeout:duration}
//
// It waits for a RemoteStartTransaction CALL, reads it as
// RemoteStartTransaction.req (OCPP 1.6 section 6.33), checks connectorId
// and idTag, and stashes the uniqueID for the subsequent response keyword
// and the request for remoteStartHasProfile. connectorId is optional in the
// request; a request without it fails the step, because the story names a
// connector. idTag is compared without regard to case: IdToken is a
// CiString20Type (sections 2.2 and 7.28).
func csmsEnqueuesRemoteStart(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	connectorID := args.Int("connectorId")
	idTag := args.String("idTag")
	station := args.String("station")
	timeout := args.Duration("timeout")

	req, err := receiveCSMSRequest[remotestarttransaction.Req](
		ctx, state, station, ocpp16json.ActionRemoteStartTransaction, timeout,
	)
	if err != nil {
		return err
	}

	connector := req.ConnectorId()
	if connector == nil {
		return fmt.Errorf(
			"ocpp16: station %q: RemoteStartTransaction connectorId: want %d, got none",
			station, connectorID,
		)
	}

	if got := int(connector.Value()); got != connectorID {
		return fmt.Errorf(
			"ocpp16: station %q: RemoteStartTransaction connectorId: want %d, got %d",
			station, connectorID, got,
		)
	}

	if got := req.IdTag().String(); !equalCiString(got, idTag) {
		return fmt.Errorf(
			"ocpp16: station %q: RemoteStartTransaction idTag: want %q, got %q",
			station, idTag, got,
		)
	}

	state.Stash(remoteStartKey(station), req)

	return nil
}

// stationRespondsToRemoteStart implements:
//
//	station {station:string} responds to RemoteStartTransaction with status {status:string}
//
// It sends a RemoteStartTransaction.conf (OCPP 1.6 section 6.34) with the
// given status for the pending RemoteStartTransaction CALL. A status that
// is not a RemoteStartStopStatus (section 7.39) fails the step before
// anything is sent.
func stationRespondsToRemoteStart(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	status := args.String("status")

	conf, err := remotestarttransaction.NewConf(remotestarttransaction.ConfFields{
		Status: ocpp16types.RemoteStartStopStatus(status),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: RemoteStartTransaction.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionRemoteStartTransaction, conf)
}
