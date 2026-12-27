// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/report/compare"
)

// compareFixtures is the directory of the compare package's fixture
// reports.
const compareFixtures = "../../pkg/report/compare/testdata"

func TestRunCompare(t *testing.T) {
	t.Parallel()

	reportDir := t.TempDir()

	base, err := os.ReadFile(filepath.Join(compareFixtures, "base.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	//nolint:gosec // G703: the path is a test temp directory.
	err = os.WriteFile(filepath.Join(reportDir, reportFileName), base, 0o600)
	if err != nil {
		t.Fatalf("write report: %v", err)
	}

	tests := []struct {
		name     string
		base     string
		other    string
		wantCode int
		wantOut  string
		wantErr  bool
	}{
		{
			name:     "match, directory and file",
			base:     reportDir,
			other:    filepath.Join(compareFixtures, "same.json"),
			wantCode: exitcode.OK,
			wantOut:  "reports match\n",
		},
		{
			name:     "one run",
			base:     reportDir,
			other:    filepath.Join(compareFixtures, "base.json"),
			wantCode: exitcode.ConfigError,
			wantErr:  true,
		},
		{
			name:     "differ",
			base:     filepath.Join(compareFixtures, "base.json"),
			other:    filepath.Join(compareFixtures, "differs.json"),
			wantCode: exitcode.TestFailed,
			wantOut: "boot_notification_accepted/CP01: status is passed in base, failed in other\n" +
				`boot_notification_accepted/CP01: frame 2: CALLRESULT BootNotification: ` +
				`payload.status is "Accepted" in base, "Pending" in other` + "\n" +
				"heartbeat_accepted/CP01: story is only in other\n" +
				"transaction_pluginfirst_accepted/CP01: story is only in base\n",
		},
		{
			name:     "missing base",
			base:     filepath.Join(reportDir, "missing.json"),
			other:    reportDir,
			wantCode: exitcode.ConfigError,
			wantErr:  true,
		},
		{
			name:     "missing other",
			base:     reportDir,
			other:    filepath.Join(reportDir, "missing.json"),
			wantCode: exitcode.ConfigError,
			wantErr:  true,
		},
		{
			name:     "directory without report",
			base:     t.TempDir(),
			other:    reportDir,
			wantCode: exitcode.ConfigError,
			wantErr:  true,
		},
		{
			name:     "not a report",
			base:     "compare.go",
			other:    reportDir,
			wantCode: exitcode.ConfigError,
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			code, err := runCompare(&out, tc.base, tc.other, compare.Options{})
			if (err != nil) != tc.wantErr {
				t.Fatalf("runCompare error = %v, want error %v", err, tc.wantErr)
			}

			if code != tc.wantCode {
				t.Errorf("code = %d, want %d", code, tc.wantCode)
			}

			if out.String() != tc.wantOut {
				t.Errorf("output:\n got %q\nwant %q", out.String(), tc.wantOut)
			}
		})
	}
}
