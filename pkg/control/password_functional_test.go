// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package control_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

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
		"password":       {http.StatusOK, `{"basicAuthPassword":"made"}`, "made", nil},
		"no password":    {http.StatusOK, `{}`, "", api.ErrSetup},
		"empty password": {http.StatusOK, `{"basicAuthPassword":""}`, "", api.ErrSetup},
		"null":           {http.StatusOK, `null`, "", api.ErrSetup},
		"not JSON":       {http.StatusOK, `made`, "", api.ErrSetup},
		"text after it":  {http.StatusOK, `{"basicAuthPassword":"made"} made`, "", api.ErrSetup},
		"no content":     {http.StatusNoContent, "", "", nil},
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

			if err != nil && strings.Contains(err.Error(), "made") {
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

	client := newClient(t, &fakeAdapter{status: http.StatusOK, body: `{"basicAuthPassword":"made"}`}, "", "")

	if err := client.RegisterStation(t.Context(), "CP01", version16()); err != nil {
		t.Errorf("RegisterStation: %v", err)
	}
}
