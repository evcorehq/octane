// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// patternStatusWithErrorCode is the step text of sendStatusNotificationWithError.
const patternStatusWithErrorCode = "station {station:string} sends StatusNotification for connector" +
	" {connectorId:int} with status {status:string} and errorCode {errorCode:string}"

func registerStatusErrorKeywords() {
	registry.Register(api.Keyword{
		Pattern:     patternStatusWithErrorCode,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendStatusNotificationWithError,
	})
}

// sendStatusNotificationWithError implements:
//
//	station {station:string} sends StatusNotification for connector {connectorId:int}
//	with status {status:string} and errorCode {errorCode:string}
//
// It sends a StatusNotification.req (OCPP 1.6 sections 4.9 and 6.47) that
// reports an error: errorCode is a ChargePointErrorCode (section 7.6),
// such as ConnectorLockFailure, and status a ChargePointStatus (section
// 7.7), usually Faulted. The step "the CSMS acknowledges the status
// within ..." waits for the answer.
func sendStatusNotificationWithError(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	connectorID := args.Int(fieldConnectorID)
	status := args.String("status")
	errorCode := args.String("errorCode")

	req, err := newStatusNotificationReq(state, connectorID, status, errorCode)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: StatusNotification.req: %w", station, err)
	}

	action := ocpp16json.ActionStatusNotification
	msgID := nextMsgID(state, station, string(action))

	if err := sendRequest(ctx, state, station, msgID, action, req); err != nil {
		return err
	}

	state.Stash(pendingKey, &pendingInfo{
		station:         station,
		msgID:           msgID,
		action:          string(action),
		connectorID:     connectorID,
		connectorStatus: status,
	})
	state.Stash(connectorKey(station, connectorID), status)

	state.Logf(
		"station %q sent StatusNotification connector=%d status=%q errorCode=%q",
		station, connectorID, status, errorCode,
	)

	return nil
}

// newStatusNotificationReq builds the request with the time of the
// injected clock as its timestamp.
func newStatusNotificationReq(
	state api.State,
	connectorID int,
	status, errorCode string,
) (statusnotification.Req, error) {
	connector, err := ocpp16types.NewInteger(connectorID)
	if err != nil {
		return statusnotification.Req{}, fmt.Errorf("connectorId: %w", err)
	}

	pointStatus, err := ocpp16types.ParseChargePointStatus(status)
	if err != nil {
		return statusnotification.Req{}, fmt.Errorf("status: %w", err)
	}

	pointError, err := ocpp16types.ParseChargePointErrorCode(errorCode)
	if err != nil {
		return statusnotification.Req{}, fmt.Errorf("errorCode: %w", err)
	}

	timestamp, err := ocpp16types.NewDateTime(state.Now().UTC().Format(iso8601SecondFormat))
	if err != nil {
		return statusnotification.Req{}, fmt.Errorf("timestamp: %w", err)
	}

	return statusnotification.NewReq(statusnotification.ReqFields{
		ConnectorId: connector,
		ErrorCode:   pointError,
		Status:      pointStatus,
		Timestamp:   &timestamp,
	})
}
