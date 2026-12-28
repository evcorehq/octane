// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/transport"
)

// connectionAttemptKey is the stash key under which a "tries to connect"
// step keeps its outcome for the check that follows it.
const connectionAttemptKey = "lifecycle:connection_attempt"

// connectionAttempt is the outcome of a "tries to connect" step.
type connectionAttempt struct {
	station string
	// err is the dial error, or nil when the CSMS accepted the station.
	err error
	// badCertificate is true when the station sent no certificate, or an
	// invalid one.
	badCertificate bool
}

// credential says which password or certificate a station sends.
type credential int

const (
	// credentialCurrent is the password or the certificate that the station
	// holds.
	credentialCurrent credential = iota
	// credentialNone leaves the Authorization header or the client
	// certificate out.
	credentialNone
	// credentialWrong is a password that the station does not have.
	credentialWrong
	// credentialWrongUser is a user name that is not the station identity,
	// with the password that the station holds.
	credentialWrongUser
	// credentialUnknown is a certificate for the station that no CA of the
	// CSMS signed.
	credentialUnknown
	// credentialExpired is the certificate of the station from an earlier
	// time: its validity period has ended.
	credentialExpired
	// credentialOther is a valid certificate of another station.
	credentialOther
)

var errNoConnectionAttempt = api.MissingStepError(
	"no connection attempt; call 'station {station} tries to connect to the CSMS with security profile {profile}' first",
)

// connectWithProfile returns the keyword function, for stations of version, of:
//
//	station {station:string} connects to the CSMS with security profile {profile:int}
//
// It connects with a security profile of the OCPP 1.6 Security Whitepaper,
// section 2: 0 (no security), 1 (HTTP Basic authentication), 2 (TLS with
// HTTP Basic authentication) or 3 (TLS with a client certificate). The user
// name is the station identity (A00.FR.204). The step ends the story as skipped
// when the run has no password, no certificate or no endpoint for the profile
// (ADR 0027, ADR 0028).
func connectWithProfile(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		station := args.String("station")
		profile := args.Int("profile")

		address, options, err := profileDial(state, version, station, profile, credentialCurrent)
		if err != nil {
			return fmt.Errorf("lifecycle: station %q: connect with security profile %d: %w", station, profile, err)
		}

		start := state.Now()

		connection, err := transport.Dial(ctx, address, options)
		if err != nil {
			return fmt.Errorf("lifecycle: station %q: connect with security profile %d: %w", station, profile, err)
		}

		state.RegisterStation(station, connection)
		state.Stash(connectingStationKey, openedConnection{station: station, took: state.Now().Sub(start)})
		state.Logf("station %q connected with security profile %d", station, profile)

		return nil
	}
}

// tryToConnect returns the keyword function of a "tries to connect" step:
//
//	station {station:string} tries to connect to the CSMS with security profile {profile:int}
//	station {station:string} tries to connect to the CSMS with security profile {profile:int} and no password
//	station {station:string} tries to connect to the CSMS with security profile {profile:int} and a wrong password
//	station {station:string} tries to connect to the CSMS with security profile {profile:int} and a wrong username
//	station {station:string} tries to connect to the CSMS with security profile {profile:int} and no certificate
//	station {station:string} tries to connect to the CSMS with security profile {profile:int} and an unknown certificate
//	station {station:string} tries to connect to the CSMS with security profile {profile:int} and an expired certificate
//	station {station:string} tries to connect to the CSMS with security profile {profile:int} and the certificate of another station
//
// The step fails only when the run cannot send such a request, for example
// without an endpoint. It does not fail on the answer of the CSMS: it records the outcome
// for "the CSMS refuses the connection". It closes a connection that the CSMS
// accepts.
func tryToConnect(version api.OCPPVersion, password credential) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		station := args.String("station")
		profile := args.Int("profile")

		address, options, err := profileDial(state, version, station, profile, password)
		if err != nil {
			return fmt.Errorf("lifecycle: station %q: connect with security profile %d: %w", station, profile, err)
		}

		connection, err := transport.Dial(ctx, address, options)
		if err == nil {
			_ = connection.Close()

			state.Logf("station %q: the CSMS accepted the connection", station)
		} else {
			state.Logf("station %q: the connection did not open: %v", station, err)
		}

		state.Stash(connectionAttemptKey, &connectionAttempt{
			station:        station,
			err:            err,
			badCertificate: profile == api.SecurityProfileClientCertificate && password != credentialCurrent,
		})

		return nil
	}
}

