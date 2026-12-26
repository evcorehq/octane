// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package compare

import (
	"encoding/json"
	"testing"
)

// TestFallbacks covers the defensive paths that a report accepted by
// the OCPP-J modules cannot reach: a payload or a frame that is not valid
// JSON, and a value that does not marshal.
func TestFallbacks(t *testing.T) {
	t.Parallel()

	n := newNormalizer("1.6", map[string]bool{})

	if got := n.payload(json.RawMessage("{")); got != "{" {
		t.Errorf("payload(invalid) = %#v, want the raw text", got)
	}

	if got := string(compact([]byte("[1,"))); got != "[1," {
		t.Errorf("compact(invalid) = %q, want the raw text", got)
	}

	if got := render(func() {}); got == "" {
		t.Error("render(func) is empty, want the fmt form")
	}
}
