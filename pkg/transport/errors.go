// SPDX-License-Identifier: MIT

package transport

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/octane/pkg/internal/redact"
)

// unknownActualSize is the sentinel value stored in FrameTooLargeError.Actual
// when the WebSocket library did not expose the exact frame byte count.
const unknownActualSize = int64(-1)

// SubprotocolMismatchError is returned by Dial when the CSMS's WebSocket
// upgrade response selects a subprotocol not in the requested list, or
// omits the header entirely.
//
// The error carries both sides of the negotiation so that diagnostics can
// produce an actionable message without additional context.
type SubprotocolMismatchError struct {
	// Requested contains the subprotocols sent in the Sec-WebSocket-Protocol
	// request header, in preference order.
	Requested []string
	// Got is the subprotocol returned by the CSMS in its upgrade response.
	// An empty string indicates the header was absent in the response.
	Got string
}

// Error implements the error interface.
func (e *SubprotocolMismatchError) Error() string {
	if e.Got == "" {
		return fmt.Sprintf(
			"transport: subprotocol mismatch: requested %v, CSMS returned none",
			e.Requested,
		)
	}

	return fmt.Sprintf(
		"transport: subprotocol mismatch: requested %v, CSMS returned %q",
		e.Requested,
		e.Got,
	)
}

// TLSValidationError is returned by Dial when the TLS handshake fails due
// to certificate validation (expired cert, untrusted CA, hostname mismatch).
//
// The [Cause] field wraps the underlying x509 or tls error so that callers
// can use errors.As to inspect the certificate details.
type TLSValidationError struct {
	// URL is the endpoint that was dialled.
	URL string
	// Cause is the underlying x509 or tls error that triggered the failure.
	Cause error
}

// Error implements the error interface.
func (e *TLSValidationError) Error() string {
	return fmt.Sprintf(
		"transport: TLS validation failed for %q: %v",
		e.URL,
		e.Cause,
	)
}

// Unwrap returns the underlying cause, enabling errors.As and errors.Is
// inspection of the x509 certificate error.
func (e *TLSValidationError) Unwrap() error {
	return e.Cause
}

// UpgradeRefusedError is returned by Dial when the CSMS answered the
// upgrade request with an HTTP status other than 101 Switching Protocols.
// A network error is not a refused upgrade.
type UpgradeRefusedError struct {
	// URL is the endpoint that was dialled, without credentials.
	URL string
	// StatusCode is the HTTP status of the answer, for example 401.
	StatusCode int
}

// Error implements the error interface.
func (e *UpgradeRefusedError) Error() string {
	return fmt.Sprintf(
		"transport: %q refused the upgrade with HTTP %d %s",
		e.URL,
		e.StatusCode,
		http.StatusText(e.StatusCode),
	)
}

// FrameTooLargeError is returned by Expect when an inbound frame exceeds
// the configured [DialOptions.MaxFrameBytes] limit.
//
// The connection is closed with the status 1009 (message too big), so no other
// frame follows.
type FrameTooLargeError struct {
	// Limit is the configured maximum frame size in bytes.
	Limit int64
	// Actual is the actual frame size in bytes. -1 means the size was
	// unavailable (e.g., the WebSocket library signalled the limit was
	// exceeded without exposing the exact byte count).
	Actual int64
}

// Error implements the error interface.
func (e *FrameTooLargeError) Error() string {
	if e.Actual == unknownActualSize {
		return fmt.Sprintf(
			"transport: inbound frame exceeds limit of %d bytes"+
				" (actual size unknown)",
			e.Limit,
		)
	}

	return fmt.Sprintf(
		"transport: inbound frame too large: limit %d bytes, got %d bytes",
		e.Limit,
		e.Actual,
	)
}

// maxShownBytes is how much of an invalid message its error shows.
const maxShownBytes = 256

// InvalidMessageError is returned by Expect and ExpectText, in the place of a
// frame, for a WebSocket message that cannot be an OCPP-J message: a binary
// message, or a text that is not one JSON array (OCPP-J 1.6
// sections 4.1 and 4.1.2).
//
// The connection remains open; the next call to Expect gives the next message.
type InvalidMessageError struct {
	// Binary means that the CSMS sent a binary message, not a text message.
	Binary bool
	// Data is the message as it was read from the WebSocket.
	Data []byte
}

// Error implements the error interface. It shows the start of the message,
// without the credentials that it can find.
func (e *InvalidMessageError) Error() string {
	shown, more := redact.Frame(e.Data), ""
	if len(shown) > maxShownBytes {
		shown, more = shown[:maxShownBytes], "..."
	}

	kind := "a text message that is not a JSON array"
	if e.Binary {
		kind = "a binary message"
	}

	return fmt.Sprintf(
		"transport: the CSMS sent %s, which is no OCPP-J message: %d bytes: %q%s",
		kind,
		len(e.Data),
		shown,
		more,
	)
}

// StationClosedError is returned by Send or Expect when the Station has
// already been closed.
//
// Use errors.As or errors.Is to detect this condition:
//
//	var closed *transport.StationClosedError
//	if errors.As(err, &closed) { ... }
//	// or
//	if errors.Is(err, &transport.StationClosedError{}) { ... }
type StationClosedError struct{}

// Error implements the error interface.
func (*StationClosedError) Error() string {
	return "transport: station is closed"
}

// Is reports whether target is an *StationClosedError, enabling
// errors.Is matching.
func (*StationClosedError) Is(target error) bool {
	_, ok := target.(*StationClosedError)

	return ok
}
