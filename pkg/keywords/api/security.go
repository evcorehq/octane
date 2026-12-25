// SPDX-License-Identifier: MIT

package api

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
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
	// OCTANE cannot connect with it yet (ADR 0027).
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
	errNoTLSEndpoint        = missingError("no endpoint for security profile 2; run with --csms-tls-endpoint")
	errNoClientCertificates = missingError("OCTANE cannot connect with security profile 3 yet")
	errNoStationPassword    = missingError("no station password; set OCTANE_STATION_PASSWORD")
)

var (
	// ErrInvalidSecurityProfile means a security profile is not 0 to 3.
	ErrInvalidSecurityProfile = errors.New("the security profile must be 0, 1, 2 or 3")

	// ErrInvalidPassword means a station password is not the hexadecimal
	// form of 16 to 20 bytes. The error never holds the password.
	ErrInvalidPassword = errors.New("the station password must be 16 to 20 bytes in hexadecimal form")
)

// Security holds what a station needs to connect with a security profile
// of the OCPP 1.6 Security Whitepaper (ADR 0027). The zero value connects
// without security only.
type Security struct {
	// BasicAuthURL is the base WebSocket URL for profile 1. Empty means
	// [State.CSMSBaseURL].
	BasicAuthURL string

	// TLSURL is the base wss URL for profile 2. Empty means the CSMS has
	// no such endpoint, and steps that need it end the story as skipped.
	TLSURL string

	// RootCAs are the CAs that the station trusts on every wss URL. Nil
	// means the CAs of the system.
	RootCAs *x509.CertPool

	// StationPassword is the password of every station, in the form of
	// the configuration key AuthorizationKey: 16 to 20 bytes in
	// hexadecimal form. Empty means no password, and steps that need one
	// end the story as skipped.
	StationPassword string
}

// Validate returns [ErrInvalidPassword] when a password is set and does not
// have the form of an AuthorizationKey.
func (s Security) Validate() error {
	if s.StationPassword == "" {
		return nil
	}

	password, err := hex.DecodeString(s.StationPassword)
	if err != nil || len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return ErrInvalidPassword
	}

	return nil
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
		if s.TLSURL == "" {
			return "", errNoTLSEndpoint
		}

		return s.TLSURL, nil
	case SecurityProfileClientCertificate:
		return "", errNoClientCertificates
	default:
		return "", fmt.Errorf("%w: got %d", ErrInvalidSecurityProfile, profile)
	}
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
// StationPassword: the first 20 bytes of its SHA-256 hash, in hexadecimal
// form. It is always the same for the same StationPassword. It is empty when
// StationPassword is empty.
func (s Security) NextPassword() string {
	if s.StationPassword == "" {
		return ""
	}

	sum := sha256.Sum256([]byte(s.StationPassword))

	return hex.EncodeToString(sum[:maxPasswordBytes])
}

// StationRegistration is what the CSMS learns about a station when the
// operator registers it.
type StationRegistration struct {
	// OCPPVersion is the OCPP version of the station, for example "1.6".
	OCPPVersion string

	// SecurityProfile is the security profile that the station must use.
	SecurityProfile int

	// BasicAuthPassword is the password for profiles 1 and 2, in the
	// hexadecimal form of the configuration key AuthorizationKey. Empty
	// means no password.
	BasicAuthPassword string
}
