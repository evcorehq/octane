// SPDX-License-Identifier: MIT

package ocpp16

import (
	"bytes"
	"crypto"
	_ "crypto/sha256" // registers SHA-256
	_ "crypto/sha512" // registers SHA-384 and SHA-512
	"crypto/x509"
	"crypto/x509/pkix"
	_ "embed"
	"encoding/asn1"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// testCertificate is the self-signed root certificate, in PEM form, that the
// operator steps ask the CSMS to send. Its private key does not exist any
// more, so nobody can sign with it.
//
//go:embed test_certificate.pem
var testCertificate string

var (
	// errNoCertificate is returned for a value that is not one X.509
	// certificate in PEM form (requirement A00.FR.507).
	errNoCertificate = errors.New("want one X.509 certificate in PEM form")

	// errNotSelfSigned is returned for a certificate of another issuer: its
	// hashes need the key of that issuer.
	errNotSelfSigned = errors.New("want a root certificate, whose issuer is its subject")
)

// hexadecimal is the base of the serial number in CertificateHashDataType.
const hexadecimal = 16

// parseCertificate reads one X.509 certificate in PEM form.
func parseCertificate(text string) (*x509.Certificate, error) {
	block, rest := pem.Decode([]byte(text))
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errNoCertificate
	}

	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoCertificate, err)
	}

	return certificate, nil
}

// installedCertificateKey returns the per-station stash key that holds the
// certificate of the last InstallCertificate.req.
func installedCertificateKey(station string) string {
	return "ocpp16:installed_certificate:" + station
}

// installedCertificate returns the certificate that the station has: that of
// the last InstallCertificate.req in this story, or the test certificate.
func installedCertificate(state api.State, station string) (*x509.Certificate, error) {
	if value, ok := state.Pop(installedCertificateKey(station)); ok {
		state.Stash(installedCertificateKey(station), value)

		if certificate, ok := value.(*x509.Certificate); ok {
			return certificate, nil
		}
	}

	return parseCertificate(testCertificate)
}

// hashInstalledCertificate returns the CertificateHashDataType of the
// certificate that the station has.
func hashInstalledCertificate(
	state api.State,
	station, algorithm string,
) (ocpp16types.CertificateHashDataType, error) {
	certificate, err := installedCertificate(state, station)
	if err != nil {
		return ocpp16types.CertificateHashDataType{}, err
	}

	return hashCertificate(certificate, algorithm)
}

// hashCertificate returns the CertificateHashDataType (Security Whitepaper
// section 6.1) of a root certificate: the hash of the DER form of the
// issuer's name, the hash of the issuer's public key without tag and length,
// and the serial number in hexadecimal form without leading zeroes.
func hashCertificate(certificate *x509.Certificate, algorithm string) (ocpp16types.CertificateHashDataType, error) {
	var none ocpp16types.CertificateHashDataType

	if !bytes.Equal(certificate.RawIssuer, certificate.RawSubject) {
		return none, errNotSelfSigned
	}

	name, err := ocpp16types.ParseHashAlgorithmEnumType(algorithm)
	if err != nil {
		return none, fmt.Errorf("hashAlgorithm: %w", err)
	}

	var publicKey struct {
		Algorithm pkix.AlgorithmIdentifier
		Key       asn1.BitString
	}

	if _, err := asn1.Unmarshal(certificate.RawSubjectPublicKeyInfo, &publicKey); err != nil {
		return none, fmt.Errorf("public key of the certificate: %w", err)
	}

	function := hashFunction(name)

	return newCertificateHash(
		name,
		hexDigest(function, certificate.RawIssuer),
		hexDigest(function, publicKey.Key.RightAlign()),
		certificate.SerialNumber,
	)
}

// newCertificateHash builds the CertificateHashDataType of its parts.
func newCertificateHash(
	algorithm ocpp16types.HashAlgorithmEnumType,
	nameHash, keyHash string,
	serial *big.Int,
) (ocpp16types.CertificateHashDataType, error) {
	issuerName, nameErr := ocpp16types.NewCiString128Type(nameHash)
	issuerKey, keyErr := ocpp16types.NewCiString128Type(keyHash)
	number, numberErr := ocpp16types.NewCiString40Type(strings.ToUpper(serial.Text(hexadecimal)))

	if err := errors.Join(nameErr, keyErr, numberErr); err != nil {
		return ocpp16types.CertificateHashDataType{}, fmt.Errorf("certificateHashData: %w", err)
	}

	data, err := ocpp16types.NewCertificateHashDataType(ocpp16types.CertificateHashDataTypeFields{
		HashAlgorithm:  algorithm,
		IssuerNameHash: issuerName,
		IssuerKeyHash:  issuerKey,
		SerialNumber:   number,
	})
	if err != nil {
		return ocpp16types.CertificateHashDataType{}, fmt.Errorf("certificateHashData: %w", err)
	}

	return data, nil
}

// hashFunction returns the function of a valid HashAlgorithmEnumType.
func hashFunction(algorithm ocpp16types.HashAlgorithmEnumType) crypto.Hash {
	return map[ocpp16types.HashAlgorithmEnumType]crypto.Hash{
		ocpp16types.HashAlgorithmEnumTypeSHA256: crypto.SHA256,
		ocpp16types.HashAlgorithmEnumTypeSHA384: crypto.SHA384,
		ocpp16types.HashAlgorithmEnumTypeSHA512: crypto.SHA512,
	}[algorithm]
}

// hexDigest returns the hash of data in hexadecimal form.
func hexDigest(function crypto.Hash, data []byte) string {
	digest := function.New()
	_, _ = digest.Write(data) // a hash never returns an error

	return strings.ToUpper(hex.EncodeToString(digest.Sum(nil)))
}

// equalCertificateHash reports whether two CertificateHashDataType name the
// same certificate. Its CiString fields are case-insensitive.
func equalCertificateHash(a, b ocpp16types.CertificateHashDataType) bool {
	return a.HashAlgorithm() == b.HashAlgorithm() &&
		equalCiString(a.IssuerNameHash().Value(), b.IssuerNameHash().Value()) &&
		equalCiString(a.IssuerKeyHash().Value(), b.IssuerKeyHash().Value()) &&
		equalCiString(a.SerialNumber().Value(), b.SerialNumber().Value())
}
