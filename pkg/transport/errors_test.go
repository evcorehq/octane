// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package transport_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/transport"
)

// requireErrorText checks the text of err.
func requireErrorText(t *testing.T, err error, want string) {
	t.Helper()

	if got := err.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestSubprotocolMismatchError_Error(t *testing.T) {
	t.Parallel()

	none := &transport.SubprotocolMismatchError{
		Requested: []string{"ocpp1.6"},
		Got:       "",
	}
	requireErrorText(t, none, "transport: subprotocol mismatch: requested [ocpp1.6], CSMS returned none")

	other := &transport.SubprotocolMismatchError{
		Requested: []string{"ocpp1.6"},
		Got:       "ocpp2.0.1",
	}
	requireErrorText(t, other, `transport: subprotocol mismatch: requested [ocpp1.6], CSMS returned "ocpp2.0.1"`)
}

func TestTLSValidationError_Unwrap(t *testing.T) {
	t.Parallel()

	cause := errors.New("x509: certificate signed by unknown authority")
	err := &transport.TLSValidationError{URL: "wss://csms.example/ocpp", Cause: cause}

	if !errors.Is(err, cause) {
		t.Error("errors.Is(err, cause) = false, want true")
	}

	want := `transport: TLS validation failed for "wss://csms.example/ocpp": ` +
		"x509: certificate signed by unknown authority"
	if got := err.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestFrameTooLargeError_Error(t *testing.T) {
	t.Parallel()

	unknown := &transport.FrameTooLargeError{Limit: 16, Actual: -1}
	requireErrorText(t, unknown, "transport: inbound frame exceeds limit of 16 bytes (actual size unknown)")

	known := &transport.FrameTooLargeError{Limit: 16, Actual: 32}
	requireErrorText(t, known, "transport: inbound frame too large: limit 16 bytes, got 32 bytes")
}

func TestInvalidMessageError_Error(t *testing.T) {
	t.Parallel()

	binary := &transport.InvalidMessageError{Binary: true, Data: []byte{1}}
	requireErrorText(t, binary,
		`transport: the CSMS sent a binary message, which is no OCPP-J message: 1 bytes: "\x01"`)

	secret := &transport.InvalidMessageError{Data: []byte(`get ftp://user:s3cret@files/log`)}
	if text := secret.Error(); strings.Contains(text, "s3cret") {
		t.Errorf("Error() = %q, want no password", text)
	}

	long := &transport.InvalidMessageError{Data: []byte(strings.Repeat("a", 300))}
	requireErrorText(t, long,
		"transport: the CSMS sent a text message that is not a JSON array, which is no OCPP-J message: 300 bytes: \""+
			strings.Repeat("a", 256)+"\"...")
}

func TestStationClosedError_Is(t *testing.T) {
	t.Parallel()

	var err error = &transport.StationClosedError{}

	if got, want := err.Error(), "transport: station is closed"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}

	if !errors.Is(err, &transport.StationClosedError{}) {
		t.Error("errors.Is(StationClosedError, StationClosedError) = false")
	}

	if errors.Is(err, errors.New("other")) {
		t.Error("errors.Is(StationClosedError, other) = true")
	}
}
