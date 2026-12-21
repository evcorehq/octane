// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// errNoRunningTransaction is returned by the "running transaction"
// keywords when no StartTransaction.conf with a positive transactionId was
// received in this scenario.
var errNoRunningTransaction = errors.New(
	"ocpp16: no running transaction: no StartTransaction.conf with a positive transactionId was received",
)

// csmsEnqueuesRemoteStop implements:
//
//	the CSMS sends RemoteStopTransaction with transactionId {transactionId:int} to station {station:string} within {timeout:duration}
//
// It waits for a RemoteStopTransaction CALL, reads it as
// RemoteStopTransaction.req (OCPP 1.6 section 6.35), checks transactionId,
// and stashes the uniqueID for the subsequent response keyword.
func csmsEnqueuesRemoteStop(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	return expectRemoteStop(ctx, state, args.String("station"), args.Int("transactionId"), args)
}

// csmsSendsRemoteStopForRunningTransaction implements:
//
//	the CSMS sends RemoteStopTransaction for the running transaction to station {station:string} within {timeout:duration}
//
// It is csmsEnqueuesRemoteStop with the transactionId of the running
// transaction: the one the CSMS gave in the last StartTransaction.conf of
// this scenario (OCPP 1.6 section 5.12).
func csmsSendsRemoteStopForRunningTransaction(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	transactionID, ok := runningTransactionID(state)
	if !ok {
		return errNoRunningTransaction
	}

	return expectRemoteStop(ctx, state, args.String("station"), transactionID, args)
}

// expectRemoteStop waits for a RemoteStopTransaction CALL for
// transactionID on the station.
func expectRemoteStop(
	ctx context.Context,
	state api.State,
	station string,
	transactionID int,
	args api.Args,
) error {
	req, err := receiveCSMSRequest[remotestoptransaction.Req](
		ctx, state, station, ocpp16json.ActionRemoteStopTransaction, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := int(req.TransactionId().Value()); got != transactionID {
		return fmt.Errorf(
			"ocpp16: station %q: RemoteStopTransaction transactionId: want %d, got %d",
			station, transactionID, got,
		)
	}

	return nil
}

// operatorAsksRemoteStopForRunningTransaction implements:
//
//	the operator asks the CSMS to send RemoteStopTransaction for the running transaction to station {station:string}
//
// It builds a RemoteStopTransaction.req (OCPP 1.6 section 6.35) with the
// transactionId of the running transaction and, with a control endpoint,
// asks the CSMS to send it through the control contract (ADR 0021).
// Without one it logs the operator action for a person.
func operatorAsksRemoteStopForRunningTransaction(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := unquote(args.String("station"))

	transactionID, ok := runningTransactionID(state)
	if !ok {
		return errNoRunningTransaction
	}

	txID, err := newInteger("transactionId", transactionID)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: RemoteStopTransaction.req: %w", err)
	}

	payload, err := ocpp16json.EncodePayload(
		remotestoptransaction.NewReq(remotestoptransaction.ReqFields{TransactionId: txID}),
	)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: encode RemoteStopTransaction.req: %w", err)
	}

	action := string(ocpp16json.ActionRemoteStopTransaction)

	return controlStep(
		state,
		fmt.Sprintf("ask the CSMS to send %s to station %q with payload %s", action, station, payload),
		func(control api.Controller) error { return control.SendCommand(ctx, station, action, payload) },
	)
}

// runningTransactionID returns the transactionId stashed by the
// StartTransaction response keyword, without removing it, so the
// StopTransaction keyword still finds it.
func runningTransactionID(state api.State) (int, bool) {
	val, ok := state.Pop(transactionIDKey)
	if !ok {
		return noNumericPayloadValue, false
	}

	state.Stash(transactionIDKey, val)

	transactionID, ok := val.(int)

	return transactionID, ok
}

// stationRespondsToRemoteStop implements:
//
//	station {station:string} responds to RemoteStopTransaction with status {status:string}
//
// It sends a RemoteStopTransaction.conf (OCPP 1.6 section 6.36) with the
// given status for the pending RemoteStopTransaction CALL. A status that is
// not a RemoteStartStopStatus (section 7.37) fails the step before anything
// is sent.
func stationRespondsToRemoteStop(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	status := args.String("status")

	conf, err := remotestoptransaction.NewConf(remotestoptransaction.ConfFields{
		Status: ocpp16types.RemoteStartStopStatus(status),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: RemoteStopTransaction.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionRemoteStopTransaction, conf)
}
