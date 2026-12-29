// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package control

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// FuzzDecodeError gives any answer of an adapter: the story gets an *Error with
// the operation and the status, whatever the body is.
func FuzzDecodeError(f *testing.F) {
	for _, seed := range []string{``, `{"error":"not_supported","message":"m"}`, `{"error":1}`, `null`, `[`, "<html>"} {
		f.Add(http.StatusNotImplemented, []byte(seed))
	}

	f.Fuzz(func(t *testing.T, status int, body []byte) {
		err := decodeError(OpSendCommand, &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(body))})

		var got *Error
		if !errors.As(err, &got) || got.Operation != OpSendCommand || got.StatusCode != status {
			t.Fatalf("decodeError(%d, %q) = %v", status, body, err)
		}

		if got.Error() == "" {
			t.Fatal("the error has no text")
		}
	})
}

// FuzzUsePassword gives any answer to a registration: the station gets a
// password that is not empty, or an error without the answer.
func FuzzUsePassword(f *testing.F) {
	for _, seed := range []string{
		`{"basicAuthPassword":"made"}`, `{"basicAuthPassword":"6d61"}`, `{"basicAuthPassword":""}`, `{"basicAuthPassword":1}`,
		`{"basicAuthPassword":"6d6164652d62792d7468652d63736d73"}`, `{"basicAuthPassword":"made"} made`, `{}`, `null`, `[`, ``,
	} {
		f.Add([]byte(seed), "2.0.1")
		f.Add([]byte(seed), ocppVersion16)
	}

	f.Fuzz(func(t *testing.T, answer []byte, version string) {
		var got []string

		err := usePassword(answer, api.StationRegistration{
			OCPPVersion: version, UsePassword: func(password string) { got = append(got, password) },
		})

		switch {
		case err == nil && (len(got) != 1 || got[0] == ""):
			t.Fatalf("usePassword(%q) gives %q without an error", answer, got)
		case err != nil && len(got) != 0:
			t.Fatalf("usePassword(%q) gives %q and the error %v", answer, got, err)
		case err != nil && !errors.Is(err, errNotJSON) && !errors.Is(err, errNoPassword) &&
			!errors.Is(err, errNotHex) && len(api.BrokenRequirements(err)) == 0:
			t.Fatalf("usePassword(%q): %v", answer, err)
		default:
		}
	})
}
