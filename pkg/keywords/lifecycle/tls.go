// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/transport"
)

// Smallest key sizes in bits (OCPP 1.6 Security Whitepaper, A00.FR.502 and
// A00.FR.503).
const (
	minRSABits   = 2048
	minECDSABits = 224
)

// csmsPresentsValidCertificate implements:
//
//	the CSMS presents a valid server certificate
//
// It opens a TLS connection to the endpoint for security profile 2 and checks
// the certificate of the CSMS (OCPP 1.6 Security Whitepaper, sections 2.4 and
// 2.6): a CA that the station trusts signed it (A00.FR.307), its key is long
// enough (A00.FR.502, A00.FR.503), it has a serial number (A00.FR.508), and
// its subject names the organization (A00.FR.509) and the domain name of the
// server (A00.FR.510).
func csmsPresentsValidCertificate(ctx context.Context, state api.State, _ api.Args) error {
	connection, err := probe(ctx, state, api.SecurityProfileTLS, tls.VersionTLS12, 0)
	if err != nil {
		return fmt.Errorf("lifecycle: TLS connection to the CSMS: %w", err)
	}

	endpoint, err := url.Parse(state.Security().TLSURL)
	if err != nil {
		return fmt.Errorf("lifecycle: endpoint for security profile 2: %w", err)
	}

	certificate := connection.PeerCertificates[0]
	if err := checkCertificate(certificate, endpoint.Hostname()); err != nil {
		return fmt.Errorf("lifecycle: server certificate of the CSMS: %w", err)
	}

	state.Logf(
		"the CSMS presented a certificate for %q of %q over %s",
		certificate.Subject.CommonName, certificate.Subject.Organization, tls.VersionName(connection.Version),
	)

	return nil
}

// checkCertificate returns every rule that certificate breaks.
func checkCertificate(certificate *x509.Certificate, host string) error {
	var broken []error

	if certificate.SerialNumber == nil || certificate.SerialNumber.Sign() == 0 {
		broken = append(broken, errors.New("no serial number (A00.FR.508)"))
	}

	if len(certificate.Subject.Organization) == 0 {
		broken = append(broken, errors.New("the subject has no organizationName (A00.FR.509)"))
	}

	if name := certificate.Subject.CommonName; !strings.EqualFold(name, host) {
		broken = append(broken, fmt.Errorf("commonName %q, want the domain name %q (A00.FR.510)", name, host))
	}

	return errors.Join(append(broken, checkKeySize(certificate.PublicKey))...)
}

// checkKeySize checks the size of an RSA or elliptic curve key.
func checkKeySize(key any) error {
	switch key := key.(type) {
	case *rsa.PublicKey:
		if bits := key.N.BitLen(); bits < minRSABits {
			return fmt.Errorf("RSA key of %d bits, want at least %d (A00.FR.502)", bits, minRSABits)
		}
	case *ecdsa.PublicKey:
		if bits := key.Curve.Params().BitSize; bits < minECDSABits {
			return fmt.Errorf("elliptic curve key of %d bits, want at least %d (A00.FR.503)", bits, minECDSABits)
		}
	default:
	}

	return nil
}

// csmsSupportsCipherSuite implements:
//
//	the CSMS supports cipher suite {suite:string}
//	the CSMS supports cipher suite {suite:string} with security profile {profile:int}
//
// It opens a TLS 1.2 connection that offers only the named suite, for example
// TLS_RSA_WITH_AES_128_GCM_SHA256. The CSMS supports at least four suites
// (OCPP 1.6 Security Whitepaper, A00.FR.317 for profile 2 and A00.FR.421 for
// profile 3). Without a profile the step uses profile 2.
func csmsSupportsCipherSuite(profileOf profileFunc) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		return checkCipherSuite(ctx, state, profileOf(args), args.String("suite"))
	}
}

