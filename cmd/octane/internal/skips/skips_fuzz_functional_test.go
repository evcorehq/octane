// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package skips_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/skips"
)

// FuzzLoad reads any file of recorded skips. A file that Load accepts keeps its
// stories and reasons after Save, and a file that it refuses gives no skips.
func FuzzLoad(f *testing.F) {
	for _, seed := range []string{
		"", "skips: []\n", "skips:\n  - story: a\n    reason: \"x: y\"\n    by: me\n    at: 2026-01-02T03:04:05Z\n",
		"skips:\n  - story: a\n  - story: a\n", "skips:\n  - reason: x\n", "other: 1\n", "skips: &a [*a]\n", "\t", "---\n---\n",
		"skips:\n  - story: a\n    reason: \"\\u0085\\r\"\n",
	} {
		f.Add([]byte(seed))
	}

	path := filepath.Join(f.TempDir(), "skips.yaml")

	f.Fuzz(func(t *testing.T, text []byte) {
		if err := os.WriteFile(path, text, 0o600); err != nil {
			t.Fatal(err)
		}

		set, err := skips.Load(path)
		if err != nil {
			if set != nil {
				t.Fatalf("Load = %v with error %v", set, err)
			}

			return
		}

		if err := set.Save(path); err != nil {
			t.Fatalf("Save: %v", err)
		}

		again, err := skips.Load(path)
		if err != nil || len(again) != len(set) {
			t.Fatalf("Load after Save = %v, %v; want %v", again, err, set)
		}

		for story, skip := range set {
			if got := again[story]; got.Reason != skip.Reason || got.By != skip.By {
				t.Fatalf("%q after Save = %+v, want %+v", story, got, skip)
			}
		}
	})
}
