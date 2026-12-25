// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/logstatusnotification"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Arguments of the log and firmware keywords.
const (
	fieldLogType  = "logType"
	fieldLocation = "location"
	fieldFilename = "filename"
)

// operatorRequestID is the requestId of the requests that the operator asks
// for. The keywords for the station repeat the requestId on the wire.
const operatorRequestID = 1

// errNoRequestID is returned by the status notification keywords when the
// CSMS sent no request to report on.
var errNoRequestID = errors.New("the CSMS sent no request in this story whose requestId the station can repeat")

func registerSecurityLogKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "the operator asks the CSMS to send GetLog to station {station:string}" +
				" with logType {logType:string} and location {location:string}",
			Func: operatorAsksLog,
		},
		{
			Pattern: "the CSMS sends GetLog with logType {logType:string} and location {location:string}" +
				csmsSendsSuffix,
			Func: csmsSendsGetLog,
		},
		{
			Pattern: "station {station:string} responds to GetLog with status {status:string}" +
				" and filename {filename:string}",
			Func: stationRespondsToGetLog,
		},
		{
			Pattern: "station {station:string} sends LogStatusNotification with status {status:string}",
			Func:    sendLogStatus,
		},
		{
			Pattern: "the CSMS acknowledges LogStatusNotification within {timeout:duration}",
			Func:    csmsAcknowledgesLogStatus,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// operatorAsksLog implements:
//
//	the operator asks the CSMS to send GetLog to station {station:string} with logType {logType:string} and location {location:string}
//
// It builds a GetLog.req (OCPP 1.6 Security Whitepaper section 5.9) that
// asks the station to upload the log to location, and asks the CSMS to send
// it through the control contract (ADR 0021). Without a control endpoint it
// logs the operator action for a person.
func operatorAsksLog(ctx context.Context, state api.State, args api.Args) error {
	requestID, err := newInteger(fieldRequestID, operatorRequestID)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: GetLog.req: %w", err)
	}

	parameters, err := ocpp16types.NewLogParametersType(ocpp16types.LogParametersTypeFields{
		RemoteLocation:  args.String(fieldLocation),
		OldestTimestamp: nil,
		LatestTimestamp: nil,
	})
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: GetLog.req: log: %w", err)
	}

	req, err := getlog.NewReq(getlog.ReqFields{
		LogType:       ocpp16types.LogEnumType(args.String(fieldLogType)),
		RequestId:     requestID,
		Retries:       nil,
		RetryInterval: nil,
		Log:           parameters,
	})
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: GetLog.req: %w", err)
	}

	return operatorAsksRequest(ctx, state, args.String("station"), ocpp16json.ActionGetLog, req)
}

// csmsSendsGetLog implements:
//
//	the CSMS sends GetLog with logType {logType:string} and location {location:string} to station {station:string} within {timeout:duration}
//
// It waits for a GetLog CALL, checks logType and log.remoteLocation, and
// keeps the requestId for LogStatusNotification and the uniqueID for the
// subsequent response keyword.
func csmsSendsGetLog(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	req, err := receiveCSMSRequest[getlog.Req](
		ctx, state, station, ocpp16json.ActionGetLog, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got, want := req.LogType().String(), args.String(fieldLogType); got != want {
		return fmt.Errorf("ocpp16: station %q: GetLog logType: want %q, got %q", station, want, got)
	}

	if got, want := req.Log().RemoteLocation(), args.String(fieldLocation); got != want {
		return fmt.Errorf("ocpp16: station %q: GetLog log.remoteLocation: want %q, got %q", station, want, got)
	}

	state.Stash(requestIDKey(station, ocpp16json.ActionLogStatusNotification), req.RequestId())

	return nil
}

// stationRespondsToGetLog implements:
//
//	station {station:string} responds to GetLog with status {status:string} and filename {filename:string}
//
// It sends a GetLog.conf (Security Whitepaper section 5.10) that names the
// file the station will upload. A status that is not a LogStatusEnumType
// (section 6.15) fails the step before anything is sent.
func stationRespondsToGetLog(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	filename := args.String(fieldFilename)

	conf, err := getlog.NewConf(getlog.ConfFields{
		Status:   ocpp16types.LogStatusEnumType(args.String(fieldStatus)),
		Filename: &filename,
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetLog.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionGetLog, conf)
}

// sendLogStatus implements:
//
//	station {station:string} sends LogStatusNotification with status {status:string}
//
// It sends a LogStatusNotification.req (Security Whitepaper section 5.13)
// with the requestId of the last GetLog.req, and stashes the pending
// correlation info. A status that is not an UploadLogStatusEnumType (section
// 6.19) fails the step before anything is sent.
func sendLogStatus(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	requestID, err := lastRequestID(state, station, ocpp16json.ActionLogStatusNotification)
	if err != nil {
		return err
	}

	req, err := logstatusnotification.NewReq(logstatusnotification.ReqFields{
		Status:    ocpp16types.UploadLogStatusEnumType(args.String(fieldStatus)),
		RequestId: &requestID,
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: LogStatusNotification.req: %w", station, err)
	}

	return sendPending(ctx, state, station, ocpp16json.ActionLogStatusNotification, req)
}

// csmsAcknowledgesLogStatus implements:
//
//	the CSMS acknowledges LogStatusNotification within {timeout:duration}
//
// It is csmsAcknowledgesDiagnosticsStatus for LogStatusNotification.
func csmsAcknowledgesLogStatus(ctx context.Context, state api.State, args api.Args) error {
	return expectAcknowledgment[logstatusnotification.Conf](
		ctx, state, ocpp16json.ActionLogStatusNotification, args.Duration("timeout"),
	)
}

// lastRequestID returns the requestId that the status notification of action
// repeats, and leaves it for the next notification.
func lastRequestID(state api.State, station string, action ocpp16json.Action) (ocpp16types.Integer, error) {
	key := requestIDKey(station, action)

	value, ok := state.Pop(key)
	if !ok {
		return ocpp16types.Integer{}, fmt.Errorf("ocpp16: station %q: %s: %w", station, action, errNoRequestID)
	}

	state.Stash(key, value)

	requestID, ok := value.(ocpp16types.Integer)
	if !ok {
		return ocpp16types.Integer{}, fmt.Errorf("ocpp16: station %q: %s: %w", station, action, errNoRequestID)
	}

	return requestID, nil
}

// requestIDKey returns the per-station stash key of the requestId that the
// status notification of action repeats.
func requestIDKey(station string, action ocpp16json.Action) string {
	return fmt.Sprintf("ocpp16:request_id:%s:%s", station, action)
}
