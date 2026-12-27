// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"net/http"
	"testing"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// namedState returns a state whose CSMS has a certificate with commonName, and
// with names in the subjectAltName. The station trusts its CA. The CSMS takes
// every station.
func namedState(t *testing.T, commonName string, names ...string) *mock.State {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	subject := pkix.Name{CommonName: commonName, Organization: []string{"EVCore"}}
	certificate, leaf := newNamedCertificate(t, subject, key, names...)

	accept := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{subprotocolOCPP16}})
	})
	address := startTLS(t, accept, &tls.Config{
		MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{certificate},
	})

	roots := x509.NewCertPool()
	roots.AddCert(leaf)

	state := mock.NewMockState()
	state.SetCSMSBaseURL(address)
	state.SetSecurity(api.Security{TLSURL: address, RootCAs: roots, StationPassword: stationPassword})

	return state
}

// A station checks the name of the CSMS in its certificate (OCPP 2.0.1 Part 2,
// A00.FR.309). A certificate should have no subjectAltName, except when the CSMS
// has more than one address (A00.FR.511).
func Test_lifecycle_serverName(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		commonName string
		names      []string
		valid      bool
	}{
		"only a commonName":               {serverHost, nil, true},
		"another commonName":              {"csms.example.com", nil, false},
		"commonName of a parent":          {"*." + serverHost, nil, false},
		"two addresses":                   {"csms.example.com", []string{"csms.example.com", serverHost}, true},
		"commonName that no address has":  {"csms.example.com", []string{serverHost}, false},
		"right commonName, other address": {serverHost, []string{"csms.example.com"}, false},
		"wildcard in both":                {"*.example.com", []string{"*.example.com", serverHost}, false},
		"wildcard for the commonName":     {"csms.example.com", []string{"*.example.com", serverHost}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			state := namedState(t, test.commonName, test.names...)

			if err := run(t, state, patternCertificate, nil); (err == nil) != test.valid {
				t.Errorf("certificate step: error %v, want valid %t", err, test.valid)
			}
		})
	}
}

// Every connection of a station takes a certificate with only a commonName, and
// trusts the CAs of the run, also a connection without a security profile.
func Test_lifecycle_serverName_everyConnection(t *testing.T) {
	t.Parallel()

	for _, step := range []struct {
		pattern string
		args    map[string]any
	}{
		{patternConnect, nil},
		{patternConnectProfile, profileArgs(0)},
		{patternConnectProfile, profileArgs(1)},
		{patternConnectProfile, profileArgs(2)},
		{patternOldTLS, nil},
	} {
		for name, names := range map[string][]string{"commonName": nil, "subjectAltName": {serverHost}} {
			if err := run(t, namedState(t, serverHost, names...), step.pattern, step.args); err != nil {
				t.Errorf("%s with a %s: %v", step.pattern, name, err)
			}
		}

		if step.pattern == patternOldTLS {
			continue
		}

		if err := run(t, namedState(t, "csms.example.com"), step.pattern, step.args); err == nil {
			t.Errorf("%s: no error for the certificate of another CSMS", step.pattern)
		}
	}

	untrusted := namedState(t, serverHost)
	security := untrusted.Security()
	security.RootCAs = x509.NewCertPool()
	untrusted.SetSecurity(security)

	if err := run(t, untrusted, patternConnectProfile, profileArgs(2)); err == nil {
		t.Error("no error for a certificate of an unknown CA")
	}
}

// The step that offers subprotocols connects in the same way.
func Test_lifecycle_serverName_subprotocols(t *testing.T) {
	t.Parallel()

	state := namedState(t, serverHost)
	if err := run(t, state, patternOffer, map[string]any{"subprotocols": subprotocolOCPP16}); err != nil {
		t.Fatal(err)
	}

	if _, err := state.Station(stationHandle); err != nil {
		t.Errorf("the station did not connect: %v", err)
	}
}
