// SPDX-License-Identifier: MIT

package api

import (
	"cmp"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// Security profiles of the OCPP 1.6 Security Whitepaper, section 2.
const (
	// SecurityProfileNone is a connection without security.
	SecurityProfileNone = 0
	// SecurityProfileBasicAuth is HTTP Basic authentication without TLS.
	SecurityProfileBasicAuth = 1
	// SecurityProfileTLS is TLS with HTTP Basic authentication.
	SecurityProfileTLS = 2
	// SecurityProfileClientCertificate is TLS with a client certificate.
	SecurityProfileClientCertificate = 3
)

// Limits of the password in bytes (OCPP 1.6 Security Whitepaper,
// A00.FR.205).
const (
	minPasswordBytes = 16
	maxPasswordBytes = 20
)

// missingError says why a step cannot run with the settings of this run. It
// matches [ErrNotSupported] with [errors.Is], so the runner ends the story as
// skipped.
type missingError string

// Error implements the error interface.
func (e missingError) Error() string { return string(e) }

// Is reports whether target is [ErrNotSupported].
func (missingError) Is(target error) bool { return target == ErrNotSupported }

// The settings that a security step can miss.
const (
	errNoTLSEndpoint        = missingError("no TLS endpoint; run with --csms-tls-endpoint")
	errNoStationCertificate = missingError(
		"no station certificate; run with --station-cert-file and --station-key-file",
	)
	errNoStationPassword    = missingError("no station password; set OCTANE_STATION_PASSWORD")
	errNoExpiredCertificate = missingError("no expired station certificate; run with --station-expired-cert-file")
	errNoOtherCertificate   = missingError("no certificate of another station; run with --station-other-cert-file")
)

var (
	// ErrInvalidSecurityProfile means a security profile is not 0 to 3.
	ErrInvalidSecurityProfile = errors.New("the security profile must be 0, 1, 2 or 3")

	// ErrInvalidPassword means a station password is not the hexadecimal
	// form of 16 to 20 bytes. The error never holds the password.
	ErrInvalidPassword = errors.New("the station password must be 16 to 20 bytes in hexadecimal form")

	// ErrInvalidStationCertificate means the subject of a station
	// certificate has no commonName or no organizationName, so the CSMS
	// cannot check whose certificate it is (OCPP 1.6 Security Whitepaper,
	// A00.FR.404 and A00.FR.405).
	ErrInvalidStationCertificate = errors.New(
		"the subject of the station certificate must have a commonName and an organizationName",
	)

	// ErrNotExpired means the validity period of ExpiredCertificate has not
	// ended.
	ErrNotExpired = errors.New("the expired station certificate has not expired")

	// ErrSameStation means OtherCertificate has the commonName of
	// StationCertificate, so it does not name another station.
	ErrSameStation = errors.New("the certificate of another station has the commonName of the station")
)

// Security holds what a station needs to connect with a security profile
// of the OCPP 1.6 Security Whitepaper (ADR 0027, ADR 0028, ADR 0037, ADR 0041). The
// zero value connects without security only.
type Security struct {
	// BasicAuthURL is the base WebSocket URL for profile 1. Empty means
	// [State.CSMSBaseURL].
	BasicAuthURL string

	// TLSURL is the base wss URL for profile 2. Empty means the CSMS has
	// no such endpoint, and steps that need it end the story as skipped.
	TLSURL string

	// ClientCertificateURL is the base wss URL for profile 3. Empty means
	// TLSURL.
	ClientCertificateURL string

	// TLSECDSAURL is the base wss URL for profile 2 where the CSMS presents
	// its ECDSA certificate. Empty means TLSURL.
	TLSECDSAURL string

	// ClientCertificateECDSAURL is the base wss URL for profile 3 where the
	// CSMS presents its ECDSA certificate. Empty means ClientCertificateURL,
	// or TLSECDSAURL when that is empty too.
	ClientCertificateECDSAURL string

	// RootCAs are the CAs that the station trusts on each TLS connection. Nil
	// means the CAs of the system.
	RootCAs *x509.CertPool

	// RootCAsHash names the content of RootCAs in the cache key, because a
	// [x509.CertPool] does not give its certificates back. Empty without RootCAs.
	RootCAsHash string

	// StationPassword is the password of every station, in the form of
	// the configuration key AuthorizationKey: 16 to 20 bytes in
	// hexadecimal form. An OCPP 1.6 station sends these bytes. An OCPP 2.0.1
	// station sends this text: 32 to 40 characters, a valid
	// BasicAuthPassword. Empty means no password, and steps that need one
	// end the story as skipped.
	StationPassword string

	// StationCertificate is the client certificate of the station for
	// profile 3, with its private key and its Leaf. The commonName of its
	// subject is the serial number of the station. Nil means no
	// certificate, and steps that need one end the story as skipped.
	StationCertificate *tls.Certificate

	// ExpiredCertificate is a certificate for the same subject and key as
	// StationCertificate, from the same CA, whose validity period has ended
	// (ADR 0041). Nil means that steps that need one end the story as skipped.
	ExpiredCertificate *tls.Certificate

	// OtherCertificate is a valid certificate from the same CA with the
	// commonName of another station (ADR 0041). Nil means that steps that
	// need one end the story as skipped.
	OtherCertificate *tls.Certificate
}

// Validate returns [ErrInvalidPassword] when a password is set and does not
// have the form of an AuthorizationKey, and [ErrInvalidStationCertificate]
// when a certificate is set and does not name its station. It returns
// [ErrSameStation] when OtherCertificate names no other station.
func (s Security) Validate() error {
	if err := s.validateCertificates(); err != nil {
		return err
	}

	if s.StationPassword == "" {
		return nil
	}

	password, err := hex.DecodeString(s.StationPassword)
	if err != nil || len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return ErrInvalidPassword
	}

	return nil
}

