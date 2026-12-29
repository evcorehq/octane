// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package control_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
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
		"password":        {http.StatusOK, `{"basicAuthPassword":"6d616465"}`, "6d616465", nil},
		"not hexadecimal": {http.StatusOK, `{"basicAuthPassword":"made"}`, "", api.ErrSetup},
		"no password":     {http.StatusOK, `{}`, "", api.ErrSetup},
		"empty password":  {http.StatusOK, `{"basicAuthPassword":""}`, "", api.ErrSetup},
		"null":            {http.StatusOK, `null`, "", api.ErrSetup},
		"not JSON":        {http.StatusOK, `made`, "", api.ErrSetup},
		"text after it":   {http.StatusOK, `{"basicAuthPassword":"6d616465"} 6d616465`, "", api.ErrSetup},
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

			if err != nil && (strings.Contains(err.Error(), "made") || strings.Contains(err.Error(), "6d616465")) {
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

	client := newClient(t, &fakeAdapter{status: http.StatusOK, body: `{"basicAuthPassword":"6d616465"}`}, "", "")

	if err := client.RegisterStation(t.Context(), "CP01", version16()); err != nil {
		t.Errorf("RegisterStation: %v", err)
	}
}

// OCPP 2.0.1 has the password itself.
func TestClientRegisterStation_textPassword(t *testing.T) {
	t.Parallel()

	client := newClient(t, &fakeAdapter{status: http.StatusOK, body: `{"basicAuthPassword":"made"}`}, "", "")

	got := ""

	err := client.RegisterStation(t.Context(), "CP01", api.StationRegistration{
		OCPPVersion: "2.0.1", UsePassword: func(password string) { got = password },
	})
	if err != nil || got != "made" {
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
