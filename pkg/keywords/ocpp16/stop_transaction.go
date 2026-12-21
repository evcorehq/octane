// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// sendStopTransaction implements:
//
//	station {station:string} stops transaction {transactionId:int} with meterStop {meterStop:int} and reason {reason:string}
//
// It sends a StopTransaction.req (OCPP 1.6 section 6.49) with the time of
// the injected clock. A reason that is not a Reason (section 7.36) fails
// the step before anything is sent. If a transactionId was
// stashed by csmsRespondsToStartTransaction, that value takes precedence
// over the step argument (allowing the story to pass 0 as a placeholder).
func sendStopTransaction(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	transactionID := args.Int("transactionId")
	meterStop := args.Int("meterStop")
	reason := args.String("reason")

	if val, ok := state.Pop(transactionIDKey); ok {
		if id, ok := val.(int); ok && id > positiveTransactionIDBoundary {
			transactionID = id
		}
	}

	req, err := newStopTransactionReq(state, transactionID, meterStop, reason)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: StopTransaction.req: %w", station, err)
	}

	msgID := nextMsgID(state, station, string(ocpp16json.ActionStopTransaction))

	if err := sendRequest(ctx, state, station, msgID, ocpp16json.ActionStopTransaction, req); err != nil {
		return err
	}

	state.Stash(pendingKey, &pendingInfo{
		station: station,
		msgID:   msgID,
		action:  string(ocpp16json.ActionStopTransaction),
	})

	state.Logf(
		"station %q sent StopTransaction (transactionId=%d, meterStop=%d, reason=%q, msgID=%s)",
		station,
		transactionID,
		meterStop,
		reason,
		msgID,
	)

	return nil
}

// newStopTransactionReq builds the StopTransaction.req that OCTANE sends.
func newStopTransactionReq(
	state api.State,
	transactionID, meterStop int,
	reason string,
) (stoptransaction.Req, error) {
	txID, err := newInteger("transactionId", transactionID)
	if err != nil {
		return stoptransaction.Req{}, err
	}

	meter, err := newInteger("meterStop", meterStop)
	if err != nil {
		return stoptransaction.Req{}, err
	}

	timestamp, err := now(state)
	if err != nil {
		return stoptransaction.Req{}, err
	}

	stopReason := ocpp16types.Reason(reason)

	req, err := stoptransaction.NewReq(stoptransaction.ReqFields{
		IdTag:           nil,
		MeterStop:       meter,
		Timestamp:       timestamp,
		TransactionId:   txID,
		Reason:          &stopReason,
		TransactionData: nil,
	})
	if err != nil {
		return stoptransaction.Req{}, fmt.Errorf("build: %w", err)
	}

	return req, nil
}

// csmsAcceptsStopTransaction implements:
//
//	the CSMS accepts StopTransaction within {timeout:duration}
//
// It waits for the CALLRESULT to the pending StopTransaction CALL and reads
// it as StopTransaction.conf (OCPP 1.6 section 6.50), whose only field is
// an optional idTagInfo.
func csmsAcceptsStopTransaction(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	timeout := args.Duration("timeout")

	info, ok := popPending(state)
	if !ok {
		return errors.New(
			"ocpp16: no pending StopTransaction; call sendStopTransaction first",
		)
	}

	conf, err := expectConfirmation[stoptransaction.Conf](
		ctx, state, info.station, info.msgID, ocpp16json.ActionStopTransaction, timeout,
	)
	if err != nil {
		return err
	}

	state.Stash(lastPayloadKey, conf)

	state.Logf(
		"station %q received StopTransaction.conf (accepted)",
		info.station,
	)

	return nil
}
