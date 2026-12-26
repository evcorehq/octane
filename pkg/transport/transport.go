// SPDX-License-Identifier: MIT

// Package transport provides the WebSocket client used by OCTANE to simulate
// OCPP charging stations. It wraps nhooyr.io/websocket (ADR 0003) and exposes
// a single [Station] interface that keyword authors (spec 003) call without
// coupling to a specific WebSocket implementation.
//
// TLS verification is on by default. Disabling it via
// [DialOptions.InsecureSkipVerify] emits a banner-level finding in
// every report (constitution principle X).
//
// All randomness and clocks consumed by callers of this package must be
// injected via the engine primitives in pkg/engine/clock and pkg/engine/rand
// (constitution principle IV). This package does not call time.Now() or
// math/rand directly.
package transport

import (
	"context"
	"crypto/tls"
	"time"
)

// Station is a live WebSocket connection to a simulated OCPP charging station.
// It is the primary interface consumed by keyword authors (spec 003).
//
// Implementations must be safe for concurrent use across goroutines: a writer
// goroutine may call Send while a reader goroutine blocks in Expect.
type Station interface {
	// Send encodes frame as a canonical OCPP-J JSON array and writes it
	// to the WebSocket. Blocks until the frame is on the wire or ctx is
	// cancelled.
	//
	// Returns [StationClosedError] if the station has already been closed.
	Send(ctx context.Context, frame []any) error

	// SendText writes data, one OCPP-J message as JSON text, to the
	// WebSocket unchanged (ADR 0025).
	//
	// Returns [StationClosedError] if the station has already been closed.
	SendText(ctx context.Context, data []byte) error

	// Expect blocks until an inbound OCPP-J frame arrives, ctx is cancelled,
	// or the connection is closed. Frames are delivered in FIFO order.
	//
	// Returns [StationClosedError] if the station has already been closed.
	// Returns [FrameTooLargeError] if the inbound frame exceeds the configured
	// [DialOptions.MaxFrameBytes] limit.
	// Returns [InvalidMessageError] for a message that is not a JSON array in
	// a text message; the connection stays open.
	Expect(ctx context.Context) ([]any, error)

	// ExpectText is Expect, but it returns the exact JSON text of the frame
	// as read from the WebSocket (ADR 0025). Expect and ExpectText share one
	// FIFO queue: each frame is returned once.
	ExpectText(ctx context.Context) ([]byte, error)

	// Close gracefully shuts down the WebSocket connection.
	//
	// It is safe to call Close more than once; subsequent calls are no-ops.
	Close() error

	// IsOpen reports whether the connection is currently open.
	// It returns false once [Close] has been called.
	IsOpen() bool
}

// DialOptions configures a [Dial] call.
//
// All fields are optional. Zero values select sensible production defaults:
// full TLS verification, a 30-second handshake timeout, and a 1 MiB
// maximum inbound frame size.
type DialOptions struct {
	// Subprotocols lists the OCPP subprotocols to offer in the
	// Sec-WebSocket-Protocol header, in preference order.
	// Typical values: "ocpp1.6".
	//
	// If the CSMS selects a protocol not in this list, or omits the
	// Sec-WebSocket-Protocol response header entirely, Dial returns
	// [SubprotocolMismatchError].
	Subprotocols []string

	// TLSConfig overrides the default TLS configuration. Nil means use
	// the system default (full chain verification enabled).
	//
	// When [InsecureSkipVerify] is true, the implementor sets
	// InsecureSkipVerify on this config; callers need not set it directly.
	TLSConfig *tls.Config

	// InsecureSkipVerify disables TLS certificate verification when true.
	// Setting this to true emits a banner-level finding in every report.
	// It must never be set without an explicit operator opt-in.
	//
	// When true, the engine logs a WARNING to stderr before dialling.
	InsecureSkipVerify bool

	// BasicAuth, when not nil, sends an Authorization header with the
	// upgrade request (OCPP 1.6 Security Whitepaper, section 2.3).
	BasicAuth *BasicAuth

	// MaxFrameBytes is the maximum inbound WebSocket message size in bytes.
	// Zero means use the default (1 MiB).
	//
	// Frames that exceed this limit cause [Expect] to return
	// [FrameTooLargeError].
	MaxFrameBytes int64

	// HandshakeTimeout limits the time allowed for the WebSocket upgrade.
	// Zero means use the default (30 seconds).
	HandshakeTimeout time.Duration
}

// BasicAuth holds the credentials of HTTP Basic authentication.
type BasicAuth struct {
	// Username is the station identity: the last path segment of the
	// connection URL.
	Username string

	// Password is the password as bytes, not in the hexadecimal form of
	// the configuration key AuthorizationKey.
	Password []byte
}