// validateCertificates checks the subjects of the certificates.
func (s Security) validateCertificates() error {
	for _, certificate := range []*tls.Certificate{s.StationCertificate, s.ExpiredCertificate, s.OtherCertificate} {
		if certificate != nil && !namesStation(certificate.Leaf) {
			return ErrInvalidStationCertificate
		}
	}

	if s.StationCertificate != nil && s.OtherCertificate != nil &&
		s.StationCertificate.Leaf.Subject.CommonName == s.OtherCertificate.Leaf.Subject.CommonName {
		return ErrSameStation
	}

	return nil
}

// namesStation reports whether the subject of certificate has the serial
// number of the station and the name of its owner.
func namesStation(certificate *x509.Certificate) bool {
	return certificate != nil && certificate.Subject.CommonName != "" &&
		len(certificate.Subject.Organization) > 0 && certificate.Subject.Organization[0] != ""
}

// Endpoint returns the base WebSocket URL for the security profile. plain is
// the URL for profile 0. When OCTANE cannot connect with the profile, the
// error wraps [ErrNotSupported], so the story ends as skipped.
func (s Security) Endpoint(profile int, plain string) (string, error) {
	switch profile {
	case SecurityProfileNone:
		return plain, nil
	case SecurityProfileBasicAuth:
		if s.BasicAuthURL == "" {
			return plain, nil
		}

		return s.BasicAuthURL, nil
	case SecurityProfileTLS:
		return tlsEndpoint(s.TLSURL)
	case SecurityProfileClientCertificate:
		return tlsEndpoint(cmp.Or(s.ClientCertificateURL, s.TLSURL))
	default:
		return "", fmt.Errorf("%w: got %d", ErrInvalidSecurityProfile, profile)
	}
}

// ECDSAEndpoint returns the base wss URL where the CSMS presents its ECDSA
// certificate for security profile 2 or 3. It is the URL of [Security.Endpoint]
// when the CSMS serves both certificates at one address. The errors are those
// of [Security.Endpoint].
func (s Security) ECDSAEndpoint(profile int) (string, error) {
	switch profile {
	case SecurityProfileTLS:
		return tlsEndpoint(cmp.Or(s.TLSECDSAURL, s.TLSURL))
	case SecurityProfileClientCertificate:
		return tlsEndpoint(cmp.Or(s.ClientCertificateECDSAURL, s.ClientCertificateURL, s.TLSECDSAURL, s.TLSURL))
	default:
		return s.Endpoint(profile, "")
	}
}

func tlsEndpoint(url string) (string, error) {
	if url == "" {
		return "", errNoTLSEndpoint
	}

	return url, nil
}

// Certificate returns StationCertificate. When it is nil, the error wraps
// [ErrNotSupported], so the story ends as skipped.
func (s Security) Certificate() (*tls.Certificate, error) {
	if s.StationCertificate == nil {
		return nil, errNoStationCertificate
	}

	return s.StationCertificate, nil
}

// Expired returns ExpiredCertificate. When it is nil, the error wraps
// [ErrNotSupported], so the story ends as skipped. When it is still valid at
// now, the error is [ErrNotExpired].
func (s Security) Expired(now time.Time) (*tls.Certificate, error) {
	if s.ExpiredCertificate == nil {
		return nil, errNoExpiredCertificate
	}

	if !now.After(s.ExpiredCertificate.Leaf.NotAfter) {
		return nil, ErrNotExpired
	}

	return s.ExpiredCertificate, nil
}

// Other returns OtherCertificate. When it is nil, the error wraps
// [ErrNotSupported], so the story ends as skipped.
func (s Security) Other() (*tls.Certificate, error) {
	if s.OtherCertificate == nil {
		return nil, errNoOtherCertificate
	}

	return s.OtherCertificate, nil
}

// Password returns StationPassword. When it is empty, the error wraps
// [ErrNotSupported], so the story ends as skipped.
func (s Security) Password() (string, error) {
	if s.StationPassword == "" {
		return "", errNoStationPassword
	}

	return s.StationPassword, nil
}

// NextPassword returns the password that a story gives a station in place of
// StationPassword: 20 hexadecimal digits of its SHA-256 hash, as the
// hexadecimal form of their text. So its bytes are printable, for a CSMS that
// stores a password as text. It is always the same for the same
// StationPassword. It is empty when StationPassword is empty.
func (s Security) NextPassword() string {
	if s.StationPassword == "" {
		return ""
	}

	sum := sha256.Sum256([]byte(s.StationPassword))

	digits := hex.EncodeToString(sum[:])[:maxPasswordBytes]

	return hex.EncodeToString([]byte(digits))
}

// StationRegistration is what the CSMS learns about a station when the
// operator registers it.
type StationRegistration struct {
	// OCPPVersion is the OCPP version of the station, for example "1.6".
	OCPPVersion string

	// SecurityProfile is the security profile that the station must use.
	SecurityProfile int

	// BasicAuthPassword is the password for profiles 1 and 2. Empty means no
	// password. For OCPP 1.6 it is the hexadecimal form of the configuration
	// key AuthorizationKey. For OCPP 2.0.1 it is the value of the variable
	// BasicAuthPassword: the password itself.
	BasicAuthPassword string

	// SerialNumber is the serial number of the station for profile 3: the
	// commonName of its certificate.
	SerialNumber string

	// OrganizationName is the owner of the station for profile 3: the
	// organizationName of its certificate.
	OrganizationName string

	// UsePassword gets the password that the CSMS made for the station, in the
	// form of BasicAuthPassword, when the CSMS does not take BasicAuthPassword
	// (ADR 0047). RegisterStation calls it before it returns. It can be nil.
	UsePassword func(password string)
}
