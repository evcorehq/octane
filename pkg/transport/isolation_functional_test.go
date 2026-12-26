// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package transport_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/transport"
)

// TestDial_SharesNoConnection asserts that a dial takes no connection that an
// earlier dial left in [http.DefaultTransport]. Other code closes the idle
// connections of that transport at any moment, as [httptest.Server.Close]
// does, and a dial that uses one of them can then fail.
func TestDial_SharesNoConnection(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		},
	))
	defer srv.Close()

	address := strings.Replace(srv.URL, "http://", "ws://", 1)

	// The first refusal leaves an idle connection.
	for range 2 {
		var got httptrace.GotConnInfo

		trace := new(httptrace.ClientTrace)
		trace.GotConn = func(info httptrace.GotConnInfo) { got = info }

		_, err := transport.Dial(
			httptrace.WithClientTrace(testContext(t), trace),
			address,
			transport.DialOptions{Subprotocols: []string{subprotocol}},
		)

		var refused *transport.UpgradeRefusedError
		if !errors.As(err, &refused) {
			t.Fatalf("Dial = %v, want the refusal of the server", err)
		}

		if got.Conn == nil || got.Reused {
			t.Errorf("connection = %+v, want a new one", got)
		}
	}
}
