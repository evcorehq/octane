// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package model_test

import (
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/report/internal/testutil"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

func TestFromRunner_Summary(t *testing.T) {
	t.Parallel()

	rep := testutil.Report()

	want := model.Summary{
		Total: 7, Passed: 3, Failed: 3, Errors: 1, Skipped: 1, CacheHits: 1, CacheMisses: 5, PassRate: 42.8,
	}
	if rep.Summary != want {
		t.Errorf("summary = %+v, want %+v", rep.Summary, want)
	}

	if !slices.Equal(rep.OCPPVersions, []string{"1.6", "2.0.1"}) {
		t.Errorf("versions = %v", rep.OCPPVersions)
	}

	if len(rep.Scores) != 2 || rep.Scores[1].StoriesPassed != 0 || rep.Scores[1].Stories <= 1 || rep.Grade != "E" {
		t.Errorf("grade %q, scores = %+v; want E, and every story of OCTANE", rep.Grade, rep.Scores)
	}
}

func TestFromRunner_Empty(t *testing.T) {
	t.Parallel()

	rep := testutil.Empty()
	if rep.Summary != (model.Summary{}) || rep.Scores != nil || len(rep.Stories) != 0 {
		t.Errorf("empty run = %+v", rep)
	}
}

// The pass rate is rounded down: only a run in which every story passed has 100.
func TestFromRunner_PassRate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		passed, total int
		want          float64
	}{{0, 3, 0}, {1, 3, 33.3}, {9999, 10000, 99.9}, {3, 3, 100}} {
		stories := make([]runner.StoryResult, tc.total)
		for index := range stories {
			stories[index].Status = runner.StatusFailed
			if index < tc.passed {
				stories[index].Status = runner.StatusPassed
			}
		}

		rep := model.FromRunner(&runner.RunResult{Stories: stories}, model.Options{})

		if rep.Summary.PassRate != tc.want {
			t.Errorf("%d of %d = %v, want %v", tc.passed, tc.total, rep.Summary.PassRate, tc.want)
		}
	}
}

// The report names the CSMS without its path, its query and its user.
func TestFromRunner_Target(t *testing.T) {
	t.Parallel()

	options := testutil.Options()

	if got := model.FromRunner(testutil.Result(), options).Target; got != "wss://csms.example.com:8443" {
		t.Errorf("target = %q", got)
	}

	options.Connection = "citrineos"
	if got := model.FromRunner(testutil.Result(), options).Target; got != "citrineos" {
		t.Errorf("target = %q, want the connection profile", got)
	}
}

func TestStoryReport(t *testing.T) {
	t.Parallel()

	got := map[string][]string{}
	for _, story := range testutil.Report().Stories {
		got[story.OCPPVersion+" "+story.Label()] = []string{story.Category, story.Outcome(), story.Reason()}
	}

	for label, want := range map[string][]string{
		"1.6 boot_accepted (CP01)":        {"Core", "passed", ""},
		"1.6 boot_accepted (CP02)":        {"Core", "passed", ""},
		"1.6 csms_reachable (run)":        {"Helper", "passed", ""},
		"2.0.1 boot_accepted (CP01)":      {"Provisioning", "failed", testutil.Hostile},
		"1.6 profile_set (CP01)":          {"Smart charging", "failed", "skipped on purpose by Dana: no smart charging"},
		"1.6 reservation_accepted (CP01)": {"Reservation", "skipped", "skipped: prerequisite meter_values failed"},
		"1.6 meter_values (CP01)": {
			"Core", "error", `dial "wss://<redacted>@csms/": Authorization: Basic <redacted>`,
		},
	} {
		if !slices.Equal(got[label], want) {
			t.Errorf("%s = %q, want %q", label, got[label], want)
		}
	}
}

// The Teardown of a skipped story can fail too, but that is not why the story did
// not run.
func TestStoryReport_ReasonOfSkipped(t *testing.T) {
	t.Parallel()

	story := model.StoryReport{Status: model.StatusSkipped, Findings: []model.Finding{
		{Severity: model.SeverityError, Message: "not connected"},
		{Severity: model.SeverityWarning, Message: "no password"},
	}}

	if got := story.Reason(); got != "no password" {
		t.Errorf("reason of a skipped story = %q, want the one of the skip", got)
	}
}

// The clock can go back during a story.
func TestFromRunner_DurationNotNegative(t *testing.T) {
	t.Parallel()

	rep := model.FromRunner(&runner.RunResult{Stories: []runner.StoryResult{
		{TestID: "s", StartedAt: testutil.At(time.Second), FinishedAt: testutil.At(0)},
	}}, model.Options{})
	if got := rep.Stories[0].Duration(); got != 0 {
		t.Errorf("Duration = %s, want 0", got)
	}
}

func TestFromRunner_NoTraceOnPass(t *testing.T) {
	t.Parallel()

	options := testutil.Options()
	options.NoTraceOnPass = true

	for _, story := range model.FromRunner(testutil.Result(), options).Stories {
		if story.Trace != nil && story.Status == model.StatusPassed {
			t.Errorf("%s: %s with a trace", story.Label(), story.Status)
		}
	}
}

// A result that has a cause and no chain gets a chain of one.
func TestFromRunner_CauseWithoutChain(t *testing.T) {
	t.Parallel()

	rep := model.FromRunner(&runner.RunResult{
		Stories: []runner.StoryResult{{TestID: "a", Cause: "b", SpecRef: "no section"}},
	}, model.Options{})

	if !slices.Equal(rep.Stories[0].CauseChain, []string{"b"}) || rep.Stories[0].Category != model.CategoryOther {
		t.Errorf("story = %+v", rep.Stories[0])
	}

	if rep.OctaneVersion != "dev" {
		t.Errorf("version = %q, want dev", rep.OctaneVersion)
	}
}
