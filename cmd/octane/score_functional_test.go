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

	"github.com/evcorehq/octane/pkg/score"
)

// scoreReport is a report in which Core works, a reservation cannot run, the
// local list fails, and the setup breaks a smart charging story.
const scoreReport = `{
  "schemaVersion": 1, "runId": "RUN", "stories": [
    {"testId": "connect", "ocppVersion": "1.6", "status": "passed", "cacheStatus": "miss"},
    {"testId": "boot", "ocppVersion": "1.6", "specRef": "OCPP-J 1.6 -4.2 Boot", "status": "passed", "cacheStatus": "miss"},
    {"testId": "reserve", "ocppVersion": "1.6", "specRef": "OCPP-J 1.6 -5.13 ReserveNow", "status": "skipped", "cacheStatus": "miss"},
    {"testId": "list", "ocppVersion": "1.6", "specRef": "OCPP-J 1.6 -5.15 SendLocalList", "status": "failed", "failure": "wire", "cacheStatus": "miss"},
    {"testId": "profile", "ocppVersion": "1.6", "specRef": "OCPP-J 1.6 -5.16 SetChargingProfile", "status": "failed", "failure": "setup", "cacheStatus": "miss"}
  ]
}`

const scoreCertificates = `{"certificates": [{"ocppVersion": "1.6", "name": "Core", "cases": [
  {"id": "case-1", "mandatory": true, "stories": ["boot"]},
  {"id": "case-2", "mandatory": true, "stories": ["reserve"]}
]}]}`

// scoreFile writes text to a new file and returns its path.
func scoreFile(t *testing.T, text string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), reportFileName)

	err := os.WriteFile(path, []byte(text), 0o600)
	if err != nil {
		t.Fatalf("write %s: %v", path, err)
	}

	return path
}

func TestRunScore_Text(t *testing.T) {
	t.Parallel()

	const want = `OCPP 1.6   103   grade E   could reach 598   supported areas 172 (3 of 4)

  AREA            SCORE  COULD REACH  STORIES
  Core            1000   1000         1
  Local list      0      0            1
  Reservation     0      1000         1
  Smart charging  0      1000         1

  CERTIFICATE  SCORE  MANDATORY CASES  READY
  Core         343    1 of 2           no

  Out of scope, counted as 0: Reservation
  Not proven: profile
`

	var out bytes.Buffer

	flags := &scoreFlagsT{format: formatText, certificates: scoreFile(t, scoreCertificates)}

	err := runScore(&out, []string{scoreFile(t, scoreReport)}, flags)
	if err != nil {
		t.Fatalf("runScore: %v", err)
	}

	if !strings.HasPrefix(out.String(), want) {
		t.Errorf("got\n%s\nwant it to start with\n%s", out.String(), want)
	}

	for _, line := range []string{"Runs: 1. Stories: 4, set ", "needs 3 runs", "The score is no certification."} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("no %q in\n%s", line, out.String())
		}
	}
}

func TestRunScore_JSON(t *testing.T) {
	t.Parallel()

	better := strings.ReplaceAll(scoreReport, `"failed", "failure": "wire"`, `"passed"`)
	flags := &scoreFlagsT{format: formatJSON, against: []string{scoreFile(t, better)}}
	path := scoreFile(t, scoreReport)

	var first, second bytes.Buffer

	for _, out := range []*bytes.Buffer{&first, &second} {
		err := runScore(out, []string{path}, flags)
		if err != nil {
			t.Fatalf("runScore: %v", err)
		}
	}

	if first.String() != second.String() {
		t.Error("the same report gave another output")
	}

	var got scoreResult

	err := json.Unmarshal(first.Bytes(), &got)
	if err != nil {
		t.Fatalf("read the output: %v", err)
	}

	if got.FormulaVersion != score.FormulaVersion || got.Versions[0].Score != 103 {
		t.Errorf("got %+v, want score 103", got.Report)
	}

	if len(got.Rankings) != 1 || got.Rankings[0].Winner != score.WinnerSecond {
		t.Errorf("rankings %+v, want the other CSMS to win", got.Rankings)
	}
}

func TestRunScore_Against(t *testing.T) {
	t.Parallel()

	other := strings.ReplaceAll(strings.ReplaceAll(scoreReport, `"1.6"`, `"2.1"`), "OCPP-J 1.6 -", "OCPP 2.1 Part 4 -")
	better := strings.ReplaceAll(scoreReport, `"failed", "failure": "wire"`, `"passed"`)

	for name, test := range map[string]struct{ first, second, want string }{
		"better":          {better, scoreReport, "this CSMS ranks higher"},
		"worse":           {scoreReport, better, "the other CSMS ranks higher"},
		"equal":           {scoreReport, scoreReport, "a tie"},
		"nothing to rank": {scoreReport, other, "share no story"},
	} {
		var out bytes.Buffer

		flags := &scoreFlagsT{format: formatText, against: []string{scoreFile(t, test.second)}}

		err := runScore(&out, []string{scoreFile(t, test.first)}, flags)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if !strings.Contains(out.String(), test.want) {
			t.Errorf("%s: no %q in\n%s", name, test.want, out.String())
		}
	}
}

func TestRunScore_WrongInput(t *testing.T) {
	t.Parallel()

	report := scoreFile(t, scoreReport)
	missing := filepath.Join(t.TempDir(), "missing.json")

	tests := map[string]struct {
		paths []string
		flags scoreFlagsT
		want  error
	}{
		"format":         {paths: []string{report}, flags: scoreFlagsT{format: "xml"}},
		"missing report": {paths: []string{missing}, want: os.ErrNotExist},
		"same run twice": {paths: []string{report, report}, want: errSameRun},
		"old report":     {paths: []string{scoreFile(t, `{"stories": [{"testId": "boot"}]}`)}, want: errOldReport},
		"scope form": {
			paths: []string{report},
			flags: scoreFlagsT{outOfScope: []string{"Reservation"}},
			want:  errScopeForm,
		},
		"essential area": {
			paths: []string{report},
			flags: scoreFlagsT{outOfScope: []string{"1.6: core"}},
			want:  score.ErrScope,
		},
		"no certificates": {
			paths: []string{report},
			flags: scoreFlagsT{certificates: missing},
			want:  os.ErrNotExist,
		},
		"empty certificates": {
			paths: []string{report},
			flags: scoreFlagsT{certificates: scoreFile(t, `{}`)},
			want:  errNoCases,
		},
		"broken file": {paths: []string{report}, flags: scoreFlagsT{certificates: scoreFile(t, `[`)}},
		"missing other CSMS": {
			paths: []string{report},
			flags: scoreFlagsT{against: []string{missing}},
			want:  os.ErrNotExist,
		},
	}

	for name, test := range tests {
		if test.flags.format == "" {
			test.flags.format = formatText
		}

		err := runScore(&bytes.Buffer{}, test.paths, &test.flags)
		if err == nil || (test.want != nil && !errors.Is(err, test.want)) {
			t.Errorf("%s: error %v, want %v", name, err, test.want)
		}
	}
}
