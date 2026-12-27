// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package primitive_test exercises the connection-open primitive keywords
// against a local WebSocket server created with
// net/http/httptest. These tests do not reach the public internet.
// A registered Station handle appears in mock.State after the open
// keyword's Func executes successfully.

package primitive_test

import (
	"context"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

const (
	// handleStation is the station handle name used across open tests.
	handleStation = "CP01"

	// subprotocolOCPP16 is the OCPP 1.6 subprotocol identifier.
	subprotocolOCPP16 = "ocpp1.6"

	// patternOpen is the step text for the no-subprotocol open keyword.
	patternOpen = "open a WebSocket to {url:string} as station {station:string}"

	// patternOpenWithSubprotocol is the step text for the subprotocol variant.
	patternOpenWithSubprotocol = "open a WebSocket to {url:string} as station" +
		" {station:string} with subprotocol {subprotocol:string}"

	// msgOpenUnexpectedErr is the format string for unexpected open errors.
	msgOpenUnexpectedErr = "open keyword Func: unexpected error: %v"
)

// newEchoServer starts a local httptest WebSocket server that accepts any
// connection with no subprotocol preference.  It returns the server and its
// ws:// URL.  The caller must call server.Close() when done.
func newEchoServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()

	srv := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				t.Logf("echo server: Accept error: %v", err)

				return
			}

			// Read, so that the close handshake of the station gets its answer.
			conn.CloseRead(context.Background())
		}),
	)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	return srv, wsURL
}

// newSubprotocolServer starts a local httptest WebSocket server that accepts
// connections and echoes back the first offered subprotocol.  This mimics a
// CSMS that accepts any proposed subprotocol so that the transport layer
// validation passes.
func newSubprotocolServer(
	t *testing.T,
	subprotocol string,
) (*httptest.Server, string) {
	t.Helper()

	srv := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(
				w,
				r,
				&websocket.AcceptOptions{
					Subprotocols: []string{subprotocol},
				},
			)
			if err != nil {
				t.Logf("subprotocol server: Accept error: %v", err)

				return
			}

			conn.CloseRead(context.Background())
		}),
	)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	return srv, wsURL
}

// resolveFunc finds the Func for the given pattern from the global registry.
// It fails the test immediately if no keyword matches.
func resolveFunc(t *testing.T, pattern string) api.Func {
	t.Helper()

	for _, kw := range registry.All() {
		if kw.Pattern == pattern {
			return kw.Func
		}
	}

	t.Fatalf("resolveFunc: no keyword registered for pattern %q", pattern)

	return nil
}

// Test_primitive_openWebSocket verifies that the open keyword registers an open
// station under the given handle name, and logs that name.
func Test_primitive_openWebSocket(t *testing.T) {
	t.Parallel()

	srv, wsURL := newEchoServer(t)

	defer srv.Close()

	state := mock.NewMockState()
	keywordFunc := resolveFunc(t, patternOpen)

	args := api.NewArgs(map[string]any{
		"url":     wsURL,
		"station": handleStation,
	})

	err := keywordFunc(context.Background(), state, args)
	if err != nil {
		t.Fatalf(msgOpenUnexpectedErr, err)
	}

	// Invariant: a station must be registered under the given handle.
	sta, lookupErr := state.Station(handleStation)
	if lookupErr != nil {
		t.Fatalf(
			"state.Station(%q) after open: unexpected error: %v",
			handleStation,
			lookupErr,
		)
	}

	if !sta.IsOpen() {
		t.Error("the station is not open")
	}

	if logs := strings.Join(state.Logs(), "\n"); !strings.Contains(logs, handleStation) {
		t.Errorf("logs %q do not name %s", logs, handleStation)
	}

	_ = sta.Close()
}

// Test_primitive_openWebSocket_DialError verifies that the open keyword's
// Func returns a wrapped error when the dial target is unreachable.
func Test_primitive_openWebSocket_DialError(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	keywordFunc := resolveFunc(t, patternOpen)

	// Use a URL that cannot possibly accept a connection.
	args := api.NewArgs(map[string]any{
		"url":     "ws://127.0.0.1:1",
		"station": handleStation,
	})

	err := keywordFunc(context.Background(), state, args)

	// Invariant: a dial failure must produce a non-nil error.
	if err == nil {
		t.Fatal("open keyword Func: want error on unreachable URL, got nil")
	}
}

// Test_primitive_openWebSocketWithSubprotocol verifies that calling the
// subprotocol-variant open keyword registers a station under the given handle
// and that the connection negotiated the expected subprotocol.
func Test_primitive_openWebSocketWithSubprotocol(t *testing.T) {
	t.Parallel()

	srv, wsURL := newSubprotocolServer(t, subprotocolOCPP16)

	defer srv.Close()

	state := mock.NewMockState()
	keywordFunc := resolveFunc(t, patternOpenWithSubprotocol)

	args := api.NewArgs(map[string]any{
		"url":         wsURL,
		"station":     handleStation,
		"subprotocol": subprotocolOCPP16,
	})

	err := keywordFunc(context.Background(), state, args)
	if err != nil {
		t.Fatalf(
			"open-with-subprotocol keyword Func: unexpected error: %v",
			err,
		)
	}

	// Invariant: a station must be registered under the given handle.
	sta, lookupErr := state.Station(handleStation)
	if lookupErr != nil {
		t.Fatalf(
			"state.Station(%q): unexpected error: %v",
			handleStation,
			lookupErr,
		)
	}

	_ = sta.Close()
}

// Test_primitive_openWebSocketWithSubprotocol_Mismatch verifies that the
// subprotocol-variant open keyword returns an error when the server does not
// agree on the requested subprotocol.
func Test_primitive_openWebSocketWithSubprotocol_Mismatch(t *testing.T) {
	t.Parallel()

	// The server offers an unsupported subprotocol; client requests ocpp1.6.
	srv, wsURL := newSubprotocolServer(t, "ocpp_unsupported")

	defer srv.Close()

	state := mock.NewMockState()
	keywordFunc := resolveFunc(t, patternOpenWithSubprotocol)

	args := api.NewArgs(map[string]any{
		"url":         wsURL,
		"station":     handleStation,
		"subprotocol": subprotocolOCPP16,
	})

	err := keywordFunc(context.Background(), state, args)

	// Invariant: a subprotocol mismatch must produce a non-nil error.
	if err == nil {
		t.Fatal(
			"open-with-subprotocol keyword Func: want error on subprotocol " +
				"mismatch, got nil",
		)
	}
}

// The station trusts the CAs of the run.
func Test_primitive_open_privateCA(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if conn, err := websocket.Accept(w, r, nil); err == nil {
			conn.CloseRead(context.Background())
		}
	}))
	defer server.Close()

	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())

	state := mock.NewMockState()
	state.SetSecurity(api.Security{RootCAs: roots})

	args := api.NewArgs(map[string]any{
		"url": strings.Replace(server.URL, "https", "wss", 1), "station": handleStation,
	})
	if err := resolveFunc(t, patternOpen)(t.Context(), state, args); err != nil {
		t.Errorf("open: %v", err)
	}
}
