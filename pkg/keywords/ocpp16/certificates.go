// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Arguments of the certificate keywords.
const (
	fieldCertificateType = "certificateType"
	argAlgorithm         = "algorithm"
)

// errOtherCertificate is returned when the CSMS sends another certificate
// than the operator step asked for.
var errOtherCertificate = errors.New("want the certificate of the operator step, got another one")

func registerCertificateKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "the operator asks the CSMS to send InstallCertificate to station {station:string}" +
				" with certificateType {certificateType:string}",
			Func: operatorInstallsCertificate,
		},
		{
			Pattern: "the CSMS sends InstallCertificate with certificateType {certificateType:string}" + csmsSendsSuffix,
			Func:    csmsSendsInstallCertificate,
		},
		{
			Pattern: "station {station:string} responds to InstallCertificate with status {status:string}",
			Func:    stationRespondsToInstallCertificate,
		},
		{
			Pattern: "the CSMS sends GetInstalledCertificateIds with certificateType {certificateType:string}" +
				csmsSendsSuffix,
			Func: csmsSendsGetInstalledCertificateIDs,
		},
		{
			Pattern: "station {station:string} responds to GetInstalledCertificateIds" +
				" with the installed certificate hashed with {algorithm:string}",
			Func: stationReportsInstalledCertificate,
		},
		{
			Pattern: "the operator asks the CSMS to send DeleteCertificate to station {station:string}" +
				" for the installed certificate hashed with {algorithm:string}",
			Func: operatorDeletesCertificate,
		},
		{
			Pattern: "the CSMS sends DeleteCertificate for the installed certificate hashed with {algorithm:string}" +
				csmsSendsSuffix,
			Func: csmsSendsDeleteCertificate,
		},
		{
			Pattern: "station {station:string} responds to DeleteCertificate with status {status:string}",
			Func:    stationRespondsToDeleteCertificate,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// operatorInstallsCertificate implements:
//
//	the operator asks the CSMS to send InstallCertificate to station {station:string} with certificateType {certificateType:string}
//
// It builds an InstallCertificate.req (OCPP 1.6 Security Whitepaper section
// 5.11) with a test root certificate that OCTANE holds, and asks the CSMS to
// send it through the control contract (ADR 0021). Without a control
// endpoint it logs the operator action for a person.
func operatorInstallsCertificate(ctx context.Context, state api.State, args api.Args) error {
	req, err := installcertificate.NewReq(installcertificate.ReqFields{
		CertificateType: ocpp16types.CertificateUseEnumType(args.String(fieldCertificateType)),
		Certificate:     lifecycle.TestCertificate(),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: InstallCertificate.req: %w", err)
	}

	return operatorAsksRequest(ctx, state, args.String("station"), ocpp16json.ActionInstallCertificate, req)
}

// csmsSendsInstallCertificate implements:
//
//	the CSMS sends InstallCertificate with certificateType {certificateType:string} to station {station:string} within {timeout:duration}
//
// It waits for an InstallCertificate CALL, checks certificateType, and checks
// that certificate is one X.509 certificate in PEM form (requirement
// A00.FR.507). With a control endpoint it must be the certificate of the
// operator step; a person may choose another one. The keyword keeps the
// certificate for the keywords for "the installed certificate", and the
// uniqueID for the subsequent response keyword.
func csmsSendsInstallCertificate(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	want := args.String(fieldCertificateType)

	req, err := receiveCSMSRequest[installcertificate.Req](
		ctx, state, station, ocpp16json.ActionInstallCertificate, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := req.CertificateType().String(); got != want {
		return fmt.Errorf("ocpp16: station %q: InstallCertificate certificateType: want %q, got %q", station, want, got)
	}

	certificate, err := parseCertificate(req.Certificate())
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: InstallCertificate certificate: %w", station, err)
	}

	if state.Control() != nil {
		asked, err := parseCertificate(lifecycle.TestCertificate())
		if err != nil || !certificate.Equal(asked) {
			return fmt.Errorf("ocpp16: station %q: InstallCertificate certificate: %w", station, errOtherCertificate)
		}
	}

	state.Stash(installedCertificateKey(station), certificate)

	return nil
}

// stationRespondsToInstallCertificate implements:
//
//	station {station:string} responds to InstallCertificate with status {status:string}
//
// It sends an InstallCertificate.conf (Security Whitepaper section 5.12). A
// status that is not a CertificateStatusEnumType (section 6.3) fails the
// step before anything is sent.
func stationRespondsToInstallCertificate(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	conf, err := installcertificate.NewConf(installcertificate.ConfFields{
		Status: ocpp16types.CertificateStatusEnumType(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: InstallCertificate.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionInstallCertificate, conf)
}

// csmsSendsGetInstalledCertificateIDs implements:
//
//	the CSMS sends GetInstalledCertificateIds with certificateType {certificateType:string} to station {station:string} within {timeout:duration}
//
// It waits for a GetInstalledCertificateIds CALL (Security Whitepaper
// section 5.7), checks certificateType, and stashes the uniqueID for the
// subsequent response keyword.
func csmsSendsGetInstalledCertificateIDs(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	want := args.String(fieldCertificateType)

	req, err := receiveCSMSRequest[getinstalledcertificateids.Req](
		ctx, state, station, ocpp16json.ActionGetInstalledCertificateIds, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := req.CertificateType().String(); got != want {
		return fmt.Errorf(
			"ocpp16: station %q: GetInstalledCertificateIds certificateType: want %q, got %q", station, want, got,
		)
	}

	return nil
}

// stationReportsInstalledCertificate implements:
//
//	station {station:string} responds to GetInstalledCertificateIds with the installed certificate hashed with {algorithm:string}
//
// It sends a GetInstalledCertificateIds.conf (Security Whitepaper section
// 5.8) with the status Accepted and one certificate: the last one that the
// CSMS installed in this story, or OCTANE's test root certificate. An
// algorithm that is not a HashAlgorithmEnumType (section 6.12) fails the
// step before anything is sent.
func stationReportsInstalledCertificate(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	hash, err := hashInstalledCertificate(state, station, args.String(argAlgorithm))
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetInstalledCertificateIds.conf: %w", station, err)
	}

	conf, err := getinstalledcertificateids.NewConf(getinstalledcertificateids.ConfFields{
		Status:              ocpp16types.GetInstalledCertificateStatusEnumTypeAccepted,
		CertificateHashData: []ocpp16types.CertificateHashDataType{hash},
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetInstalledCertificateIds.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionGetInstalledCertificateIds, conf)
}

// operatorDeletesCertificate implements:
//
//	the operator asks the CSMS to send DeleteCertificate to station {station:string} for the installed certificate hashed with {algorithm:string}
//
// It builds a DeleteCertificate.req (Security Whitepaper section 5.3) for
// the certificate that the station reports, and asks the CSMS to send it
// through the control contract (ADR 0021). Without a control endpoint it
// logs the operator action for a person.
func operatorDeletesCertificate(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	hash, err := hashInstalledCertificate(state, station, args.String(argAlgorithm))
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: DeleteCertificate.req: %w", err)
	}

	req, err := deletecertificate.NewReq(deletecertificate.ReqFields{CertificateHashData: hash})
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: DeleteCertificate.req: %w", err)
	}

	return operatorAsksRequest(ctx, state, station, ocpp16json.ActionDeleteCertificate, req)
}

// csmsSendsDeleteCertificate implements:
//
//	the CSMS sends DeleteCertificate for the installed certificate hashed with {algorithm:string} to station {station:string} within {timeout:duration}
//
// It waits for a DeleteCertificate CALL and checks all four fields of
// certificateHashData. The CSMS must use the hashAlgorithm that the station
// reported (requirement M04.FR.07).
func csmsSendsDeleteCertificate(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	want, err := hashInstalledCertificate(state, station, args.String(argAlgorithm))
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: DeleteCertificate: %w", station, err)
	}

	req, err := receiveCSMSRequest[deletecertificate.Req](
		ctx, state, station, ocpp16json.ActionDeleteCertificate, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := req.CertificateHashData(); !equalCertificateHash(got, want) {
		return fmt.Errorf(
			"ocpp16: station %q: DeleteCertificate certificateHashData: want %v, got %v", station, want, got,
		)
	}

	return nil
}

// stationRespondsToDeleteCertificate implements:
//
//	station {station:string} responds to DeleteCertificate with status {status:string}
//
// It sends a DeleteCertificate.conf (Security Whitepaper section 5.4). A
// status that is not a DeleteCertificateStatusEnumType (section 6.7) fails
// the step before anything is sent.
func stationRespondsToDeleteCertificate(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	conf, err := deletecertificate.NewConf(deletecertificate.ConfFields{
		Status: ocpp16types.DeleteCertificateStatusEnumType(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: DeleteCertificate.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionDeleteCertificate, conf)
}
