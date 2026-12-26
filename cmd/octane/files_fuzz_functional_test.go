// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// FuzzLoadConnection reads any connection profile. An accepted profile has the
// address of a CSMS, and a refused one gives no part of itself.
func FuzzLoadConnection(f *testing.F) {
	for _, seed := range []string{
		"", "csmsEndpoint: ws://localhost\n", "csmsEndpoint: ws://localhost\ncsmsCaFile: ca.pem\n",
		"csmsEndpoint: ws://localhost\nunknown: 1\n", "csmsEndpoint: [a]\n", "controlTokenEnv: NO_SUCH_NAME\n", "&a [*a]",
	} {
		f.Add([]byte(seed))
	}

	path := filepath.Join(f.TempDir(), "csms.yaml")

	f.Fuzz(func(t *testing.T, text []byte) {
		writeFuzzed(t, path, text)

		got, err := loadConnection(path)
		if (err == nil) != (got.CSMSEndpoint != "") || (err != nil && !reflect.DeepEqual(got, connectionProfile{})) {
			t.Fatalf("loadConnection = %+v, %v", got, err)
		}

		if got.CSMSCAFile != "" && !filepath.IsAbs(got.CSMSCAFile) {
			t.Fatalf("CSMSCAFile = %q, want an absolute path", got.CSMSCAFile)
		}
	})
}

// FuzzLoadValues reads any file with the values of a run: it is one JSON object,
// or an error.
func FuzzLoadValues(f *testing.F) {
	for _, seed := range []string{``, `{}`, `null`, `[]`, `{"a":1e400}`, `{"a":1}}`, `{"a":{"b":[1]}}`} {
		f.Add([]byte(seed))
	}

	path := filepath.Join(f.TempDir(), "values.json")

	f.Fuzz(func(t *testing.T, text []byte) {
		writeFuzzed(t, path, text)

		got, err := loadValues(path)
		if (err == nil) != (got != nil) || (err != nil && !errors.Is(err, errNoValues)) {
			t.Fatalf("loadValues = %v, %v", got, err)
		}

		for name, value := range got {
			if !json.Valid(value) {
				t.Fatalf("%q = %s, want JSON", name, value)
			}
		}
	})
}

// FuzzLoadReport reads any octane.json: it is a report for the TUI with each of
// its stories, or an error.
func FuzzLoadReport(f *testing.F) {
	for _, seed := range []string{
		``, `{}`, `null`, `{"stories":[null]}`, `{"stories":[{"status":"no such status","trace":{"frames":[null]}}]}`,
		`{"stories":[{"testId":"a","status":"failed","failure":"skip","skip":null,"findings":[{}]}]}`,
	} {
		f.Add([]byte(seed))
	}

	path := filepath.Join(f.TempDir(), "octane.json")

	f.Fuzz(func(t *testing.T, text []byte) {
		writeFuzzed(t, path, text)

		var want struct{ Stories []json.RawMessage }

		got, err := loadReport(path)
		if err != nil {
			if !reflect.ValueOf(got).IsZero() {
				t.Fatalf("loadReport = %+v with error %v", got, err)
			}

			return
		}

		if err := json.Unmarshal(text, &want); err != nil || len(got.Stories) != len(want.Stories) {
			t.Fatalf("loadReport(%s) = %d stories (%v), want %d", text, len(got.Stories), err, len(want.Stories))
		}
	})
}

func writeFuzzed(t *testing.T, path string, text []byte) {
	t.Helper()

	if err := os.WriteFile(path, text, 0o600); err != nil {
		t.Fatal(err)
	}
}
