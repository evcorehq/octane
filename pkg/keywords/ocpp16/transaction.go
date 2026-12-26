// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// sendStartTransaction implements:
//
//	station {station:string} starts a transaction on connector {connectorId:int} with idTag {idTag:string} and meterStart {meterStart:int}
//
// It sends a StartTransaction.req (OCPP 1.6 section 6.45) with the given
// connector, idTag and meterStart and the time of the injected clock, and
// stashes the pending correlation info.
func sendStartTransaction(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	return startTransaction(ctx, state, args, nil)
}

// startTransaction sends the StartTransaction.req of the step args, with
// the reservationId of the reservation it ends, or nil for none.
func startTransaction(
	ctx context.Context,
	state api.State,
	args api.Args,
	reservationID *ocpp16types.Integer,
) error {
	station := args.String("station")
	connectorID := args.Int(fieldConnectorID)
	idTag := args.String("idTag")
	meterStart := args.Int("meterStart")

	req, err := newStartTransactionReq(state, connectorID, idTag, meterStart, reservationID)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: StartTransaction.req: %w", station, err)
	}

	msgID := nextMsgID(state, station, actionStartTransaction)

	if err := sendRequest(ctx, state, station, msgID, ocpp16json.ActionStartTransaction, req); err != nil {
		return err
	}

	state.Stash(pendingKey, &pendingInfo{
		station: station,
		msgID:   msgID,
		action:  actionStartTransaction,
	})

	state.Logf(
		"station %q sent StartTransaction (connector=%d, idTag=%q, meterStart=%d, msgID=%s)",
		station,
		connectorID,
		idTag,
		meterStart,
		msgID,
	)

	return nil
}

// newStartTransactionReq builds the StartTransaction.req that OCTANE sends.
func newStartTransactionReq(
	state api.State,
	connectorID int,
	idTag string,
	meterStart int,
	reservationID *ocpp16types.Integer,
) (starttransaction.Req, error) {
	connector, err := newInteger(fieldConnectorID, connectorID)
	if err != nil {
		return starttransaction.Req{}, err
	}

	token, err := newIDToken(idTag)
	if err != nil {
		return starttransaction.Req{}, err
	}

	meter, err := newInteger("meterStart", meterStart)
	if err != nil {
		return starttransaction.Req{}, err
	}

	timestamp, err := now(state)
	if err != nil {
		return starttransaction.Req{}, err
	}

	req, err := starttransaction.NewReq(starttransaction.ReqFields{
		ConnectorId:   connector,
		IdTag:         token,
		MeterStart:    meter,
		ReservationId: reservationID,
		Timestamp:     timestamp,
	})
	if err != nil {
		return starttransaction.Req{}, fmt.Errorf("build: %w", err)
	}

	return req, nil
}

// csmsRespondsToStartTransaction implements:
//
//	the CSMS responds to StartTransaction with idTagInfo.status {status:string} within {timeout:duration}
//
// It waits for the CALLRESULT to the pending StartTransaction CALL, reads
// it as StartTransaction.conf (OCPP 1.6 section 6.46), checks
// idTagInfo.status, and stashes the confirmation for subsequent assertion
// steps (the transactionId check). A positive transactionId is also
// stashed for the StopTransaction keyword.
func csmsRespondsToStartTransaction(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	expectedStatus := args.String("status")
	timeout := args.Duration("timeout")

	info, ok := popPending(state)
	if !ok {
		return api.MissingStepError(
			"ocpp16: no pending StartTransaction; call sendStartTransaction first",
		)
	}

	conf, err := expectConfirmation[starttransaction.Conf](
		ctx, state, info.station, info.msgID, ocpp16json.ActionStartTransaction, timeout,
	)
	if err != nil {
		return err
	}

	state.Stash(lastPayloadKey, conf)

	gotStatus := conf.IdTagInfo().Status().String()
	if gotStatus != expectedStatus {
		return fmt.Errorf(
			"ocpp16: station %q: StartTransaction.conf idTagInfo.status: want %q, got %q",
			info.station,
			expectedStatus,
			gotStatus,
		)
	}

	if txID := int(conf.TransactionId().Value()); txID > positiveTransactionIDBoundary {
		state.Stash(transactionIDKey, txID)
	}

	state.Logf(
		"station %q received StartTransaction.conf idTagInfo.status=%q",
		info.station, gotStatus,
	)

	return nil
}

// startTransactionAssignsPositiveTransactionID implements:
//
//	the StartTransaction response assigns a positive transactionId
//
// It reads the transactionId of the stashed StartTransaction.conf and
// checks that it is positive.
func startTransactionAssignsPositiveTransactionID(
	_ context.Context,
	state api.State,
	_ api.Args,
) error {
	conf, ok := peekConfirmation[starttransaction.Conf](state)
	if !ok {
		return api.MissingStepError(
			"ocpp16: no StartTransaction.conf stashed; call csmsRespondsToStartTransaction first",
		)
	}

	if txID := conf.TransactionId().Value(); txID <= positiveTransactionIDBoundary {
		return fmt.Errorf(
			"ocpp16: StartTransaction.conf transactionId must be positive, got %d",
			txID,
		)
	}

	return nil
}
