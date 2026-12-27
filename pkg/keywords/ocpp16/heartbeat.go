// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/heartbeat"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// sendHeartbeat implements:
//
//	station {station:string} sends Heartbeat
//
// It sends an OCPP 1.6 Heartbeat.req (empty payload) and stashes the
// pending correlation info for the subsequent response keyword.
func sendHeartbeat(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")

	msgID, err := sendCall(ctx, state, station, ocpp16json.ActionHeartbeat, heartbeat.NewReq())
	if err != nil {
		return err
	}

	state.Logf("station %q sent Heartbeat (msgID=%s)", station, msgID)

	return nil
}

// csmsRespondsToHeartbeat implements:
//
//	the CSMS responds to the Heartbeat within {timeout:duration}
//
// It waits for the CALLRESULT that answers the pending Heartbeat CALL,
// reads it as Heartbeat.conf (OCPP 1.6 section 6.30), and stashes it for
// the subsequent currentTime assertion step.
func csmsRespondsToHeartbeat(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	info, conf, err := expectPending[heartbeat.Conf](ctx, state, ocpp16json.ActionHeartbeat, args.Duration("timeout"))
	if err != nil {
		return err
	}

	state.Stash(lastPayloadKey, conf)

	state.Logf("station %q received Heartbeat.conf", info.station)

	return nil
}

// heartbeatResponseIncludesCurrentTime implements:
//
//	the Heartbeat response includes a currentTime in ISO-8601 format
//
// It checks that the currentTime of the last Heartbeat.conf is the current time
// (OCPP 1.6 section 4.6). ocpp16json.DecodePayload has already checked that it is
// in ISO 8601 notation (section 3.15).
func heartbeatResponseIncludesCurrentTime(
	_ context.Context,
	state api.State,
	_ api.Args,
) error {
	conf, ok := peek[heartbeat.Conf](state, lastPayloadKey)
	if !ok {
		return api.MissingStepError(
			"ocpp16: no Heartbeat.conf stashed; call csmsRespondsToHeartbeat first",
		)
	}

	state.Logf("Heartbeat.conf currentTime=%s", conf.CurrentTime())

	if err := lifecycle.CheckCurrentTime(state, conf.CurrentTime().Value()); err != nil {
		return fmt.Errorf("ocpp16: Heartbeat.conf currentTime: %w", err)
	}

	return nil
}
