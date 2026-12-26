// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package control

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"testing"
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
