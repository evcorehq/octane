// SPDX-License-Identifier: MIT

package ocpp16

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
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

var (
	errNoNewKey = errors.New(
		"no new key pair; call 'station {station} sends SignCertificate for a new key pair' first",
	)
	errNoSignedCertificate = errors.New(
		"no signed certificate; call 'the CSMS sends CertificateSigned with the signed certificate' first",
	)
	errNoCertificateChain = errors.New("want X.509 certificates in PEM form, the one of the station first")
	errOtherKey           = errors.New("want a certificate for the public key of the Certificate Signing Request")
	errOtherSubject       = errors.New("want the commonName and the organizationName of the station")
	errNotValidNow        = errors.New("want a certificate that is valid now")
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
		{
			Pattern: "station {station:string} switches to the signed certificate",
			Func:    stationSwitchesCertificate,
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

	current, err := state.Security().Certificate()
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SignCertificate.req: %w", station, err)
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: new key pair: %w", station, err)
	}

	csr, err := signingRequest(key, current.Leaf.Subject)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SignCertificate.req: %w", station, err)
	}

	req, err := signcertificate.NewReq(signcertificate.ReqFields{Csr: csr})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SignCertificate.req: %w", station, err)
	}

	state.Stash(newKeyKey(station), key)

	return sendPending(ctx, state, station, ocpp16json.ActionSignCertificate, req)
}

// signingRequest returns a Certificate Signing Request (RFC 2986) in PEM form
// for the public key of key, with the serial number and the owner of the
// station in subject.
func signingRequest(key *ecdsa.PrivateKey, subject pkix.Name) (string, error) {
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{
		Subject: pkix.Name{CommonName: subject.CommonName, Organization: subject.Organization},
	}, key)
	if err != nil {
		return "", fmt.Errorf("certificate signing request: %w", err)
	}

	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der})), nil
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

	value, _ := state.Pop(newKeyKey(station))

	key, ok := value.(*ecdsa.PrivateKey)
	if !ok {
		return fmt.Errorf("ocpp16: station %q: %w", station, errNoNewKey)
	}

	req, err := receiveCSMSRequest[certificatesigned.Req](
		ctx, state, station, ocpp16json.ActionCertificateSigned, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	certificate, err := signedCertificate(state, req.CertificateChain(), key)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: CertificateSigned certificateChain: %w", station, err)
	}

	state.Stash(signedCertificateKey(station), certificate)

	return nil
}

// signedCertificate reads chain and checks that its first certificate is a
// valid one for key and for the station of the run.
func signedCertificate(state api.State, chain string, key *ecdsa.PrivateKey) (*tls.Certificate, error) {
	current, err := state.Security().Certificate()
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller adds the station and the field
	}

	certificates, err := parseCertificateChain(chain)
	if err != nil {
		return nil, err
	}

	leaf := certificates[0]
	now := state.Now()

	switch {
	case !key.PublicKey.Equal(leaf.PublicKey):
		return nil, errOtherKey
	case !sameStation(leaf.Subject, current.Leaf.Subject):
		return nil, fmt.Errorf("%w: got %s", errOtherSubject, leaf.Subject)
	case now.Before(leaf.NotBefore) || now.After(leaf.NotAfter):
		return nil, fmt.Errorf("%w: got %s to %s", errNotValidNow, leaf.NotBefore, leaf.NotAfter)
	}

	signed := &tls.Certificate{PrivateKey: key, Leaf: leaf}
	for _, certificate := range certificates {
		signed.Certificate = append(signed.Certificate, certificate.Raw)
	}

	return signed, nil
}

// sameStation reports whether got names the serial number and the owner of
// the station that want names (requirements A00.FR.404 and A00.FR.405).
func sameStation(got, want pkix.Name) bool {
	return got.CommonName == want.CommonName &&
		len(got.Organization) > 0 && got.Organization[0] == want.Organization[0]
}

// parseCertificateChain reads one or more X.509 certificates in PEM form.
func parseCertificateChain(chain string) ([]*x509.Certificate, error) {
	var certificates []*x509.Certificate

	rest := bytes.TrimSpace([]byte(chain))
	for len(rest) > 0 {
		var block *pem.Block

		block, rest = pem.Decode(rest)
		if block == nil || block.Type != "CERTIFICATE" {
			return nil, errNoCertificateChain
		}

		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errNoCertificateChain, err)
		}

		certificates = append(certificates, certificate)
		rest = bytes.TrimSpace(rest)
	}

	if len(certificates) == 0 {
		return nil, errNoCertificateChain
	}

	return certificates, nil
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

// stationSwitchesCertificate implements:
//
//	station {station:string} switches to the signed certificate
//
// From now on the station connects with the certificate of the last
// CertificateSigned.req (requirement A02.FR.08).
func stationSwitchesCertificate(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	value, _ := state.Pop(signedCertificateKey(station))

	certificate, ok := value.(*tls.Certificate)
	if !ok {
		return fmt.Errorf("ocpp16: station %q: %w", station, errNoSignedCertificate)
	}

	lifecycle.SetStationCertificate(state, station, certificate)

	return nil
}

// newKeyKey returns the per-station stash key of the private key whose public
// key the station asked the CSMS to certify.
func newKeyKey(station string) string {
	return "ocpp16:new_key:" + station
}

// signedCertificateKey returns the per-station stash key of a certificate
// that the station has received and does not use yet.
func signedCertificateKey(station string) string {
	return "ocpp16:signed_certificate:" + station
}
