// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package control_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

func TestClientRegisterStation_passwordOfTheCSMS(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		status int
		body   string
		want   string
		err    error
	}{
		"password":        {http.StatusOK, `{"basicAuthPassword":"6d6164652d62792d7468652d63736d73"}`, "6d6164652d62792d7468652d63736d73", nil},
		"not hexadecimal": {http.StatusOK, `{"basicAuthPassword":"made"}`, "", api.ErrSetup},
		"no password":     {http.StatusOK, `{}`, "", api.ErrSetup},
		"empty password":  {http.StatusOK, `{"basicAuthPassword":""}`, "", api.ErrSetup},
		"null":            {http.StatusOK, `null`, "", api.ErrSetup},
		"not JSON":        {http.StatusOK, `made`, "", api.ErrSetup},
		"text after it":   {http.StatusOK, `{"basicAuthPassword":"6d6164652d62792d7468652d63736d73"} 6d6164652d62792d7468652d63736d73`, "", api.ErrSetup},
		"no content":      {http.StatusNoContent, "", "", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			adapter := &fakeAdapter{status: test.status, body: test.body}
			client := newClient(t, adapter, "", "")

			got := ""
			err := client.RegisterStation(t.Context(), "CP01", api.StationRegistration{
				OCPPVersion: "1.6", SecurityProfile: 1, BasicAuthPassword: "given",
				UsePassword: func(password string) { got = password },
			})

			if got != test.want || !errors.Is(err, test.err) {
				t.Errorf("password %q, error %v; want %q, %v", got, err, test.want, test.err)
			}

			if err != nil &&
				(strings.Contains(err.Error(), "made") || strings.Contains(err.Error(), "6d6164652d62792d7468652d63736d73")) {
				t.Errorf("the error has the answer: %v", err)
			}

			if strings.Contains(adapter.last(t).body, "UsePassword") {
				t.Error("the request has the callback")
			}
		})
	}
}

// An adapter can answer with a password to a caller that does not use one.
func TestClientRegisterStation_passwordNotUsed(t *testing.T) {
	t.Parallel()

	client := newClient(
		t,
		&fakeAdapter{status: http.StatusOK, body: `{"basicAuthPassword":"6d6164652d62792d7468652d63736d73"}`},
		"",
		"",
	)

	if err := client.RegisterStation(t.Context(), "CP01", version16()); err != nil {
		t.Errorf("RegisterStation: %v", err)
	}
}

// OCPP 2.0.1 has the password itself.
func TestClientRegisterStation_textPassword(t *testing.T) {
	t.Parallel()

	client := newClient(
		t,
		&fakeAdapter{status: http.StatusOK, body: `{"basicAuthPassword":"made-by-the-csms"}`},
		"",
		"",
	)

	got := ""

	err := client.RegisterStation(t.Context(), "CP01", api.StationRegistration{
		OCPPVersion: "2.0.1", UsePassword: func(password string) { got = password },
	})
	if err != nil || got != "made-by-the-csms" {
		t.Errorf("password %q, error %v", got, err)
	}
}

// A body that breaks off can hold a part of the password in its error.
func TestClientRegisterStation_brokenBody(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		stream, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)

			return
		}

		_, _ = io.WriteString(stream, "HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\n\r\n0\r\nsecret made\r\n\r\n")
		_ = stream.Close()
	}))
	t.Cleanup(server.Close)

	client, err := control.New(server.URL, "", server.Client())
	if err != nil {
		t.Fatal(err)
	}

	err = client.RegisterStation(t.Context(), "CP01", version16())
	if !errors.Is(err, api.ErrSetup) || strings.Contains(err.Error(), "made") {
		t.Errorf("RegisterStation: %v", err)
	}
}

// A password that the CSMS made follows the rules of the OCPP version. One that
// breaks them is a fault of the CSMS and not of the setup (ADR 0050).
func TestClientRegisterStation_passwordBreaksTheSpec(t *testing.T) {
	t.Parallel()

	const (
		basicAuth = api.SecurityProfileBasicAuth
		tls       = api.SecurityProfileTLS
	)

	for name, test := range map[string]struct {
		version  string
		password string
		want     string
		profile  int
	}{
		"1.6, 15 bytes":             {"1.6", strings.Repeat("6d", 15), "A00.FR.205", basicAuth},
		"1.6, 16 bytes":             {"1.6", strings.Repeat("6d", 16), "", basicAuth},
		"1.6, 20 bytes":             {"1.6", strings.Repeat("6D", 20), "", basicAuth},
		"1.6, 21 bytes":             {"1.6", strings.Repeat("6d", 21), "A00.FR.205", basicAuth},
		"1.6, 40 bytes with TLS":    {"1.6", strings.Repeat("6d", 40), "A00.FR.304", tls},
		"2.0.1, 15 characters":      {"2.0.1", strings.Repeat("m", 15), "A00.FR.205", basicAuth},
		"2.0.1, 16 characters":      {"2.0.1", strings.Repeat("m", 16), "", basicAuth},
		"2.0.1, 64 characters":      {"2.0.1", strings.Repeat("m", 64), "", basicAuth},
		"2.0.1, 65 characters":      {"2.0.1", strings.Repeat("m", 65), "A00.FR.205", basicAuth},
		"2.1, a space, with TLS":    {"2.1", "made by the csms", "A00.FR.304", tls},
		"2.1, all other characters": {"2.1", "*-_=:+|@.0123456", "", basicAuth},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := newClient(t, &fakeAdapter{
				status: http.StatusOK, body: `{"basicAuthPassword":"` + test.password + `"}`,
			}, "", "")

			got := ""

			err := client.RegisterStation(t.Context(), "CP01", api.StationRegistration{
				OCPPVersion: test.version, SecurityProfile: test.profile,
				UsePassword: func(password string) { got = password },
			})

			if test.want == "" {
				if err != nil || got != test.password {
					t.Errorf("password %q, error %v; want %q", got, err, test.password)
				}

				return
			}

			if broken := api.BrokenRequirements(err); !slices.Equal(broken, []string{test.want}) || got != "" {
				t.Errorf("password %q, error %v breaks %q, want %q", got, err, broken, test.want)
			}

			if err == nil || errors.Is(err, api.ErrSetup) || strings.Contains(err.Error(), test.password) {
				t.Errorf("error %v blames the setup or has the password", err)
			}
		})
	}
}
