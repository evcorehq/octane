// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

func registerCertificateRenewalKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "the CSMS sends ExtendedTriggerMessage with requestedMessage {requestedMessage:string}" +
				csmsSendsSuffix,
			Func: csmsSendsExtendedTriggerMessage,
		},
		{
			Pattern: "station {station:string} responds to ExtendedTriggerMessage with status {status:string}",
			Func:    stationRespondsToExtendedTriggerMessage,
		},
		{
			Pattern: "station {station:string} sends SignCertificate for a new key pair",
			Func:    sendSignCertificate,
		},
		{
			Pattern: "the CSMS responds to SignCertificate with status {status:string} within {timeout:duration}",
			Func:    csmsRespondsToSignCertificate,
		},
		{
			Pattern: "the CSMS sends CertificateSigned with the signed certificate" + csmsSendsSuffix,
			Func:    csmsSendsCertificateSigned,
		},
		{
			Pattern: "station {station:string} responds to CertificateSigned with status {status:string}",
			Func:    stationRespondsToCertificateSigned,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// csmsSendsExtendedTriggerMessage implements:
//
//	the CSMS sends ExtendedTriggerMessage with requestedMessage {requestedMessage:string} to station {station:string} within {timeout:duration}
//
// It waits for an ExtendedTriggerMessage CALL (OCPP 1.6 Security Whitepaper
// section 5.5), checks requestedMessage and that there is no connectorId, and
// stashes the uniqueID for the subsequent response keyword.
func csmsSendsExtendedTriggerMessage(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	want := args.String(fieldRequestedMessage)

	req, err := receiveCSMSRequest[extendedtriggermessage.Req](
		ctx, state, station, ocpp16json.ActionExtendedTriggerMessage, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := req.RequestedMessage().String(); got != want {
		return fmt.Errorf(
			"ocpp16: station %q: ExtendedTriggerMessage requestedMessage: want %q, got %q", station, want, got,
		)
	}

	if connector := req.ConnectorId(); connector != nil {
		return fmt.Errorf(
			"ocpp16: station %q: ExtendedTriggerMessage connectorId: want none, got %d", station, connector.Value(),
		)
	}

	return nil
}

// stationRespondsToExtendedTriggerMessage implements:
//
//	station {station:string} responds to ExtendedTriggerMessage with status {status:string}
//
// It sends an ExtendedTriggerMessage.conf (Security Whitepaper section 5.6).
// A status that is not a TriggerMessageStatusEnumType (section 6.17) fails
// the step before anything is sent.
func stationRespondsToExtendedTriggerMessage(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	conf, err := extendedtriggermessage.NewConf(extendedtriggermessage.ConfFields{
		Status: ocpp16types.TriggerMessageStatusEnumType(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: ExtendedTriggerMessage.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionExtendedTriggerMessage, conf)
}

// sendSignCertificate implements:
//
//	station {station:string} sends SignCertificate for a new key pair
//
// It generates an ECDSA key pair and sends a SignCertificate.req (Security
// Whitepaper section 5.17) with a Certificate Signing Request in PEM form
// (requirement A02.FR.03). Its subject is the one of the certificate that the
// operator gave for the run (A02.FR.13). The private key stays in the state
// of the story (A02.FR.05). Without a station certificate the story ends as
// skipped (ADR 0028).
func sendSignCertificate(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	csr, err := lifecycle.NewSigningRequest(state, station)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SignCertificate.req: %w", station, err)
	}

	req, err := signcertificate.NewReq(signcertificate.ReqFields{Csr: csr})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SignCertificate.req: %w", station, err)
	}

	return sendPending(ctx, state, station, ocpp16json.ActionSignCertificate, req)
}

// csmsRespondsToSignCertificate implements:
//
//	the CSMS responds to SignCertificate with status {status:string} within {timeout:duration}
//
// It waits for the SignCertificate.conf (Security Whitepaper section 5.18)
// that answers the last SignCertificate.req, and checks its status. The CSMS
// may send CertificateSigned before it answers: OCPP-J 1.6 section 4.1.1
// allows one Call in each direction.
func csmsRespondsToSignCertificate(ctx context.Context, state api.State, args api.Args) error {
	action := ocpp16json.ActionSignCertificate

	info, ok := popPending(state)
	if !ok || info.action != string(action) {
		return fmt.Errorf("ocpp16: no pending %s; send one first", action)
	}

	conf, err := expectConfirmation[signcertificate.Conf](
		ctx, state, info.station, info.msgID, action, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got, want := conf.Status().String(), args.String(fieldStatus); got != want {
		return fmt.Errorf("ocpp16: station %q: SignCertificate.conf status: want %q, got %q", info.station, want, got)
	}

	return nil
}

// csmsSendsCertificateSigned implements:
//
//	the CSMS sends CertificateSigned with the signed certificate to station {station:string} within {timeout:duration}
//
// It waits for a CertificateSigned CALL (Security Whitepaper section 5.1) and
// checks the certificate as a station does (requirement A02.FR.06): PEM form,
// the public key of the last SignCertificate.req, the subject of the station
// and the validity period. It keeps the certificate for the keyword that
// switches to it, and the uniqueID for the subsequent response keyword.
func csmsSendsCertificateSigned(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	req, err := receiveCSMSRequest[certificatesigned.Req](
		ctx, state, station, ocpp16json.ActionCertificateSigned, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if err := lifecycle.KeepSignedCertificate(state, station, req.CertificateChain()); err != nil {
		return fmt.Errorf("ocpp16: station %q: CertificateSigned certificateChain: %w", station, err)
	}

	return nil
}

// stationRespondsToCertificateSigned implements:
//
//	station {station:string} responds to CertificateSigned with status {status:string}
//
// It sends a CertificateSigned.conf (Security Whitepaper section 5.2). A
// status that is not a CertificateSignedStatusEnumType (section 6.2) fails
// the step before anything is sent.
func stationRespondsToCertificateSigned(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	conf, err := certificatesigned.NewConf(certificatesigned.ConfFields{
		Status: ocpp16types.CertificateSignedStatusEnumType(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: CertificateSigned.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionCertificateSigned, conf)
}
