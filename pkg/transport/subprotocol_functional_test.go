// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package transport_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/transport"
)

// TestSubprotocolMismatch asserts that when the server negotiates none of the
// subprotocols requested, Dial returns *transport.SubprotocolMismatchError
// with the Got field set to the negotiated subprotocol: empty, because the
// server selected none.
func TestSubprotocolMismatch(t *testing.T) {
	t.Parallel()

	// A server that only speaks another subprotocol. A WebSocket server may
	// only select a subprotocol the client offered (RFC 6455 section 4.2.2),
	// so it accepts the connection without one, as a CSMS that does not speak
	// OCPP 1.6 would.
	const wrongSubprotocol = "ocpp_unsupported"

	srv := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
				Subprotocols: []string{wrongSubprotocol},
			})
			if err != nil {
				return
			}

			_, _, _ = conn.Read(r.Context())
		}),
	)
	defer srv.Close()

	wsURL := strings.Replace(srv.URL, "http://", "ws://", 1)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := transport.Dial(ctx, wsURL, transport.DialOptions{
		Subprotocols: []string{"ocpp1.6"},
	})
	if err == nil {
		t.Fatal("expected subprotocol mismatch error, got nil")
	}

	var mismatch *transport.SubprotocolMismatchError
	if !errors.As(err, &mismatch) {
		t.Fatalf(
			"expected *transport.SubprotocolMismatchError, got %T: %v",
			err,
			err,
		)
	}

	if mismatch.Got != "" {
		t.Errorf("Got = %q, want the empty subprotocol", mismatch.Got)
	}
}

// TestHandleSubprotocol asserts that Subprotocol returns the subprotocol the
// server named in its handshake response (OCPP-J 1.6 section 3.2), when the
// client offered several.
func TestHandleSubprotocol(t *testing.T) {
	t.Parallel()

	const ocpp16 = "ocpp1.6"

	srv := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
				Subprotocols: []string{ocpp16},
			})
			if err != nil {
				return
			}

			_, _, _ = conn.Read(r.Context())
		}),
	)
	defer srv.Close()

	wsURL := strings.Replace(srv.URL, "http://", "ws://", 1)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sta, err := transport.Dial(ctx, wsURL, transport.DialOptions{
		Subprotocols: []string{"ocpp0.1", ocpp16},
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer func() { _ = sta.Close() }()

	if got := sta.Subprotocol(); got != ocpp16 {
		t.Errorf("Subprotocol() = %q, want %q", got, ocpp16)
	}
}
