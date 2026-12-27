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
	"net"
	"net/url"
	"slices"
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
// It opens a TLS connection to each endpoint for security profile 2 and checks
// the certificate of the CSMS (OCPP 1.6 Security Whitepaper, sections 2.4 and
// 2.6): a CA that the station trusts signed it (A00.FR.307), its key is long
// enough (A00.FR.502, A00.FR.503), it has a serial number (A00.FR.508), and
// its subject names the organization (A00.FR.509) and the domain name of the
// server (A00.FR.510), or another address of the CSMS that is in the
// subjectAltName next to it (note at A00.FR.511).
func csmsPresentsValidCertificate(ctx context.Context, state api.State, _ api.Args) error {
	endpoints, err := tlsEndpoints(state.Security(), api.SecurityProfileTLS)
	if err != nil {
		return fmt.Errorf("lifecycle: TLS connection to the CSMS: %w", err)
	}

	for _, endpoint := range endpoints {
		if err := checkServerCertificate(ctx, state, endpoint); err != nil {
			return err
		}
	}

	return nil
}

// checkServerCertificate checks the certificate that the CSMS presents at
// endpoint for security profile 2.
func checkServerCertificate(ctx context.Context, state api.State, endpoint string) error {
	connection, err := probe(ctx, state, api.SecurityProfileTLS, endpoint, tls.VersionTLS12, 0)
	if err != nil {
		return fmt.Errorf("lifecycle: TLS connection to %s: %w", endpoint, err)
	}

	parsed, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("lifecycle: endpoint for security profile 2: %w", err)
	}

	certificate := connection.PeerCertificates[0]
	if err := checkCertificate(certificate, parsed.Hostname()); err != nil {
		return fmt.Errorf("lifecycle: server certificate at %s: %w", endpoint, err)
	}

	state.Logf(
		"the CSMS presented an %s certificate for %q of %q over %s",
		certificate.PublicKeyAlgorithm, certificate.Subject.CommonName, certificate.Subject.Organization,
		tls.VersionName(connection.Version),
	)

	return nil
}

// tlsEndpoints returns the endpoints for a security profile: one, or two when
// the CSMS presents its ECDSA certificate at an address of its own (ADR 0037).
func tlsEndpoints(security api.Security, profile int) ([]string, error) {
	endpoint, err := security.Endpoint(profile, "")
	if err != nil {
		return nil, err //nolint:wrapcheck // the callers say what they check
	}

	withECDSA, err := security.ECDSAEndpoint(profile)
	if err != nil {
		return nil, err //nolint:wrapcheck // as above
	}

	if withECDSA == endpoint {
		return []string{endpoint}, nil
	}

	return []string{endpoint, withECDSA}, nil
}

// checkCertificate returns every rule that certificate breaks.
func checkCertificate(certificate *x509.Certificate, host string) error {
	var broken []error

	if certificate.SerialNumber == nil || certificate.SerialNumber.Sign() == 0 {
		broken = append(broken, breaks("A00.FR.508", errors.New("no serial number")))
	}

	if len(certificate.Subject.Organization) == 0 {
		broken = append(broken, breaks("A00.FR.509", errors.New("the subject has no organizationName")))
	}

	if name := certificate.Subject.CommonName; !strings.EqualFold(name, host) && !namesBoth(certificate, name, host) {
		broken = append(broken, breaks("A00.FR.510", fmt.Errorf("commonName %q, want the domain name %q", name, host)))
	}

	return errors.Join(append(broken, checkKeySize(certificate.PublicKey))...)
}

// namesBoth reports whether the subjectAltName of certificate holds name and
// host. A CSMS with more than one address may present such a certificate (note at
// A00.FR.511). A wildcard is no address, so it matches nothing here.
func namesBoth(certificate *x509.Certificate, name, host string) bool {
	names := slices.Clone(certificate.DNSNames)
	for _, address := range certificate.IPAddresses {
		names = append(names, address.String())
	}

	holds := func(wanted string) bool {
		return slices.ContainsFunc(names, func(one string) bool { return strings.EqualFold(one, wanted) })
	}

	return !strings.Contains(name, "*") && holds(name) && holds(host)
}

// breaks returns err with the requirement that the CSMS broke.
func breaks(requirement string, err error) error {
	return &api.RequirementError{Requirement: requirement, Err: err}
}