// csmsRefusesConnection implements:
//
//	the CSMS refuses the connection
//
// It passes when the CSMS answered the last "tries to connect" step with an
// HTTP status from 400 to 499 in place of the upgrade: the CSMS validates the
// identity and the password of each connection request (OCPP 1.6 Security
// Whitepaper, A00.FR.207 and A00.FR.324; OCPP 2.0.1 Part 2, A00.FR.204). For a
// station without a valid certificate it also passes when the CSMS ended the TLS
// handshake with an alert, or closed the connection (A00.FR.407). Another network
// error or a 5xx answer fails the step, because the CSMS decided nothing.
func csmsRefusesConnection(_ context.Context, state api.State, _ api.Args) error {
	value, _ := state.Pop(connectionAttemptKey)

	attempt, ok := value.(*connectionAttempt)
	if !ok {
		return fmt.Errorf("lifecycle: %w", errNoConnectionAttempt)
	}

	if attempt.err == nil {
		return fmt.Errorf("lifecycle: station %q: the CSMS accepted the connection, want it refused", attempt.station)
	}

	if attempt.badCertificate && (isTLSAlert(attempt.err) || isClosed(attempt.err)) {
		return nil
	}

	refused, ok := errors.AsType[*transport.UpgradeRefusedError](attempt.err)
	if !ok || refused.StatusCode < http.StatusBadRequest || refused.StatusCode >= http.StatusInternalServerError {
		return fmt.Errorf(
			"lifecycle: station %q: want an HTTP status from 400 to 499 for the upgrade request: %w",
			attempt.station, attempt.err,
		)
	}

	return nil
}

// isTLSAlert reports whether the CSMS ended the TLS handshake with an alert.
// crypto/tls returns an alert of the other side as a [net.OpError] with this
// Op.
func isTLSAlert(err error) bool {
	failed, ok := errors.AsType[*net.OpError](err)

	return ok && failed.Op == "remote error"
}

// isClosed reports whether the CSMS closed the connection without a complete
// answer. A CSMS can close it while it still sends the answer.
func isClosed(err error) bool {
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) ||
		strings.Contains(err.Error(), "http: server closed idle connection") // net/http does not export it
}

// profileDial returns the address and the options with which the station
// connects with the security profile.
func profileDial(
	state api.State,
	version api.OCPPVersion,
	station string,
	profile int,
	proof credential,
) (string, transport.DialOptions, error) {
	none := transport.DialOptions{}
	security := state.Security()

	base, err := security.Endpoint(profile, state.CSMSBaseURL())
	if err != nil {
		return "", none, err //nolint:wrapcheck // the callers add the station and the profile
	}

	if base == "" {
		return "", none, errNoCSMSEndpoint
	}

	options := transport.DialOptions{
		Subprotocols: []string{version.Subprotocol()},
		TLSConfig: &tls.Config{
			RootCAs: security.RootCAs, MinVersion: tls.VersionTLS12, CipherSuites: stationSuites(),
		},
	}

	if err := prove(state, version, station, profile, proof, &options); err != nil {
		return "", none, err
	}

	return stationURL(security.WithToken(base), security.Identity(station)), options, nil
}

// defaultDial returns the address and the options with which the station
// connects in a step that names no security profile (ADR 0045).
func defaultDial(state api.State, version api.OCPPVersion, station string) (string, transport.DialOptions, error) {
	profile := state.Security().DefaultProfile

	address, options, err := profileDial(state, version, station, profile, credentialCurrent)
	if err != nil {
		return "", transport.DialOptions{}, err
	}

	if profile == api.SecurityProfileNone {
		// The cipher suites are a rule of the security profiles with TLS.
		options.TLSConfig.CipherSuites = nil
	}

	return address, options, nil
}

// explainRefusal adds to err what an operator can set when the CSMS wants
// credentials and the run gives none.
func explainRefusal(state api.State, err error) error {
	refused, ok := errors.AsType[*transport.UpgradeRefusedError](err)
	if !ok || refused.StatusCode != http.StatusUnauthorized ||
		state.Security().DefaultProfile != api.SecurityProfileNone {
		return err
	}

	return fmt.Errorf("%w; for a CSMS that wants credentials, run with --security-profile", err)
}

