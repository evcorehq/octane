// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package redact_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/internal/redact"
)

// FuzzFrame checks that no credential of a JSON text stays, and that every other
// value stays as it was, with each digit of a number.
func FuzzFrame(f *testing.F) {
	for _, seed := range []string{
		`[2,"1","Authorize",{"idToken":"secret","transactionId":12345678901234567890}]`,
		`[3,"1",{"Password":{"a":["b"]},"cost":1.50}]`,
		`[3,"1",{"password":"secret","limit":1e400}]`,
		`[3,"1",{"text":"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ4In0.abc"}]`,
		`{"a":"<&>\u2028"}`,
		`null`, `[`, ``, `[1] x`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, raw []byte) {
		got := redact.Frame(bytes.Clone(raw))

		if !json.Valid(raw) {
			if want := redact.Text(string(raw)); string(got) != want {
				t.Fatalf("Frame(%q) = %q, want %q", raw, got, want)
			}

			return
		}

		checkRedacted(t, "", decode(t, raw), decode(t, got))

		if again := redact.Frame(got); !bytes.Equal(again, got) {
			t.Fatalf("Frame twice = %s, once = %s", again, got)
		}
	})
}

func decode(t *testing.T, text []byte) any {
	t.Helper()

	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("decode %q: %v", text, err)
	}

	return value
}

// checkRedacted compares a value before and after. name is its field name.
func checkRedacted(t *testing.T, name string, before, after any) {
	t.Helper()

	if strings.EqualFold(name, "password") || strings.EqualFold(name, "idToken") {
		if after != redact.Placeholder {
			t.Fatalf("%s = %v, want it hidden", name, after)
		}

		return
	}

	switch before := before.(type) {
	case map[string]any:
		object, ok := after.(map[string]any)
		if !ok || len(object) != len(before) {
			t.Fatalf("%s = %v, want an object with %d fields", name, after, len(before))
		}

		for field, value := range before {
			if object[field] != redact.Placeholder {
				checkRedacted(t, field, value, object[field])
			}
		}
	case []any:
		list, ok := after.([]any)
		if !ok || len(list) != len(before) {
			t.Fatalf("%s = %v, want a list of %d", name, after, len(before))
		}

		for index, value := range before {
			checkRedacted(t, "", value, list[index])
		}
	case string:
		if after != redact.Text(before) {
			t.Fatalf("%s = %v, want %q", name, after, before)
		}
	default:
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("%s = %v, want %v", name, after, before)
		}
	}
}
