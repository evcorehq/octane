// SPDX-License-Identifier: MIT

package lifecycle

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
	"math/big"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

var (
	errNoNewKey = api.MissingStepError(
		"no new key pair; the station sends a Certificate Signing Request first",
	)
	errNoSignedCertificate = api.MissingStepError(
		"no signed certificate; the CSMS sends the signed certificate first",
	)
	errNoCertificateChain = errors.New("want X.509 certificates in PEM form, the one of the station first")
	errOtherKey           = errors.New("want a certificate for the public key of the Certificate Signing Request")
	errOtherSubject       = errors.New("want the commonName and the organizationName of the station")
	errNotValidNow        = errors.New("want a certificate that is valid now")
)

func registerRenewalKeywords(version api.OCPPVersion) {
	registry.Register(api.Keyword{
		Pattern:     "station {station:string} switches to the signed certificate",
		Layer:       api.LayerDomain,
		OCPPVersion: version,
		Func:        stationSwitchesCertificate,
	})
}

// NewSigningRequest generates an ECDSA key pair for the station and returns a
// Certificate Signing Request in PEM form. Its subject is the one of the
// certificate that the operator gave for the run. The private key stays in the
// state of the story. Without a station certificate the error wraps
// [api.ErrNotSupported], and the story ends as skipped (ADR 0028).
func NewSigningRequest(state api.State, station string) (string, error) {
	current, err := state.Security().Certificate()
	if err != nil {
		return "", err //nolint:wrapcheck // the caller adds the station and the message
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("new key pair: %w", err)
	}

	csr, err := signingRequest(key, current.Leaf.Subject)
	if err != nil {
		return "", err
	}

	state.Stash(newKeyKey(station), key)

	return csr, nil
}

// KeepSignedCertificate checks chain, the certificates in PEM form that the
// CSMS sent, as a station does (A02.FR.06): the public key of the last
// [NewSigningRequest], the subject of the station and the validity period. It
// keeps the certificate for the step that switches to it.
func KeepSignedCertificate(state api.State, station, chain string) error {
	value, _ := state.Pop(newKeyKey(station))

	key, ok := value.(*ecdsa.PrivateKey)
	if !ok {
		return errNoNewKey
	}

	certificate, err := signedCertificate(state, chain, key)
	if err != nil {
		return err
	}

	state.Stash(signedCertificateKey(station), certificate)

	return nil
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

// signedCertificate reads chain and checks that its first certificate is a
// valid one for key and for the station of the run.
func signedCertificate(state api.State, chain string, key *ecdsa.PrivateKey) (*tls.Certificate, error) {
	current, err := state.Security().Certificate()
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller adds the station and the field
	}

	certificates, err := ParseCertificates(chain)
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

// ErrNoCertificate is returned for a value that is not one X.509 certificate
// in PEM form (requirement A00.FR.507).
var ErrNoCertificate = errors.New("want one X.509 certificate in PEM form")

// ParseCertificate reads one X.509 certificate in PEM form. Its errors wrap
// [ErrNoCertificate].
func ParseCertificate(text string) (*x509.Certificate, error) {
	certificates, err := ParseCertificates(text)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoCertificate, err)
	}

	if len(certificates) != 1 {
		return nil, fmt.Errorf("%w, got %d", ErrNoCertificate, len(certificates))
	}

	return certificates[0], nil
}

// ParseCertificates reads one or more X.509 certificates in PEM form. A damaged
// block is an error, also when a good one follows it.
func ParseCertificates(chain string) ([]*x509.Certificate, error) {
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

	// pem.Decode skips a block that it cannot read, so only the number of the
	// blocks shows that each one is in the result.
	if len(certificates) == 0 || len(certificates) != strings.Count(chain, "-----BEGIN ") {
		return nil, errNoCertificateChain
	}

	return certificates, nil
}

// stationSwitchesCertificate implements:
//
//	station {station:string} switches to the signed certificate
//
// From now on the station connects with the certificate of the last
// CertificateSigned (requirement A02.FR.08).
func stationSwitchesCertificate(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	value, _ := state.Pop(signedCertificateKey(station))

	certificate, ok := value.(*tls.Certificate)
	if !ok {
		return fmt.Errorf("lifecycle: station %q: %w", station, errNoSignedCertificate)
	}

	SetStationCertificate(state, station, certificate)

	return nil
}

// unknownCertificate returns a certificate with subject that its own key
// signed, so that no CSMS trusts it.
func unknownCertificate(subject pkix.Name) (*tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("new key pair: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      subject,
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		return nil, fmt.Errorf("unknown certificate: %w", err)
	}

	return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// newKeyKey returns the per-station stash key of the private key whose public
// key the station asked the CSMS to certify.
func newKeyKey(station string) string {
	return "lifecycle:new_key:" + station
}

// signedCertificateKey returns the per-station stash key of a certificate
// that the station has received and does not use yet.
func signedCertificateKey(station string) string {
	return "lifecycle:signed_certificate:" + station
}
