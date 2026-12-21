// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/authorize"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// sendAuthorize implements:
//
//	station {station:string} sends Authorize with idTag {idTag:string}
//
// It sends an OCPP 1.6 Authorize.req and stashes the pending correlation
// info for the subsequent response keyword.
func sendAuthorize(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	idTag := args.String("idTag")

	token, err := newIDToken(idTag)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: Authorize.req: %w", station, err)
	}

	msgID := nextMsgID(state, station, string(ocpp16json.ActionAuthorize))

	req := authorize.NewReq(authorize.ReqFields{IdTag: token})

	if err := sendRequest(ctx, state, station, msgID, ocpp16json.ActionAuthorize, req); err != nil {
		return err
	}

	state.Stash(pendingKey, &pendingInfo{
		station: station,
		msgID:   msgID,
		action:  string(ocpp16json.ActionAuthorize),
	})

	state.Logf(
		"station %q sent Authorize (idTag=%q, msgID=%s)",
		station,
		idTag,
		msgID,
	)

	return nil
}

// csmsRespondsToAuthorize implements:
//
//	the CSMS responds to Authorize with idTagInfo.status {status:string} within {timeout:duration}
//
// It waits for the CALLRESULT that answers the pending Authorize CALL,
// reads it as Authorize.conf (OCPP 1.6 section 6.2), checks
// idTagInfo.status, and stashes the confirmation for subsequent assertion
// steps.
func csmsRespondsToAuthorize(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	expectedStatus := args.String("status")
	timeout := args.Duration("timeout")

	info, ok := popPending(state)
	if !ok {
		return errors.New(
			"ocpp16: no pending Authorize; call sendAuthorize first",
		)
	}

	conf, err := expectConfirmation[authorize.Conf](
		ctx, state, info.station, info.msgID, ocpp16json.ActionAuthorize, timeout,
	)
	if err != nil {
		return err
	}

	state.Stash(lastPayloadKey, conf)

	gotStatus := conf.IdTagInfo().Status().String()

	if gotStatus != expectedStatus {
		return fmt.Errorf(
			"ocpp16: station %q: Authorize.conf idTagInfo.status: want %q, got %q",
			info.station,
			expectedStatus,
			gotStatus,
		)
	}

	state.Logf(
		"station %q received Authorize.conf idTagInfo.status=%q",
		info.station, gotStatus,
	)

	return nil
}
