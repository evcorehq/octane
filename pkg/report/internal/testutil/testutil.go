// SPDX-License-Identifier: MIT

// Package testutil holds the run that the tests of every report format use, so
// they all prove the same cases.
package testutil

import (
	"time"

	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// RunID is the id of the sample run.
const RunID = "01ARZ3NDEKTSV4RRFFQ69G5FAV"

// Values that several stories of the sample run have.
const (
	station  = "CP01"
	version  = "1.6"
	tag      = "wire-only"
	severity = "error"
	setupID  = "meter_values" // the story whose setup is wrong
)

// Secrets holds every secret of the sample run. No report may have one of them.
var Secrets = []string{"s3cret-user", "s3cret-password", "s3cret-token", "s3cret-path"}

// Hostile is a finding with text that has a meaning in XML, HTML, Markdown and CSV,
// and a character that XML does not allow.
const Hostile = "=1+1 <script>alert(\"x\")</script> & ]]> | `code` ``` @everyone\n# title \x01 €"

// At returns the time that is offset after the start of the sample run.
func At(offset time.Duration) time.Time {
	return time.Date(2024, time.January, 15, 10, 0, 0, 0, time.UTC).Add(offset)
}

// Options returns the options of the sample report.
func Options() model.Options {
	//nolint:gosec // an invented password: the tests look for it in the reports
	return model.Options{
		OctaneVersion: "0.1.0-test",
		Endpoint:      "wss://s3cret-user:s3cret-password@csms.example.com:8443/ocpp/s3cret-path?token=s3cret-token",
		Shard:         "1/4",
	}
}

// Report returns the report of the sample run.
func Report() *model.Report {
	return model.FromRunner(Result(), Options())
}

// Empty returns the report of a run without stories.
func Empty() *model.Report {
	return model.FromRunner(&runner.RunResult{RunID: RunID, StartedAt: At(0), FinishedAt: At(0)}, model.Options{})
}

// Result returns the sample run. It has a story for each outcome, one id in two
// OCPP versions, one id in two scopes, and one story that runs once in each run.
func Result() *runner.RunResult {
	stories := []runner.StoryResult{
		passed("boot_accepted", station),
		passed("boot_accepted", "CP02"),
		passed("csms_reachable", RunID),
		{
			TestID: "boot_accepted", Name: "Boot accepted", ScopeKey: station, OCPPVersion: "2.0.1",
			SpecRef: "OCPP 2.0.1 Part 2 -B01 Cold Boot Charging Station", Tags: []string{"ocpp2.0.1", tag},
			Status: runner.StatusFailed, Failure: runner.FailureWire,
			Findings: []runner.Finding{
				{Message: "retry-interval 30", Severity: "info"},
				{Message: Hostile, Severity: severity, Requirements: []string{"B01.FR.02"}},
				{Message: "second failure", Severity: severity, Requirements: []string{"B01.FR.02", "B01.FR.03"}},
			},
			Trace: &runner.Trace{Frames: [][]byte{[]byte(`[3,"a",{"status":"<b>","password":"s3cret-password"}]`)}},
		},
		{
			TestID: setupID, Name: "Meter values", ScopeKey: station, OCPPVersion: version,
			SpecRef: "OCPP 1.6 -4.7 Meter Values", Tags: []string{tag},
			Status: runner.StatusFailed, Failure: runner.FailureSetup,
			//nolint:gosec // an invented password: the tests look for it in the reports
			Findings: []runner.Finding{{
				Message:  `dial "wss://s3cret-user:s3cret-password@csms/": Authorization: Basic s3cret-token`,
				Severity: severity,
			}},
		},
		{
			TestID: "profile_set", Name: "Profile set", ScopeKey: station, OCPPVersion: version,
			SpecRef: "OCPP 1.6 -5.16 Set Charging Profile", Tags: []string{tag},
			Status: runner.StatusFailed, Failure: runner.FailureSkip, CacheStatus: runner.CacheBypassed,
			Skip:     &runner.Skip{Reason: "no smart charging", By: "Dana", At: At(-time.Hour)},
			Findings: []runner.Finding{{Message: "skipped on purpose by Dana: no smart charging", Severity: severity}},
		},
		{
			TestID: "reservation_accepted", Name: "Reservation accepted", ScopeKey: station, OCPPVersion: version,
			SpecRef: "OCPP 1.6 -5.13 Reserve Now", Tags: []string{tag},
			Status: runner.StatusSkipped, Failure: runner.FailureSetup,
			Findings: []runner.Finding{{Message: "skipped: prerequisite meter_values failed", Severity: severity}},
			Cause:    setupID, CauseChain: []string{setupID, "boot_accepted"},
		},
	}

	for index := range stories {
		stories[index].StartedAt = At(time.Duration(index) * time.Second)
		stories[index].FinishedAt = At(time.Duration(index)*time.Second + 250*time.Millisecond)

		if stories[index].CacheStatus == 0 {
			stories[index].CacheStatus = runner.CacheMiss
		}
	}

	return &runner.RunResult{
		RunID: RunID, StartedAt: At(0), FinishedAt: At(8500 * time.Millisecond), Stories: stories,
		Summary: runner.Summary{Total: 7, Passed: 3, Failed: 3, Skipped: 1, CacheHits: 1},
	}
}

// passed returns a passed story of OCPP 1.6. The one for CP02 is from the cache.
func passed(testID, scopeKey string) runner.StoryResult {
	story := runner.StoryResult{
		TestID: testID, Name: "Name of " + testID, ScopeKey: scopeKey, OCPPVersion: version,
		SpecRef: "OCPP 1.6 -4.2 Boot Notification", Tags: []string{tag},
		Status: runner.StatusPassed,
		Trace:  &runner.Trace{Frames: [][]byte{[]byte(`[2,"a","Heartbeat",{}]`)}},
	}

	if scopeKey == "CP02" {
		story.CacheStatus, story.Trace = runner.CacheHitPass, nil
	}

	if scopeKey == RunID {
		story.SpecRef = ""
	}

	return story
}
