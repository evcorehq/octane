// SPDX-License-Identifier: MIT

package transport

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
)

// defaultTLSPort is the port of a wss URL that names none (RFC 6455
// section 3).
const defaultTLSPort = "443"

// errNotTLSEndpoint is returned by ProbeTLS for a URL without the wss
// scheme or without a host.
var errNotTLSEndpoint = errors.New("transport: want a wss URL with a host")

// ProbeTLS opens a TLS connection to the host of rawURL, a wss URL, closes
// it, and returns what the handshake agreed on. It sends no HTTP request and
// no OCPP message. It connects directly, without the proxy of the environment
// that [Dial] uses.
//
// cfg says what the client offers: TLS versions, cipher suites, and the CAs
// it trusts. Unlike [Dial], ProbeTLS keeps the lowest TLS version of cfg,
// so a caller can check that a server refuses an old version. A nil cfg
// means the defaults of crypto/tls. It verifies the certificate as [Dial] does.
// A failed handshake returns
// [*TLSValidationError].
func ProbeTLS(ctx context.Context, rawURL string, cfg *tls.Config) (tls.ConnectionState, error) {
	none := tls.ConnectionState{}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return none, fmt.Errorf("transport: invalid URL: %w", err)
	}

	if parsed.Scheme != "wss" || parsed.Hostname() == "" {
		return none, fmt.Errorf("%w: got %q", errNotTLSEndpoint, sanitizeURL(parsed))
	}

	port := parsed.Port()
	if port == "" {
		port = defaultTLSPort
	}

	ctx, cancel := context.WithTimeout(ctx, defaultHandshakeTimeout)
	defer cancel()

	config := cfg.Clone()
	if config == nil {
		config = new(tls.Config)
	}

	verifyServer(config, parsed.Hostname())

	dialer := &tls.Dialer{Config: config}

	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(parsed.Hostname(), port))
	if err != nil {
		return none, wrapDialError(sanitizeURL(parsed), nil, err)
	}

	defer func() { _ = conn.Close() }()

	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		return none, fmt.Errorf("transport: %T is not a TLS connection", conn)
	}

	return tlsConn.ConnectionState(), nil
}
