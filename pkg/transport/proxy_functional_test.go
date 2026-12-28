// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package transport

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// proxyTo returns an https proxy that sends every connection to the server at
// address.
func proxyTo(t *testing.T, address string) *httptest.Server {
	t.Helper()

	proxy := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		server, err := new(net.Dialer).DialContext(r.Context(), "tcp", address)
		if err != nil {
			t.Error(err)

			return
		}

		w.WriteHeader(http.StatusOK)

		client, buffered, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)

			return
		}

		go func() {
			// The server can have read the first byte of the client before Hijack.
			_, _ = io.Copy(server, buffered)
			_ = server.Close()
		}()

		_, _ = io.Copy(client, server)
		_ = client.Close()
	}))
	t.Cleanup(proxy.Close)

	return proxy
}

// An https proxy has its own name in its certificate, not the one of the CSMS. The
// certificates of this test have the names 127.0.0.1 and example.com.
func Test_buildHTTPClient_proxyName(t *testing.T) {
	t.Parallel()

	csms := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(csms.Close)

	proxy, err := url.Parse(proxyTo(t, csms.Listener.Addr().String()).URL)
	if err != nil {
		t.Fatal(err)
	}

	roots := x509.NewCertPool()
	roots.AddCert(csms.Certificate())

	for host, valid := range map[string]bool{"csms.example.com": true, "csms.example.net": false} {
		client := buildHTTPClient(&tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}, host)

		transport, ok := client.Transport.(*http.Transport)
		if !ok {
			t.Fatalf("transport %T", client.Transport)
		}

		transport.Proxy = http.ProxyURL(proxy)

		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://"+host, nil)
		if err != nil {
			t.Fatal(err)
		}

		response, err := client.Do(request)
		if (err == nil) != valid {
			t.Errorf("%s: error %v, want valid %t", host, err, valid)
		}

		if err == nil {
			_ = response.Body.Close()
		}

		client.CloseIdleConnections()
	}
}