// checkKeySize checks the size of an RSA or elliptic curve key.
func checkKeySize(key any) error {
	switch key := key.(type) {
	case *rsa.PublicKey:
		if bits := key.N.BitLen(); bits < minRSABits {
			return breaks("A00.FR.502", fmt.Errorf("RSA key of %d bits, want at least %d", bits, minRSABits))
		}
	case *ecdsa.PublicKey:
		if bits := key.Curve.Params().BitSize; bits < minECDSABits {
			return breaks(
				"A00.FR.503",
				fmt.Errorf("elliptic curve key of %d bits, want at least %d", bits, minECDSABits),
			)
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
// profile 3). A suite that needs an ECDSA certificate goes to the endpoint with
// that certificate (ADR 0037). Without a profile the step uses profile 2.
func csmsSupportsCipherSuite(ctx context.Context, state api.State, args api.Args) error {
	profile, name := profileOf(args), args.String("suite")

	suite, ok := cipherSuite(name)
	if !ok {
		return fmt.Errorf("lifecycle: unknown TLS 1.2 cipher suite %q", name)
	}

	endpointOf := func(profile int) (string, error) { return state.Security().Endpoint(profile, "") }
	if strings.Contains(name, "_ECDSA_") {
		endpointOf = state.Security().ECDSAEndpoint
	}

	endpoint, err := endpointOf(profile)
	if err != nil {
		return fmt.Errorf("lifecycle: cipher suite %s: %w", name, err)
	}

	if _, err := probe(ctx, state, profile, endpoint, tls.VersionTLS12, suite); err != nil {
		return fmt.Errorf("lifecycle: the CSMS does not support cipher suite %s: %w", name, err)
	}

	state.Logf("the CSMS supports cipher suite %s", name)

	return nil
}

// cipherSuite returns the id of a cipher suite of TLS 1.2. crypto/tls lists the RSA key
// exchange suites as insecure, because they have no forward secrecy, but the
// whitepaper asks a CSMS to support two of them.
func cipherSuite(name string) (uint16, bool) {
	for _, suite := range append(tls.CipherSuites(), tls.InsecureCipherSuites()...) {
		if suite.Name == name && slices.Contains(suite.SupportedVersions, tls.VersionTLS12) {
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
// At each endpoint it first opens a TLS 1.2 connection, to know that the CSMS
// answers. Then it offers only TLS 1.0 and 1.1, with every cipher suite, and
// passes when the CSMS refuses that handshake (OCPP 1.6 Security Whitepaper,
// A00.FR.312 and A00.FR.314 for profile 2, A00.FR.416 and A00.FR.418 for profile
// 3). Without a profile the step uses profile 2.
func csmsRefusesOldTLS(ctx context.Context, state api.State, args api.Args) error {
	profile := profileOf(args)

	endpoints, err := tlsEndpoints(state.Security(), profile)
	if err != nil {
		return fmt.Errorf("lifecycle: TLS 1.2 connection to the CSMS: %w", err)
	}

	for _, endpoint := range endpoints {
		if _, err := probe(ctx, state, profile, endpoint, tls.VersionTLS12, 0); err != nil {
			return fmt.Errorf("lifecycle: TLS 1.2 connection to %s: %w", endpoint, err)
		}

		connection, err := probe(ctx, state, profile, endpoint, tls.VersionTLS11, 0)
		if err == nil {
			return fmt.Errorf(
				"lifecycle: %s accepted %s, want TLS 1.2 or newer", endpoint, tls.VersionName(connection.Version),
			)
		}

		if isUnanswered(err) {
			return fmt.Errorf("lifecycle: no answer from %s to a client with TLS 1.0 and 1.1: %w", endpoint, err)
		}

		state.Logf("%s refused a client that offers only TLS 1.0 and 1.1: %v", endpoint, err)
	}

	return nil
}

// isUnanswered reports whether a TLS connection failed before the server could
// refuse it: the dial failed, or no answer came in time.
func isUnanswered(err error) bool {
	failed, ok := errors.AsType[*net.OpError](err)

	return ok && failed.Op == "dial" || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}

// profileOf returns the security profile that the step names, or else profile 2.
func profileOf(args api.Args) int {
	if args.Has("profile") {
		return args.Int("profile")
	}

	return api.SecurityProfileTLS
}

// stationSuites returns the cipher suites that a station offers: those that
// crypto/tls offers by default, and the two of A00.FR.318 with an RSA key
// exchange. A CSMS may support only those two with its RSA certificate.
func stationSuites() []uint16 {
	secure := tls.CipherSuites()
	suites := make([]uint16, 0, len(secure)+2) //nolint:mnd // the two RSA suites
	suites = append(suites, tls.TLS_RSA_WITH_AES_128_GCM_SHA256, tls.TLS_RSA_WITH_AES_256_GCM_SHA384)

	for _, suite := range secure {
		suites = append(suites, suite.ID)
	}

	return suites
}

// everySuite returns the cipher suites that crypto/tls knows.
func everySuite() []uint16 {
	known := append(tls.CipherSuites(), tls.InsecureCipherSuites()...)
	suites := make([]uint16, 0, len(known))

	for _, suite := range known {
		suites = append(suites, suite.ID)
	}

	return suites
}

// probe opens a TLS connection to an endpoint for a security profile. For
// profile 3 it sends the certificate that the operator gave for the run. The
// client offers no version newer than maxVersion, and only suite when it is
// not 0. TLS 1.1 as maxVersion offers TLS 1.0 too.
func probe(
	ctx context.Context,
	state api.State,
	profile int,
	endpoint string,
	maxVersion, suite uint16,
) (tls.ConnectionState, error) {
	security := state.Security()

	config := &tls.Config{
		RootCAs:    security.RootCAs,
		MinVersion: tls.VersionTLS12,
		MaxVersion: maxVersion,

		CipherSuites: stationSuites(),
	}
	if maxVersion < tls.VersionTLS12 {
		config.MinVersion = tls.VersionTLS10
		config.CipherSuites = everySuite()
	}

	if profile == api.SecurityProfileClientCertificate {
		certificate, err := security.Certificate()
		if err != nil {
			return tls.ConnectionState{}, err //nolint:wrapcheck // the callers say what they check
		}

		sendCertificate(certificate, config)
	}

	if suite != 0 {
		config.CipherSuites = []uint16{suite}
	}

	return transport.ProbeTLS(ctx, endpoint, config) //nolint:wrapcheck // the callers say what they check
}