func checkCipherSuite(ctx context.Context, state api.State, profile int, name string) error {
	suite, ok := cipherSuite(name)
	if !ok {
		return fmt.Errorf("lifecycle: unknown TLS 1.2 cipher suite %q", name)
	}

	if _, err := probe(ctx, state, profile, tls.VersionTLS12, suite); err != nil {
		return fmt.Errorf("lifecycle: the CSMS does not support cipher suite %s: %w", name, err)
	}

	state.Logf("the CSMS supports cipher suite %s", name)

	return nil
}

// cipherSuite returns the id of a cipher suite. crypto/tls lists the RSA key
// exchange suites as insecure, because they have no forward secrecy, but the
// whitepaper asks a CSMS to support two of them.
func cipherSuite(name string) (uint16, bool) {
	for _, suite := range append(tls.CipherSuites(), tls.InsecureCipherSuites()...) {
		if suite.Name == name {
			return suite.ID, true
		}
	}

	return 0, false
}

// csmsRefusesOldTLS implements:
//
//	the CSMS refuses TLS versions older than 1.2
//	the CSMS refuses TLS versions older than 1.2 with security profile {profile:int}
//
// It first opens a TLS 1.2 connection, to know that the CSMS answers. Then it
// offers only TLS 1.0 and 1.1, and passes when that handshake fails (OCPP 1.6
// Security Whitepaper, A00.FR.312 and A00.FR.314 for profile 2, A00.FR.416 and
// A00.FR.418 for profile 3). Without a profile the step uses profile 2.
func csmsRefusesOldTLS(profileOf profileFunc) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		return checkOldTLS(ctx, state, profileOf(args))
	}
}

func checkOldTLS(ctx context.Context, state api.State, profile int) error {
	if _, err := probe(ctx, state, profile, tls.VersionTLS12, 0); err != nil {
		return fmt.Errorf("lifecycle: TLS 1.2 connection to the CSMS: %w", err)
	}

	connection, err := probe(ctx, state, profile, tls.VersionTLS11, 0)
	if err == nil {
		return fmt.Errorf("lifecycle: the CSMS accepted %s, want TLS 1.2 or newer", tls.VersionName(connection.Version))
	}

	state.Logf("the CSMS refused a client that offers only TLS 1.0 and 1.1: %v", err)

	return nil
}

// profileFunc returns the security profile that a TLS check uses.
type profileFunc func(args api.Args) int

// tlsProfile is the profile of a TLS check that names none.
func tlsProfile(api.Args) int { return api.SecurityProfileTLS }

// namedProfile is the profile that the step names.
func namedProfile(args api.Args) int { return args.Int("profile") }

// probe opens a TLS connection to the endpoint for a security profile. For
// profile 3 it sends the certificate that the operator gave for the run. The
// client offers no version newer than maxVersion, and only suite when it is
// not 0. TLS 1.1 as maxVersion offers TLS 1.0 too.
func probe(
	ctx context.Context,
	state api.State,
	profile int,
	maxVersion, suite uint16,
) (tls.ConnectionState, error) {
	security := state.Security()

	endpoint, err := security.Endpoint(profile, "")
	if err != nil {
		return tls.ConnectionState{}, err //nolint:wrapcheck // the callers say what they check
	}

	config := &tls.Config{
		RootCAs:    security.RootCAs,
		MinVersion: min(maxVersion, tls.VersionTLS12),
		MaxVersion: maxVersion,
	}
	if maxVersion < tls.VersionTLS12 {
		config.MinVersion = tls.VersionTLS10
	}

	if profile == api.SecurityProfileClientCertificate {
		certificate, err := security.Certificate()
		if err != nil {
			return tls.ConnectionState{}, err //nolint:wrapcheck // as above
		}

		sendCertificate(certificate, config)
	}

	if suite != 0 {
		config.CipherSuites = []uint16{suite}
	}

	return transport.ProbeTLS(ctx, endpoint, config) //nolint:wrapcheck // the callers say what they check
}
