// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

const (
	// patternSendDataTransfer is the step text of sendDataTransfer.
	patternSendDataTransfer = "station {station:string} sends DataTransfer with vendorId {vendorId:string}"
	// patternCSMSRespondsToDataTransfer is the step text of
	// csmsRespondsToDataTransfer.
	patternCSMSRespondsToDataTransfer = "the CSMS responds to DataTransfer with status" +
		" {status:string} within {timeout:duration}"
)

func registerDataTransferKeywords() {
	registry.Register(api.Keyword{
		Pattern:     patternSendDataTransfer,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendDataTransfer,
	})

	registry.Register(api.Keyword{
		Pattern:     patternCSMSRespondsToDataTransfer,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsRespondsToDataTransfer,
	})
}

// sendDataTransfer implements:
//
//	station {station:string} sends DataTransfer with vendorId {vendorId:string}
//
// It sends a DataTransfer.req (OCPP 1.6 sections 4.3 and 6.15) with the
// given vendorId, no messageId and no data.
func sendDataTransfer(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	vendorID := args.String("vendorId")

	vendor, err := ocpp16types.NewCiString255Type(vendorID)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: DataTransfer.req vendorId: %w", station, err)
	}

	action := ocpp16json.ActionDataTransfer
	msgID := nextMsgID(state, station, string(action))

	req := datatransfer.NewReq(datatransfer.ReqFields{VendorId: vendor})

	if err := sendRequest(ctx, state, station, msgID, action, req); err != nil {
		return err
	}

	state.Stash(pendingKey, &pendingInfo{
		station: station,
		msgID:   msgID,
		action:  string(action),
	})

	state.Logf(
		"station %q sent DataTransfer (vendorId=%q, msgID=%s)",
		station, vendorID, msgID,
	)

	return nil
}

// csmsRespondsToDataTransfer implements:
//
//	the CSMS responds to DataTransfer with status {status:string} within {timeout:duration}
//
// It waits for the DataTransfer.conf that answers the last DataTransfer.req
// and checks its status, a DataTransferStatus (OCPP 1.6 section 7.23).
func csmsRespondsToDataTransfer(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	expectedStatus := args.String("status")
	timeout := args.Duration("timeout")

	info, ok := popPending(state)
	if !ok {
		return errors.New(
			"ocpp16: no pending DataTransfer; call sendDataTransfer first",
		)
	}

	conf, err := expectConfirmation[datatransfer.Conf](
		ctx, state, info.station, info.msgID, ocpp16json.ActionDataTransfer, timeout,
	)
	if err != nil {
		return err
	}

	state.Stash(lastPayloadKey, conf)

	gotStatus := conf.Status().String()
	if gotStatus != expectedStatus {
		return fmt.Errorf(
			"ocpp16: station %q: DataTransfer.conf status: want %q, got %q",
			info.station, expectedStatus, gotStatus,
		)
	}

	state.Logf(
		"station %q received DataTransfer.conf status=%q",
		info.station, gotStatus,
	)

	return nil
}
