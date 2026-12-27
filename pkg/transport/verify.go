// SPDX-License-Identifier: MIT

package transport

import (
	"cmp"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"slices"
	"strings"
)

// errNoCertificate is returned for a server that presents no certificate.
var errNoCertificate = errors.New("tls: the server presented no certificate")

// verifyServer makes cfg accept a server certificate that has the name of host
// only in its commonName (ADR 0044). OCPP asks for the name there (OCPP 2.0.1
// Part 2, A00.FR.309 and A00.FR.511), and crypto/tls ignores it.
//
// The handshake still verifies each certificate. InsecureSkipVerify only turns
// off the check of crypto/tls, which verifyCertificate replaces: it does the same
// steps, and reads the commonName when there is no subjectAltName. A handshake
// does not succeed unless VerifyConnection returns nil.
func verifyServer(cfg *tls.Config, host string) {
	cfg.InsecureSkipVerify = true // VerifyConnection verifies the chain and the name
	cfg.VerifyConnection = func(state tls.ConnectionState) error {
		// ServerName is empty when the station connects to an IP address, and
		// is the name of the proxy for the connection to an https proxy.
		return verifyCertificate(state.PeerCertificates, cfg.RootCAs, cmp.Or(state.ServerName, host))
	}
}

// verifyCertificate verifies that a CA in roots signed the first certificate of
// chain, that it is valid now, and that it names host.
func verifyCertificate(chain []*x509.Certificate, roots *x509.CertPool, host string) error {
	if len(chain) == 0 {
		return errNoCertificate
	}

	leaf := chain[0]
	options := x509.VerifyOptions{
		DNSName:       host,
		Roots:         roots,
		Intermediates: x509.NewCertPool(),
	}

	for _, certificate := range chain[1:] {
		options.Intermediates.AddCert(certificate)
	}

	if !hasSubjectAltName(leaf) {
		if !strings.EqualFold(leaf.Subject.CommonName, strings.TrimSuffix(host, ".")) {
			return failed(chain, x509.HostnameError{Certificate: leaf, Host: host})
		}

		// Verify would look for a subjectAltName.
		options.DNSName = ""
	}

	if _, err := leaf.Verify(options); err != nil {
		return failed(chain, err)
	}

	return nil
}

// failed returns the error that crypto/tls gives for a certificate.
func failed(chain []*x509.Certificate, err error) error {
	return &tls.CertificateVerificationError{UnverifiedCertificates: chain, Err: err}
}

// hasSubjectAltName reports whether certificate has the extension
// subjectAltName (RFC 5280 section 4.2.1.6), with names of any type.
func hasSubjectAltName(certificate *x509.Certificate) bool {
	subjectAltName := asn1.ObjectIdentifier{2, 5, 29, 17}

	return slices.ContainsFunc(certificate.Extensions, func(extension pkix.Extension) bool {
		return extension.Id.Equal(subjectAltName)
	})
}
