// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// logServer takes an upload with the right password, and shows a page.
func logServer(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		return
	}

	body, err := io.ReadAll(request.Body)

	_, password, _ := request.BasicAuth()
	if password != "secret" {
		writer.WriteHeader(http.StatusUnauthorized)

		return
	}

	if err != nil || len(body) == 0 {
		writer.WriteHeader(http.StatusBadRequest)

		return
	}

	writer.WriteHeader(http.StatusCreated)
}

// withLocation gives the story the value "location".
func withLocation(t *testing.T, s script, location string) {
	t.Helper()

	s.state.SetRunValue("location", []byte(`"`+location+`"`))
	s.pass(t, `the run has the value "location"`)
}

const uploads = `station "CP01" uploads a file to "<location>"`

// The station uses the userinfo of the location, and trusts the certificate
// authorities of the run.
func Test_stationUploads(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(logServer))
	t.Cleanup(server.Close)

	s := newScript21()
	withLocation(t, s, strings.Replace(server.URL, "://", "://user:secret@", 1))
	s.fail(t, uploads+` and gets HTTP status "201"`, "certificate")

	security := s.state.Security()
	security.RootCAs = x509.NewCertPool()
	security.RootCAs.AddCert(server.Certificate())
	s.state.SetSecurity(security)

	s.pass(t,
		uploads+` and gets HTTP status "201"`,
		uploads+` and gets HTTP status "2xx"`,
		uploads+` without credentials and gets HTTP status "401"`,
		`a driver of station "CP01" opens "<location>" and gets HTTP status "200"`,
	)
	s.fail(t, uploads+` without credentials and gets HTTP status "2xx"`, "401, want 2xx")
	s.fail(t, `a driver of station "CP01" opens "<location>" and gets HTTP status "404"`, "200, want 404")

	for _, line := range s.state.Logs() {
		if strings.Contains(line, "secret") {
			t.Errorf("the log shows the password: %s", line)
		}
	}
}

// The station uploads to the location that the CSMS gave, and to no other one.
func Test_stationUploads_redirect(t *testing.T) {
	t.Parallel()

	var uploaded atomic.Bool

	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		uploaded.Store(request.Method != http.MethodGet)
	}))
	t.Cleanup(other.Close)

	server := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	t.Cleanup(server.Close)

	s := newScript21()
	withLocation(t, s, server.URL)
	s.pass(t,
		uploads+` and gets HTTP status "307"`,
		`a driver of station "CP01" opens "<location>" and gets HTTP status "200"`,
	)

	if uploaded.Load() {
		t.Error("the station uploaded the file to another address")
	}
}

// An error does not show the password in the location.
func Test_stationUploads_fails(t *testing.T) {
	t.Parallel()

	for location, want := range map[string]string{
		"ftp://USER@host/logs":     "http or https",
		"http://USER@host:x/logs":  "http or https",
		"/logs":                    "http or https",
		"http://USER@127.0.0.1:1/": "send the request",
	} {
		s := newScript21()
		withLocation(t, s, strings.Replace(location, "USER", "user:secret", 1))

		for _, text := range []string{uploads, `a driver of station "CP01" opens "<location>"`} {
			text += ` and gets HTTP status "2xx"`
			s.fail(t, text, want)

			if err := s.step(t, text); err != nil && strings.Contains(err.Error(), "secret") {
				t.Errorf("the error shows the password: %v", err)
			}
		}
	}

	s := newScript21()
	s.fail(t, `station "CP01" uploads a file to "<any>" and gets HTTP status "2xx"`, "only an expected payload")
}
