// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/reset"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsEnqueuesReset implements:
//
//	the CSMS sends Reset with type {resetType:string} to station {station:string} within {timeout:duration}
//
// It waits for a Reset CALL, reads it as Reset.req (OCPP 1.6 section
// 6.39), checks the type, and stashes the uniqueID for the subsequent
// response keyword.
func csmsEnqueuesReset(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	resetType := args.String("resetType")
	station := args.String("station")
	timeout := args.Duration("timeout")

	req, err := receiveCSMSRequest[reset.Req](ctx, state, station, ocpp16json.ActionReset, timeout)
	if err != nil {
		return err
	}

	if got := req.Type().String(); got != resetType {
		return fmt.Errorf(
			"ocpp16: station %q: Reset type: want %q, got %q",
			station, resetType, got,
		)
	}

	return nil
}

// stationRespondsToReset implements:
//
//	station {station:string} responds to Reset with status {status:string}
//
// It sends a Reset.conf (OCPP 1.6 section 6.40) with the given status for
// the pending Reset CALL. A status that is not a ResetStatus (section
// 7.41) fails the step before anything is sent.
func stationRespondsToReset(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	status := args.String("status")

	conf, err := reset.NewConf(reset.ConfFields{Status: ocpp16types.ResetStatus(status)})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: Reset.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionReset, conf)
}
