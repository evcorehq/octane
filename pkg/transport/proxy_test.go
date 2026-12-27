// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package transport

import (
	"crypto/tls"
	"net/http"
	"testing"
)

// A station uses the proxy of the environment with each security profile.
func Test_buildHTTPClient_proxy(t *testing.T) {
	t.Parallel()

	for _, config := range []*tls.Config{nil, {MinVersion: tls.VersionTLS12}} {
		transport, ok := buildHTTPClient(config, "csms.example.com").Transport.(*http.Transport)
		if !ok || transport.Proxy == nil {
			t.Errorf("with the TLS config %v the client ignores the proxy", config)
		}
	}
}
