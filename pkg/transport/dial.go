// SPDX-License-Identifier: MIT

package transport

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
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

	// noMaxBytes indicates that MaxFrameBytes is unset (use default).
	noMaxBytes = 0

	// noTimeout indicates that HandshakeTimeout is unset (use default).
	noTimeout = 0

	// noSubprotocols indicates that the subprotocols list is empty.
	noSubprotocols = 0

	// zeroMaxBytes is the zero int64 returned for maxBytes on error paths.
	// Required by the add-constant linter rule.
	zeroMaxBytes = int64(0)
)

// errUnsupportedScheme is returned when the URL scheme is not ws or wss.
var errUnsupportedScheme = errors.New(
	"transport: unsupported URL scheme (want ws or wss)",
)

// allowedSchemes returns the set of URL schemes accepted by Dial.
func allowedSchemes() map[string]struct{} {
	return map[string]struct{}{
		"ws":  {},
		"wss": {},
	}
}

// Dial opens a WebSocket connection to rawURL and returns a [Station] handle.
//
// rawURL must use the "ws" or "wss" scheme. Dial performs the WebSocket
// handshake with the subprotocol list in opts.Subprotocols and validates the
// server's selection. If the server selects a subprotocol not in the list (or
// omits the header entirely), Dial closes the connection and returns
// [*SubprotocolMismatchError]. If the server answers the upgrade request with
// a status other than 101, Dial returns [*UpgradeRefusedError].
//
// TLS verification is on by default. Setting [DialOptions.InsecureSkipVerify]
// to true disables certificate validation and emits a WARNING via [log/slog].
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

	if _, ok := allowedSchemes()[parsed.Scheme]; !ok {
		return nil, fmt.Errorf(
			"%w: got %q",
			errUnsupportedScheme,
			parsed.Scheme,
		)
	}

	safeURL := sanitizeURL(parsed)

	conn, maxBytes, err := dialWebSocket(ctx, rawURL, safeURL, opts)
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
	rawURL string,
	safeURL string,
	opts DialOptions,
) (*websocket.Conn, int64, error) {
	tlsCfg := buildTLSConfig(safeURL, opts)

	maxBytes := opts.MaxFrameBytes
	if maxBytes <= noMaxBytes {
		maxBytes = defaultMaxFrameBytes
	}

	timeout := opts.HandshakeTimeout
	if timeout == noTimeout {
		timeout = defaultHandshakeTimeout
	}

	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	wsOpts := new(websocket.DialOptions)
	wsOpts.Subprotocols = opts.Subprotocols
	wsOpts.CompressionMode = websocket.CompressionDisabled
	wsOpts.HTTPClient = buildHTTPClient(tlsCfg)
	wsOpts.HTTPHeader = buildHeader(opts.BasicAuth)

	// A refused handshake leaves an idle connection. The connection of a
	// station is not idle, so it stays open.
	defer wsOpts.HTTPClient.CloseIdleConnections()

	conn, resp, err := websocket.Dial(dialCtx, rawURL, wsOpts)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}

	if err != nil {
		return nil, zeroMaxBytes, wrapDialError(safeURL, resp, err)
	}

	conn.SetReadLimit(maxBytes)

	err = validateSubprotocol(conn, opts.Subprotocols)
	if err != nil {
		_ = conn.Close(websocket.StatusNormalClosure, "subprotocol mismatch")

		return nil, zeroMaxBytes, err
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
	if len(subprotocols) == noSubprotocols {
		return nil
	}

	negotiated := conn.Subprotocol()

	if contains(subprotocols, negotiated) {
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
// If opts.InsecureSkipVerify is true a warning is logged and the config's
// InsecureSkipVerify field is set. The original config is cloned to avoid
// mutating a value shared by the caller.
func buildTLSConfig(safeURL string, opts DialOptions) *tls.Config {
	if !opts.InsecureSkipVerify && opts.TLSConfig == nil {
		return nil // nil → system defaults, always TLS 1.2+ in modern Go
	}

	base := opts.TLSConfig
	if base == nil {
		base = new(tls.Config)
	}

	cfg := base.Clone()

	// Enforce TLS 1.2 floor regardless of caller-supplied value.
	if cfg.MinVersion < tls.VersionTLS12 {
		cfg.MinVersion = tls.VersionTLS12
	}

	if opts.InsecureSkipVerify {
		slog.Warn(
			"TLS certificate verification is disabled",
			"url", safeURL,
			"note", "insecure-skip-verify is set; every report will carry a "+
				"banner-level finding",
		)

		cfg.InsecureSkipVerify = true
	}

	return cfg
}

// buildHTTPClient returns an *http.Client with a transport of its own, which
// uses tlsCfg when it is not nil. The transport is never the shared
// [http.DefaultTransport]: other code can close its idle connections while
// this dial takes one of them, and the dial then fails.
func buildHTTPClient(tlsCfg *tls.Config) *http.Client {
	transport := new(http.Transport)
	transport.TLSClientConfig = tlsCfg

	if tlsCfg == nil {
		// As the shared transport does for ws:// URLs.
		transport.Proxy = http.ProxyFromEnvironment
	}

	client := new(http.Client)
	client.Transport = transport

	return client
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

// isTLSError reports whether err originates from a TLS or x509 failure.
// Prefixes "tls: " and "x509: " are checked first; "handshake failure" is
// kept as a fallback for older library versions. The broad "certificate"
// marker was removed to avoid false positives from CSMS error bodies.
func isTLSError(err error) bool {
	if err == nil {
		return false
	}

	msg := err.Error()

	for _, marker := range tlsErrorMarkers() {
		if strings.Contains(msg, marker) {
			return true
		}
	}

	return false
}

// tlsErrorMarkers returns the slice of substrings that identify TLS/x509
// errors. Deliberately narrow: "certificate" was removed (too broad — a CSMS
// could return "certificate" in an HTTP 400 body, causing a false
// TLSValidationError).
func tlsErrorMarkers() []string {
	return []string{
		"tls: ",
		"x509: ",
		"handshake failure",
	}
}

// contains reports whether needle is an element of haystack.
func contains(haystack []string, needle string) bool {
	return slices.Contains(haystack, needle)
}
