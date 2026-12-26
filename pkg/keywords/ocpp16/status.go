// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// sendStatusNotification implements:
//
//	station {station:string} sends StatusNotification for connector {connectorId:int} with status {status:string}
//
// It sends a StatusNotification.req (OCPP 1.6 section 6.47) with errorCode
// NoError and the time of the injected clock, and stashes both the pending
// correlation info and the connector's new status for the subsequent
// assertion step. A status that is not a ChargePointStatus (section 7.7)
// fails the step before anything is sent.
func sendStatusNotification(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	connectorID := args.Int(fieldConnectorID)
	status := args.String("status")

	err := sendStatus(ctx, state, station, connectorID, status, ocpp16types.ChargePointErrorCodeNoError)
	if err != nil {
		return err
	}

	state.Logf(
		"station %q sent StatusNotification connector=%d status=%q",
		station, connectorID, status,
	)

	return nil
}

// sendStatus sends a StatusNotification.req and records the status of the
// connector at once: the CSMS only acknowledges, it does not specify the
// resulting state.
func sendStatus(
	ctx context.Context,
	state api.State,
	station string,
	connectorID int,
	status string,
	errorCode ocpp16types.ChargePointErrorCode,
) error {
	req, err := newStatusNotificationReq(state, connectorID, status, errorCode)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: StatusNotification.req: %w", station, err)
	}

	action := ocpp16json.ActionStatusNotification

	msgID, err := sendCall(ctx, state, station, action, req)
	if err != nil {
		return err
	}

	state.Stash(pendingKey, &pendingInfo{
		station:     station,
		msgID:       msgID,
		action:      string(action),
		connectorID: connectorID,
	})
	state.Stash(connectorKey(station, connectorID), status)

	return nil
}

// newStatusNotificationReq builds the StatusNotification.req that OCTANE
// sends for a connector, with the given errorCode (OCPP 1.6 section 7.6):
// NoError for a plain status report.
func newStatusNotificationReq(
	state api.State,
	connectorID int,
	status string,
	errorCode ocpp16types.ChargePointErrorCode,
) (statusnotification.Req, error) {
	connector, err := newInteger(fieldConnectorID, connectorID)
	if err != nil {
		return statusnotification.Req{}, err
	}

	timestamp, err := now(state)
	if err != nil {
		return statusnotification.Req{}, err
	}

	req, err := statusnotification.NewReq(statusnotification.ReqFields{
		ConnectorId:     connector,
		ErrorCode:       errorCode,
		Info:            nil,
		Status:          ocpp16types.ChargePointStatus(status),
		Timestamp:       &timestamp,
		VendorId:        nil,
		VendorErrorCode: nil,
	})
	if err != nil {
		return statusnotification.Req{}, fmt.Errorf("build: %w", err)
	}

	return req, nil
}

// csmsAcknowledgesStatus implements:
//
//	the CSMS acknowledges the status within {timeout:duration}
//
// It waits for the CALLRESULT to the preceding StatusNotification CALL and
// reads it as StatusNotification.conf (OCPP 1.6 section 6.48), a message
// with no fields: any field fails the step.
func csmsAcknowledgesStatus(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	timeout := args.Duration("timeout")

	info, conf, err := expectPending[statusnotification.Conf](ctx, state, ocpp16json.ActionStatusNotification, timeout)
	if err != nil {
		return err
	}

	state.Stash(lastPayloadKey, conf)

	state.Logf(
		"station %q received StatusNotification.conf (connector=%d)",
		info.station, info.connectorID,
	)

	return nil
}

// connectorIsInState implements:
//
//	connector {connectorId:int} of station {station:string} is in state {state:string}
//
// It checks the connector status recorded when the preceding
// sendStatusNotification step ran.
func connectorIsInState(
	_ context.Context,
	s api.State,
	args api.Args,
) error {
	connectorID := args.Int("connectorId")
	station := args.String("station")
	expectedState := args.String("state")

	key := connectorKey(station, connectorID)

	val, ok := s.Pop(key)
	if !ok {
		return api.MissingStepError(fmt.Sprintf(
			"ocpp16: connector %d of station %q: no status recorded; "+
				"call sendStatusNotification first",
			connectorID, station,
		))
	}

	// Re-stash so subsequent checks in the same scenario still see the value.
	s.Stash(key, val)

	gotState, ok := val.(string)
	if !ok {
		return fmt.Errorf(
			"ocpp16: connector %d of station %q: state stash has unexpected type %T",
			connectorID,
			station,
			val,
		)
	}

	if gotState != expectedState {
		return fmt.Errorf(
			"ocpp16: connector %d of station %q: want state %q, got %q",
			connectorID, station, expectedState, gotState,
		)
	}

	return nil
}
