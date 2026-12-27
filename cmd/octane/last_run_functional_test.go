// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The last run is the one that started last. A person can rename the directory of
// a run, for example to keep it as a baseline.
func Test_reportFile_lastRun(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	for name, startedAt := range map[string]string{
		"baseline": "2026-12-01T10:00:00Z",
		"18f51131": "2026-12-03T10:00:00Z",
		"18f50000": "2026-12-02T10:00:00Z",
		"zz":       "no time",
	} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o750); err != nil {
			t.Fatal(err)
		}

		writeFile(t, filepath.Join(dir, name), reportFileName, `{"startedAt": "`+startedAt+`"}`)
	}

	got, err := reportFile(dir)
	if want := filepath.Join(dir, "18f51131", reportFileName); err != nil || got != want {
		t.Errorf("reportFile = %q, %v, want %q", got, err, want)
	}
}
