// SPDX-License-Identifier: MIT

package transport

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/coder/websocket"
)

const (
	// defaultHandshakeTimeout is used when DialOptions.HandshakeTimeout is
	// zero.
	defaultHandshakeTimeout = 30 * time.Second

	// defaultMaxFrameBytes is used when DialOptions.MaxFrameBytes is zero
	// or negative. 1 MiB matches common OCPP-J server defaults.
	defaultMaxFrameBytes = int64(1 << 20)

	// inboundBufSize is the capacity of the inbound frame channel.
	// A slow keyword consumer is a programming error; this buffer prevents
	// the reader goroutine from blocking on a single slow Expect call while
	// still giving callers a window to drain.
	inboundBufSize = 64
)

// errUnsupportedScheme is returned when the URL scheme is not ws or wss.
var errUnsupportedScheme = errors.New(
	"transport: unsupported URL scheme (want ws or wss)",
)

// Dial opens a WebSocket connection to rawURL and returns a [Station] handle.
//
// rawURL must use the "ws" or "wss" scheme. Dial performs the WebSocket
// handshake with the subprotocol list in opts.Subprotocols and validates the
// server's selection. If the server selects a subprotocol not in the list (or
// omits the header entirely), Dial closes the connection and returns
// [*SubprotocolMismatchError]. If the server answers the upgrade request with
// a status other than 101, Dial returns [*UpgradeRefusedError].
//
// Dial always verifies the certificate of the server. The name of the server is
// in the subjectAltName or, without one, in the commonName (ADR 0044).
//
// The context passed to Dial governs the WebSocket upgrade only. The returned
// [Station] uses its own internal context for the reader goroutine; cancelling
// the Dial context after the handshake has no effect on the station.
func Dial(
	ctx context.Context,
	rawURL string,
	opts DialOptions,
) (*Handle, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("transport: invalid URL: %w", err)
	}

	if parsed.Scheme != "ws" && parsed.Scheme != "wss" {
		return nil, fmt.Errorf(
			"%w: got %q",
			errUnsupportedScheme,
			parsed.Scheme,
		)
	}

	conn, maxBytes, err := dialWebSocket(ctx, parsed, opts)
	if err != nil {
		return nil, err
	}

	return newStationHandle(
		context.WithoutCancel(ctx),
		conn,
		maxBytes,
	), nil
}

// dialWebSocket performs the raw WebSocket handshake and subprotocol
// validation. It returns the open connection and the effective max-bytes
// limit, or an error.
func dialWebSocket(
	ctx context.Context,
	address *url.URL,
	opts DialOptions,
) (*websocket.Conn, int64, error) {
	safeURL := sanitizeURL(address)

	maxBytes := opts.MaxFrameBytes
	if maxBytes <= 0 {
		maxBytes = defaultMaxFrameBytes
	}

	timeout := opts.HandshakeTimeout
	if timeout == 0 {
		timeout = defaultHandshakeTimeout
	}

	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	wsOpts := &websocket.DialOptions{
		HTTPClient:      buildHTTPClient(opts.TLSConfig, address.Hostname()),
		HTTPHeader:      buildHeader(opts.BasicAuth),
		Subprotocols:    opts.Subprotocols,
		CompressionMode: websocket.CompressionDisabled,
	}

	// A refused handshake leaves an idle connection. The connection of a
	// station is not idle, so it stays open.
	defer wsOpts.HTTPClient.CloseIdleConnections()

	conn, resp, err := websocket.Dial(dialCtx, address.String(), wsOpts)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}

	if err != nil {
		return nil, 0, wrapDialError(safeURL, resp, err)
	}

	conn.SetReadLimit(maxBytes)

	err = validateSubprotocol(conn, opts.Subprotocols)
	if err != nil {
		_ = conn.Close(websocket.StatusNormalClosure, "subprotocol mismatch")

		return nil, 0, err
	}

	return conn, maxBytes, nil
}

