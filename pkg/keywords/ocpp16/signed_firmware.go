// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Fields of the signed firmware messages.
const (
	fieldRequestID = "requestId"
	fieldSignature = "signature"
)

func registerSignedFirmwareKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "the operator asks the CSMS to send SignedUpdateFirmware to station {station:string}" +
				" with location {location:string} and signature {signature:string}",
			Func: operatorAsksSignedFirmware,
		},
		{
			Pattern: "the CSMS sends SignedUpdateFirmware with location {location:string}" +
				" and signature {signature:string}" + csmsSendsSuffix,
			Func: csmsSendsSignedUpdateFirmware,
		},
		{
			Pattern: "station {station:string} responds to SignedUpdateFirmware with status {status:string}",
			Func:    stationRespondsToSignedUpdateFirmware,
		},
		{
			Pattern: "station {station:string} sends SignedFirmwareStatusNotification with status {status:string}",
			Func:    sendSignedFirmwareStatus,
		},
		{
			Pattern: "the CSMS acknowledges SignedFirmwareStatusNotification within {timeout:duration}",
			Func:    csmsAcknowledgesSignedFirmwareStatus,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// operatorAsksSignedFirmware implements:
//
//	the operator asks the CSMS to send SignedUpdateFirmware to station {station:string} with location {location:string} and signature {signature:string}
//
// It builds a SignedUpdateFirmware.req (OCPP 1.6 Security Whitepaper section
// 5.21) with OCTANE's test certificate as signingCertificate and the time of
// the step as retrieveDateTime, and asks the CSMS to send it through the
// control contract (ADR 0021). Without a control endpoint it logs the
// operator action for a person.
func operatorAsksSignedFirmware(ctx context.Context, state api.State, args api.Args) error {
	requestID, err := newInteger(fieldRequestID, operatorRequestID)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: SignedUpdateFirmware.req: %w", err)
	}

	retrieve, err := now(state)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: SignedUpdateFirmware.req: %w", err)
	}

	firmware, err := ocpp16types.NewFirmwareType(ocpp16types.FirmwareTypeFields{
		Location:           args.String(fieldLocation),
		RetrieveDateTime:   retrieve,
		InstallDateTime:    nil,
		SigningCertificate: lifecycle.TestCertificate(),
		Signature:          args.String(fieldSignature),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: SignedUpdateFirmware.req: firmware: %w", err)
	}

	req := signedupdatefirmware.NewReq(signedupdatefirmware.ReqFields{
		Retries:       nil,
		RetryInterval: nil,
		RequestId:     requestID,
		Firmware:      firmware,
	})

	return operatorAsksRequest(ctx, state, args.String("station"), ocpp16json.ActionSignedUpdateFirmware, req)
}

// csmsSendsSignedUpdateFirmware implements:
//
//	the CSMS sends SignedUpdateFirmware with location {location:string} and signature {signature:string} to station {station:string} within {timeout:duration}
//
// It waits for a SignedUpdateFirmware CALL and checks firmware.location,
// firmware.signature, and that firmware.signingCertificate is one X.509
// certificate in PEM form (requirement A00.FR.507). It keeps the requestId
// for SignedFirmwareStatusNotification and the uniqueID for the subsequent
// response keyword. OCTANE downloads no file, so it does not verify the
// signature.
func csmsSendsSignedUpdateFirmware(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	req, err := receiveCSMSRequest[signedupdatefirmware.Req](
		ctx, state, station, ocpp16json.ActionSignedUpdateFirmware, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	firmware := req.Firmware()

	for _, field := range []struct{ name, got string }{
		{name: fieldLocation, got: firmware.Location()},
		{name: fieldSignature, got: firmware.Signature()},
	} {
		if want := args.String(field.name); field.got != want {
			return fmt.Errorf(
				"ocpp16: station %q: SignedUpdateFirmware firmware.%s: want %q, got %q",
				station, field.name, want, field.got,
			)
		}
	}

	if _, err := parseCertificate(firmware.SigningCertificate()); err != nil {
		return fmt.Errorf("ocpp16: station %q: SignedUpdateFirmware firmware.signingCertificate: %w", station, err)
	}

	state.Stash(requestIDKey(station, ocpp16json.ActionSignedFirmwareStatusNotification), req.RequestId())

	return nil
}

// stationRespondsToSignedUpdateFirmware implements:
//
//	station {station:string} responds to SignedUpdateFirmware with status {status:string}
//
// It sends a SignedUpdateFirmware.conf (Security Whitepaper section 5.22). A
// status that is not an UpdateFirmwareStatusEnumType (section 6.18) fails
// the step before anything is sent.
func stationRespondsToSignedUpdateFirmware(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	conf, err := signedupdatefirmware.NewConf(signedupdatefirmware.ConfFields{
		Status: ocpp16types.UpdateFirmwareStatusEnumType(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SignedUpdateFirmware.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionSignedUpdateFirmware, conf)
}

// sendSignedFirmwareStatus implements:
//
//	station {station:string} sends SignedFirmwareStatusNotification with status {status:string}
//
// It sends a SignedFirmwareStatusNotification.req (Security Whitepaper
// section 5.19) with the requestId of the last SignedUpdateFirmware.req, and
// stashes the pending correlation info. A status that is not a
// FirmwareStatusEnumType (section 6.8) fails the step before anything is
// sent.
func sendSignedFirmwareStatus(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	requestID, err := lastRequestID(state, station, ocpp16json.ActionSignedFirmwareStatusNotification)
	if err != nil {
		return err
	}

	req, err := signedfirmwarestatusnotification.NewReq(signedfirmwarestatusnotification.ReqFields{
		Status:    ocpp16types.FirmwareStatusEnumType(args.String(fieldStatus)),
		RequestId: &requestID,
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SignedFirmwareStatusNotification.req: %w", station, err)
	}

	return sendPending(ctx, state, station, ocpp16json.ActionSignedFirmwareStatusNotification, req)
}

// csmsAcknowledgesSignedFirmwareStatus implements:
//
//	the CSMS acknowledges SignedFirmwareStatusNotification within {timeout:duration}
//
// It is csmsAcknowledgesDiagnosticsStatus for
// SignedFirmwareStatusNotification.
func csmsAcknowledgesSignedFirmwareStatus(ctx context.Context, state api.State, args api.Args) error {
	return expectAcknowledgment[signedfirmwarestatusnotification.Conf](
		ctx, state, ocpp16json.ActionSignedFirmwareStatusNotification, args.Duration("timeout"),
	)
}
