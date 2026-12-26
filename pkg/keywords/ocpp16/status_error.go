// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// patternStatusWithErrorCode is the step text of sendStatusNotificationWithError.
const patternStatusWithErrorCode = "station {station:string} sends StatusNotification for connector" +
	" {connectorId:int} with status {status:string} and errorCode {errorCode:string}"

func registerStatusErrorKeywords() {
	registerKeyword(api.Keyword{
		Pattern: patternStatusWithErrorCode,
		Func:    sendStatusNotificationWithError,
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

	pointError, err := ocpp16types.ParseChargePointErrorCode(errorCode)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: StatusNotification.req errorCode: %w", station, err)
	}

	if err := reportStatus(ctx, state, station, connectorID, status, pointError); err != nil {
		return err
	}

	state.Logf(
		"station %q sent StatusNotification connector=%d status=%q errorCode=%q",
		station, connectorID, status, errorCode,
	)

	return nil
}
