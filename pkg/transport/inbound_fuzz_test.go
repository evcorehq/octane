// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package transport

import (
	"encoding/json"
	"testing"

	"github.com/coder/websocket"
)

// FuzzReadInbound checks that every WebSocket message reaches the story: a JSON
// array with its exact text, and any other one as an error with it.
func FuzzReadInbound(f *testing.F) {
	for _, seed := range []string{`[3,"1",{}]`, `[]`, `{}`, `null`, ``, `[3,"1",{}]]`, "[\"\xff\"]", ` [1] `, `[1e400]`} {
		f.Add(true, []byte(seed))
		f.Add(false, []byte(seed))
	}

	f.Fuzz(func(t *testing.T, isText bool, data []byte) {
		kind := websocket.MessageBinary
		if isText {
			kind = websocket.MessageText
		}

		var array []json.RawMessage

		isArray := isText && json.Unmarshal(data, &array) == nil && array != nil

		got := readInbound(kind, data)
		if !isArray {
			if got.invalid == nil || got.invalid.Binary == isText || string(got.invalid.Data) != string(data) {
				t.Fatalf("readInbound(%v, %q) = %+v, want an invalid message", kind, data, got)
			}

			if got.invalid.Error() == "" {
				t.Fatal("the error has no text")
			}

			return
		}

		if got.invalid != nil || string(got.text) != string(data) {
			t.Fatalf("readInbound(%v, %q) = %+v, want its text", kind, data, got)
		}
	})
}