// sanitizeURL strips userinfo (credentials) from the parsed URL so that the
// result is safe to embed in log messages and error strings. This prevents
// credential leakage (CWE-532 / constitution principle X).
func sanitizeURL(parsed *url.URL) string {
	safe := *parsed
	safe.User = nil

	return safe.String()
}

// validateSubprotocol checks that the server chose a subprotocol from the
// requested list. It returns nil when the list is empty (caller has no
// preference). On mismatch it returns *SubprotocolMismatchError.
func validateSubprotocol(
	conn *websocket.Conn,
	subprotocols []string,
) error {
	negotiated := conn.Subprotocol()

	if len(subprotocols) == 0 || slices.Contains(subprotocols, negotiated) {
		return nil
	}

	return &SubprotocolMismatchError{
		Requested: subprotocols,
		Got:       negotiated,
	}
}

// buildTLSConfig derives the *tls.Config to use for the dial.
//
// A TLS 1.2 minimum version floor is always enforced — if the caller supplies
// a config with a lower MinVersion, it is raised to tls.VersionTLS12 per NIST
// SP 800-52 Rev. 2 and the OCA Security Profile for OCPP 1.6.
//
// The config verifies that the certificate of the server names host. given is
// cloned to avoid mutating a value shared by the caller. Nil means the defaults
// of crypto/tls.
func buildTLSConfig(given *tls.Config, host string) *tls.Config {
	cfg := given.Clone()
	if cfg == nil {
		cfg = new(tls.Config)
	}

	// Enforce TLS 1.2 floor regardless of caller-supplied value.
	if cfg.MinVersion < tls.VersionTLS12 {
		cfg.MinVersion = tls.VersionTLS12
	}

	verifyServer(cfg, host)

	return cfg
}

// buildHTTPClient returns an *http.Client with a transport of its own, which
// connects to host with the TLS config given. The transport is never the shared
// [http.DefaultTransport]: other code can close its idle connections while
// this dial takes one of them, and the dial then fails.
func buildHTTPClient(given *tls.Config, host string) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			// This config is for the connection to host through a proxy.
			TLSClientConfig: buildTLSConfig(given, host),
			// The first connection goes to host or to an https proxy, which has its
			// own name in its certificate.
			DialTLSContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				peer, _, err := net.SplitHostPort(address)
				if err != nil {
					return nil, fmt.Errorf("transport: address %q: %w", address, err)
				}

				dialer := tls.Dialer{Config: buildTLSConfig(given, peer)}

				return dialer.DialContext(ctx, network, address)
			},
		},
		// A redirect is an answer other than 101. A station that followed it
		// could send its password to another host, or without TLS.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// buildHeader returns the extra headers of the upgrade request: the
// Authorization header when auth is not nil.
func buildHeader(auth *BasicAuth) http.Header {
	if auth == nil {
		return nil
	}

	credentials := append([]byte(auth.Username+":"), auth.Password...)

	return http.Header{
		"Authorization": {"Basic " + base64.StdEncoding.EncodeToString(credentials)},
	}
}

// wrapDialError converts a raw dial error into a typed transport error where
// the cause is recognisable: an answer with a status other than 101, or a TLS
// failure. resp is nil when no answer came. safeURL has userinfo stripped.
func wrapDialError(safeURL string, resp *http.Response, cause error) error {
	if resp != nil && resp.StatusCode != http.StatusSwitchingProtocols {
		return &UpgradeRefusedError{URL: safeURL, StatusCode: resp.StatusCode}
	}

	if isTLSError(cause) {
		return &TLSValidationError{
			URL:   safeURL,
			Cause: cause,
		}
	}

	return fmt.Errorf("transport: dial %q: %w", safeURL, cause)
}

// isTLSError reports whether err originates from a TLS or x509 failure. It
// looks for "handshake failure" too, for older library versions, but not for
// "certificate", which the body of an HTTP error can hold.
func isTLSError(err error) bool {
	msg := err.Error()

	return slices.ContainsFunc([]string{"tls: ", "x509: ", "handshake failure"}, func(marker string) bool {
		return strings.Contains(msg, marker)
	})
}