// prove adds the password or the certificate of the station to options.
func prove(
	state api.State,
	version api.OCPPVersion,
	station string,
	profile int,
	proof credential,
	options *transport.DialOptions,
) error {
	if profile == api.SecurityProfileNone || proof == credentialNone {
		return nil
	}

	if profile == api.SecurityProfileClientCertificate {
		certificate, err := certificateOf(state, station, proof)
		if err != nil {
			return err
		}

		sendCertificate(certificate, options.TLSConfig)

		return nil
	}

	credentials, err := basicAuth(state, version, station, proof)
	if err != nil {
		return err
	}

	options.BasicAuth = credentials

	return nil
}

// certificateOf returns the certificate that the station sends as proof.
func certificateOf(state api.State, station string, proof credential) (*tls.Certificate, error) {
	switch proof { //nolint:exhaustive // the others are the certificate of the station
	case credentialExpired:
		return state.Security().Expired(state.Now()) //nolint:wrapcheck // the callers add the station and the profile
	case credentialOther:
		return state.Security().Other() //nolint:wrapcheck // as above
	default:
	}

	certificate, err := currentCertificate(state, station)
	if err != nil || proof != credentialUnknown {
		return certificate, err
	}

	return unknownCertificate(certificate.Leaf.Subject, state.Now())
}

// sendCertificate makes config send certificate. The station sends it also
// when the CSMS does not name its CA, so the CSMS decides on it.
func sendCertificate(certificate *tls.Certificate, config *tls.Config) {
	config.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
		return certificate, nil
	}
}

// basicAuth returns the credentials of the station. An OCPP 1.6 station sends
// the bytes that the hexadecimal password stands for (OCPP 1.6 Security
// Whitepaper, A00.FR.205). An OCPP 2.0.1 station sends the password as it is
// (OCPP 2.0.1 Part 2, A00.FR.204).
func basicAuth(
	state api.State,
	version api.OCPPVersion,
	station string,
	proof credential,
) (*transport.BasicAuth, error) {
	text, err := currentPassword(state, version, station)
	if err != nil {
		return nil, err
	}

	password := []byte(text)

	if version == api.OCPP16 {
		password, err = hex.DecodeString(text)
		if err != nil {
			return nil, api.ErrInvalidPassword
		}
	}

	credentials := &transport.BasicAuth{Username: state.Security().Identity(station), Password: password}

	if proof == credentialWrong {
		// One changed bit makes another password of the same length.
		password[0] ^= 1
	}

	if proof == credentialWrongUser {
		credentials.Username += "Invalid"
	}

	return credentials, nil
}

// SetStationPassword makes the station use password for its next connections
// in this story: for OCPP 1.6 in the hexadecimal form of the configuration key
// AuthorizationKey, for OCPP 2.0.1 the password itself. Until then a station
// uses the password of [api.Security].
func SetStationPassword(state api.State, station, password string) {
	state.Stash(passwordKey(station), password)
}

// currentPassword returns the password that the station uses now, in the form of
// version.
func currentPassword(state api.State, version api.OCPPVersion, station string) (string, error) {
	if value, ok := state.Pop(passwordKey(station)); ok {
		state.Stash(passwordKey(station), value)

		if password, ok := value.(string); ok {
			return password, nil
		}
	}

	return state.Security().Password(version) //nolint:wrapcheck // the callers add the station and the profile
}

func passwordKey(station string) string {
	return "lifecycle:password:" + station
}

// SetStationCertificate makes the station use certificate for its next
// connections in this story. Until then a station uses the certificate of
// [api.Security].
func SetStationCertificate(state api.State, station string, certificate *tls.Certificate) {
	state.Stash(certificateKey(station), certificate)
}

// currentCertificate returns the client certificate that the station uses now.
func currentCertificate(state api.State, station string) (*tls.Certificate, error) {
	if value, ok := state.Pop(certificateKey(station)); ok {
		state.Stash(certificateKey(station), value)

		if certificate, ok := value.(*tls.Certificate); ok {
			return certificate, nil
		}
	}

	return state.Security().Certificate() //nolint:wrapcheck // the callers add the station and the profile
}

func certificateKey(station string) string {
	return "lifecycle:certificate:" + station
}
