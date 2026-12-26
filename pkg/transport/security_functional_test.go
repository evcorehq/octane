// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package transport_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/transport"
)

const (
	stationIdentity = "CP01"
	// binaryPassword holds bytes that are not UTF-8 text: an
	// AuthorizationKey is binary data in hexadecimal form.
	binaryPassword = "\xff\x00:0123456789abc"
)

// basicAuthHandler upgrades a request with the right credentials and
// answers any other with status.
func basicAuthHandler(status int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		if !ok || user != stationIdentity || password != binaryPassword {
			w.WriteHeader(status)

			return
		}

		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"ocpp1.6"}})
		if err == nil {
			_ = conn.CloseNow()
		}
	})
}

func webSocketURL(server *httptest.Server) string {
	return "ws" + strings.TrimPrefix(server.URL, "http")
}

func rootsOf(server *httptest.Server) *x509.CertPool {
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())

	return roots
}

// OCPP 1.6 Security Whitepaper section 2.3: the user name is the station
// identity and the password is the binary AuthorizationKey.
func TestDialBasicAuth(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(basicAuthHandler(http.StatusUnauthorized))
	defer server.Close()

	station, err := transport.Dial(context.Background(), webSocketURL(server), transport.DialOptions{
		Subprotocols: []string{"ocpp1.6"},
		BasicAuth:    &transport.BasicAuth{Username: stationIdentity, Password: []byte(binaryPassword)},
	})
	if err != nil {
		t.Fatalf("Dial with the right password: %v", err)
	}

	_ = station.Close()
}

func TestDialRefusedUpgrade(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(basicAuthHandler(http.StatusUnauthorized))
	defer server.Close()

	for name, auth := range map[string]*transport.BasicAuth{
		"no password":    nil,
		"wrong password": {Username: stationIdentity, Password: []byte("wrong")},
	} {
		_, err := transport.Dial(context.Background(), webSocketURL(server), transport.DialOptions{BasicAuth: auth})

		refused, ok := errors.AsType[*transport.UpgradeRefusedError](err)
		if !ok {
			t.Errorf("%s: error %T (%v), want *UpgradeRefusedError", name, err, err)

			continue
		}

		if refused.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, refused.StatusCode)
		}

		if !strings.Contains(err.Error(), "401") {
			t.Errorf("%s: error text %q does not name the status", name, err)
		}
	}
}

// A station sends its password only to the address that it has. RFC 6455
// section 4.1 does not require a client to follow a redirect.
func TestDialFollowsNoRedirect(t *testing.T) {
	t.Parallel()

	var sent atomic.Bool

	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		sent.Store(true)
	}))
	defer other.Close()

	server := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer server.Close()

	_, err := transport.Dial(context.Background(), webSocketURL(server), transport.DialOptions{
		BasicAuth: &transport.BasicAuth{Username: stationIdentity, Password: []byte(binaryPassword)},
	})

	refused, ok := errors.AsType[*transport.UpgradeRefusedError](err)
	if !ok || refused.StatusCode != http.StatusTemporaryRedirect {
		t.Errorf("error %v, want an upgrade that status 307 refuses", err)
	}

	if sent.Load() {
		t.Error("the station followed the redirect")
	}
}

func TestDialNetworkErrorIsNotRefused(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.NotFoundHandler())
	endpoint := webSocketURL(server)
	server.Close()

	_, err := transport.Dial(context.Background(), endpoint, transport.DialOptions{})
	if err == nil {
		t.Fatal("Dial to a closed server: no error")
	}

	if _, ok := errors.AsType[*transport.UpgradeRefusedError](err); ok {
		t.Errorf("a network error counts as a refused upgrade: %v", err)
	}
}

func TestProbeTLS(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()

	endpoint := "wss" + strings.TrimPrefix(server.URL, "https") + "/ocpp"

	got, err := transport.ProbeTLS(
		context.Background(),
		endpoint,
		&tls.Config{ //nolint:gosec // the test pins the version
			RootCAs:    rootsOf(server),
			MinVersion: tls.VersionTLS12,
			MaxVersion: tls.VersionTLS12,
		},
	)
	if err != nil {
		t.Fatalf("ProbeTLS: %v", err)
	}

	if got.Version != tls.VersionTLS12 || len(got.PeerCertificates) == 0 {
		t.Errorf("ProbeTLS: version %#x with %d certificates", got.Version, len(got.PeerCertificates))
	}
}

func TestProbeTLSErrors(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()

	endpoint := "wss" + strings.TrimPrefix(server.URL, "https")

	_, err := transport.ProbeTLS(context.Background(), endpoint, &tls.Config{MinVersion: tls.VersionTLS12})
	if _, ok := errors.AsType[*transport.TLSValidationError](err); !ok {
		t.Errorf("unknown CA: error %T (%v), want *TLSValidationError", err, err)
	}

	for _, bad := range []string{"ws://localhost:1", "://", "wss://"} {
		if _, err := transport.ProbeTLS(context.Background(), bad, nil); err == nil {
			t.Errorf("ProbeTLS(%q): no error", bad)
		}
	}
}
