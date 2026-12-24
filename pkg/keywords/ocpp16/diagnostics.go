// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

func registerDiagnosticsKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "the CSMS sends GetDiagnostics with location {location:string}" + csmsSendsSuffix,
			Func:    csmsSendsGetDiagnostics,
		},
		{
			Pattern: "station {station:string} responds to GetDiagnostics with fileName {fileName:string}",
			Func:    stationRespondsToGetDiagnostics,
		},
		{
			Pattern: "station {station:string} sends DiagnosticsStatusNotification with status {status:string}",
			Func:    sendDiagnosticsStatus,
		},
		{
			Pattern: "the CSMS acknowledges DiagnosticsStatusNotification within {timeout:duration}",
			Func:    csmsAcknowledgesDiagnosticsStatus,
		},
		{
			Pattern: "station {station:string} sends FirmwareStatusNotification with status {status:string}",
			Func:    sendFirmwareStatus,
		},
		{
			Pattern: "the CSMS acknowledges FirmwareStatusNotification within {timeout:duration}",
			Func:    csmsAcknowledgesFirmwareStatus,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// csmsSendsGetDiagnostics implements:
//
//	the CSMS sends GetDiagnostics with location {location:string} to station {station:string} within {timeout:duration}
//
// It waits for a GetDiagnostics CALL, reads it as GetDiagnostics.req (OCPP
// 1.6 section 6.25), checks location, and stashes the uniqueID for the
// subsequent response keyword.
func csmsSendsGetDiagnostics(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	want := args.String("location")

	req, err := receiveCSMSRequest[getdiagnostics.Req](
		ctx, state, station, ocpp16json.ActionGetDiagnostics, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := req.Location(); got != want {
		return fmt.Errorf("ocpp16: station %q: GetDiagnostics location: want %q, got %q", station, want, got)
	}

	return nil
}

// stationRespondsToGetDiagnostics implements:
//
//	station {station:string} responds to GetDiagnostics with fileName {fileName:string}
//
// It sends a GetDiagnostics.conf (OCPP 1.6 section 6.26) that names the file
// the station will upload.
func stationRespondsToGetDiagnostics(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	fileName, err := ocpp16types.NewCiString255Type(args.String("fileName"))
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetDiagnostics.conf: fileName: %w", station, err)
	}

	conf := getdiagnostics.NewConf(getdiagnostics.ConfFields{FileName: &fileName})

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionGetDiagnostics, conf)
}

// sendDiagnosticsStatus implements:
//
//	station {station:string} sends DiagnosticsStatusNotification with status {status:string}
//
// It sends a DiagnosticsStatusNotification.req (OCPP 1.6 section 4.4) and
// stashes the pending correlation info. A status that is not a
// DiagnosticsStatus (section 7.24) fails the step before anything is sent.
func sendDiagnosticsStatus(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	req, err := diagnosticsstatusnotification.NewReq(diagnosticsstatusnotification.ReqFields{
		Status: ocpp16types.DiagnosticsStatus(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: DiagnosticsStatusNotification.req: %w", station, err)
	}

	return sendPending(ctx, state, station, ocpp16json.ActionDiagnosticsStatusNotification, req)
}

// csmsAcknowledgesDiagnosticsStatus implements:
//
//	the CSMS acknowledges DiagnosticsStatusNotification within {timeout:duration}
//
// It waits for the CALLRESULT to the pending DiagnosticsStatusNotification
// CALL and reads it as DiagnosticsStatusNotification.conf, a message with no
// fields: any field fails the step.
func csmsAcknowledgesDiagnosticsStatus(ctx context.Context, state api.State, args api.Args) error {
	return expectAcknowledgment[diagnosticsstatusnotification.Conf](
		ctx, state, ocpp16json.ActionDiagnosticsStatusNotification, args.Duration("timeout"),
	)
}

// sendFirmwareStatus implements:
//
//	station {station:string} sends FirmwareStatusNotification with status {status:string}
//
// It sends a FirmwareStatusNotification.req (OCPP 1.6 section 4.5) and
// stashes the pending correlation info. A status that is not a
// FirmwareStatus (section 7.25) fails the step before anything is sent.
func sendFirmwareStatus(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	req, err := firmwarestatusnotification.NewReq(firmwarestatusnotification.ReqFields{
		Status: ocpp16types.FirmwareStatus(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: FirmwareStatusNotification.req: %w", station, err)
	}

	return sendPending(ctx, state, station, ocpp16json.ActionFirmwareStatusNotification, req)
}

// csmsAcknowledgesFirmwareStatus implements:
//
//	the CSMS acknowledges FirmwareStatusNotification within {timeout:duration}
//
// It is csmsAcknowledgesDiagnosticsStatus for FirmwareStatusNotification.
func csmsAcknowledgesFirmwareStatus(ctx context.Context, state api.State, args api.Args) error {
	return expectAcknowledgment[firmwarestatusnotification.Conf](
		ctx, state, ocpp16json.ActionFirmwareStatusNotification, args.Duration("timeout"),
	)
}
