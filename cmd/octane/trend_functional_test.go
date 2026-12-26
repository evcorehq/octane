// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/trend"
	"github.com/evcorehq/octane/pkg/runner"
)

// trendReports writes reports to a new directory, by run id, and returns it.
func trendReports(t *testing.T, reports map[string]string) string {
	t.Helper()

	dir := t.TempDir()

	for id, stories := range reports {
		connection, stories, _ := strings.Cut(stories, "|")
		text := `{"runId": "` + id + `", "startedAt": "2026-12-` + id + `T10:00:00Z", "connection": "` +
			connection + `", "stories": [` + stories + `]}`

		err := os.MkdirAll(filepath.Join(dir, id), 0o700)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, id, reportFileName), []byte(text), 0o600)
		}

		if err != nil {
			t.Fatal(err)
		}
	}

	return dir
}

// The stories of the reports.
const (
	bootWorks = `{"testId": "boot", "ocppVersion": "1.6", "specRef": "OCPP-J 1.6 §4.2 Boot", "status": "passed"}`
	bootFails = `{"testId": "boot", "ocppVersion": "1.6", "specRef": "OCPP-J 1.6 §4.2 Boot", "status": "failed"}`
	listSkip  = `{"testId": "list", "ocppVersion": "1.6", "specRef": "OCPP-J 1.6 §5.15 SendLocalList",
		"status": "failed", "failure": "skip", "skip": {"reason": "not built"}}`
	helperOnly = `{"testId": "connect", "ocppVersion": "1.6", "status": "passed"}`
)

func TestRunTrend_Text(t *testing.T) {
	t.Parallel()

	const want = `█ passed   ▓ failed   ▒ skipped on purpose   ░ cannot run   · not run yet

OCPP 1.6   stories 2   runs 2 of 2   2026-12-01 to 2026-12-03

RUN                      PASS  FAIL  SKIP  BLOCK  TODO  SCORE
12-01 10:00  ▓▓▓▓▓·····  0     1     0     0      1     0 E
12-03 10:00  █████▒▒▒▒▒  1     0     1     0      0     `

	dir := trendReports(t, map[string]string{
		"01": "csms-a|" + bootFails, "02": "|" + helperOnly, "03": "csms-a|" + bootWorks + "," + listSkip,
	})

	got, err := trendText(dir, emptyFlagValue, 62)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(got, want) {
		t.Errorf("got\n%s\nwant it to start with\n%s", got, want)
	}

	for _, line := range []string{
		"First to last: passed +1, failed -1, skipped +1, score +", "Reports without a Spec-Ref, left out: 1",
	} {
		if !strings.Contains(got, line) {
			t.Errorf("no %q in\n%s", line, got)
		}
	}
}

func TestRunTrend_Connection(t *testing.T) {
	t.Parallel()

	dir := trendReports(t, map[string]string{
		"01": "csms-a|" + bootFails, "02": "csms-b|" + bootWorks, "03": "|" + bootWorks,
	})

	_, err := trendText(dir, emptyFlagValue, defaultTrendWidth)
	if !errors.Is(err, errManyConnections) || !strings.Contains(err.Error(), "csms-a, csms-b") {
		t.Errorf("got %v, want %v with both names", err, errManyConnections)
	}

	var out bytes.Buffer

	// The same run, given twice, counts once.
	paths := []string{dir, filepath.Join(dir, "02"), filepath.Join(dir, "02", reportFileName)}

	err = runTrend(&out, paths, &trendFlagsT{connection: "connections/csms-b.yaml", format: formatJSON})
	if err != nil {
		t.Fatal(err)
	}

	var got trendResult

	err = json.Unmarshal(out.Bytes(), &got)
	if err != nil {
		t.Fatal(err)
	}

	if points := got.Versions[0].Points; len(points) != 1 || points[0].RunID != "02" {
		t.Errorf("got %+v, want only the run 02", points)
	}
}

// A run writes the name of its connection profile, and no address or path.
func TestWriteReports_Connection(t *testing.T) {
	t.Parallel()

	for connection, want := range map[string]string{
		"connections/csms-a.yaml": "csms-a", "csms-a": "csms-a", emptyFlagValue: emptyFlagValue,
	} {
		path, err := writeReports(&runner.RunResult{RunID: "01"},
			&runFlagsT{reportDir: t.TempDir(), connection: connection})
		if err != nil {
			t.Fatal(err)
		}

		report, err := parseReport(path)
		if err != nil {
			t.Fatal(err)
		}

		if report.Connection != want {
			t.Errorf("--connection %q: the report has %q, want %q", connection, report.Connection, want)
		}
	}
}

func TestRunTrend_Errors(t *testing.T) {
	t.Parallel()

	empty := t.TempDir()

	for _, test := range []struct {
		name  string
		path  string
		flags trendFlagsT
		want  error
	}{
		{"no report", empty, trendFlagsT{format: formatText}, errNoReport},
		{"no directory", filepath.Join(empty, "gone"), trendFlagsT{format: formatText}, os.ErrNotExist},
		{"negative last", empty, trendFlagsT{format: formatText, last: -1}, errNegativeLast},
		{
			"only helpers", trendReports(t, map[string]string{"01": "|" + helperOnly}),
			trendFlagsT{format: formatText},
			trend.ErrNoRun,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := runTrend(&bytes.Buffer{}, []string{test.path}, &test.flags)
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}

	err := runTrend(&bytes.Buffer{}, []string{empty}, &trendFlagsT{format: "xml"})
	if err == nil {
		t.Error("format xml: got no error")
	}
}
