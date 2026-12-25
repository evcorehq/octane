// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"path/filepath"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

func TestLoadValues(t *testing.T) {
	t.Parallel()

	if got, err := loadValues(""); got != nil || err != nil {
		t.Errorf("loadValues without a file = %v, %v; want nil", got, err)
	}

	path := writeFile(t, t.TempDir(), "values.json", `{"eMAID": "DE1", "hashes": [{"serialNumber": "1f"}]}`)

	got, err := loadValues(path)
	if err != nil || string(got["eMAID"]) != `"DE1"` || string(got["hashes"]) != `[{"serialNumber": "1f"}]` {
		t.Errorf("loadValues = %s, %v", got, err)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_ValuesErrors(t *testing.T) {
	dir := t.TempDir()
	config := writeFile(t, dir, "octane.yml", "ocppVersion: \"1.6\"\n")

	for name, path := range map[string]string{
		"missing file": filepath.Join(dir, "missing.json"),
		"no JSON":      writeFile(t, dir, "text.json", "text"),
		"list":         writeFile(t, dir, "list.json", "[]"),
		"null":         writeFile(t, dir, "null.json", "null"),
	} {
		got := runOctane(t, "--config", config, "run", "--values-file", path)
		if got.code != exitcode.ConfigError {
			t.Errorf("%s: exit code %d, want %d; stderr %q", name, got.code, exitcode.ConfigError, got.stderr)
		}
	}
}
