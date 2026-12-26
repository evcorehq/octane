// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package reportjson_test contains tests for the JSON emitter.
package reportjson_test

import (
	"bytes"
	"flag"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	reportjson "github.com/evcorehq/octane/pkg/report/json"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// updateFlag controls whether the golden file is regenerated.
var updateFlag = flag.Bool("update", false, "update golden files")

// goldenFilePath is the path to the golden JSON file, relative to this
// test file's directory.
const goldenFilePath = "testdata/golden.json"

const (
	// goldenBaseYear is the year used in fixedTime for golden test fixtures.
	goldenBaseYear = 2024

	// goldenBaseDay is the day-of-month used in fixedTime.
	goldenBaseDay = 15

	// goldenBaseHour is the hour used in fixedTime.
	goldenBaseHour = 10

	// totalStories is the total number of stories in the golden result.
	totalStories = 3

	// scopeKeyCP01 is the station scope key used in golden test fixtures.
	scopeKeyCP01 = "CP01"

	// ocppVersion16 is the OCPP version string for OCPP 1.6.
	ocppVersion16 = "1.6"

	// finishedAtSec is the run finish offset in seconds from the base time.
	finishedAtSec = 30

	// startAt10 is the offset in seconds for stories starting at T+10.
	startAt10 = 10

	// startAt20 is the offset in seconds for stories starting at T+20.
	startAt20 = 20

	// dirPerms is the directory permission bits used when creating testdata.
	dirPerms = 0o750

	// filePerms is the file permission bits used when writing golden files.
	filePerms = 0o600
)

// fixedTime returns a deterministic time for test fixtures.
func fixedTime(offsetSeconds int) time.Time {
	base := time.Date(
		goldenBaseYear,
		1,
		goldenBaseDay,
		goldenBaseHour,
		0, 0, 0,
		time.UTC,
	)

	return base.Add(time.Duration(offsetSeconds) * time.Second)
}

// goldenPassedStory returns the passed BootNotification story fixture.
func goldenPassedStory() runner.StoryResult {
	passedTrace := &runner.Trace{
		Frames: [][]byte{
			[]byte(`[2,"abc123","BootNotification",{"reason":"PowerUp"}]`),
			[]byte(`[3,"abc123",{"currentTime":"2024-01-15T10:00:01Z",` +
				`"interval":300,"status":"Accepted"}]`),
		},
	}

	return runner.StoryResult{
		TestID:      "tc_boot_notification",
		ScopeKey:    scopeKeyCP01,
		OCPPVersion: ocppVersion16,
		Status:      runner.StatusPassed,
		CacheStatus: runner.CacheHitPass,
		StartedAt:   fixedTime(0),
		FinishedAt:  fixedTime(startAt10),
		Trace:       passedTrace,
	}
}

// goldenFailedStory returns the failed Heartbeat story fixture.
func goldenFailedStory() runner.StoryResult {
	return runner.StoryResult{
		Order:       1,
		TestID:      "tc_heartbeat",
		ScopeKey:    scopeKeyCP01,
		OCPPVersion: ocppVersion16,
		SpecRef:     "OCPP-J 1.6 §4.6 Heartbeat",
		Status:      runner.StatusFailed,
		Failure:     runner.FailureWire,
		CacheStatus: runner.CacheMiss,
		StartedAt:   fixedTime(startAt10),
		FinishedAt:  fixedTime(startAt20),
		Findings: []runner.Finding{
			{
				Message:      "heartbeat interval mismatch: got 600, want 300",
				Severity:     "error",
				Requirements: []string{"OCPP 1.6 section 4.2"},
			},
			{
				Message:  "response took 250ms",
				Severity: "warning",
			},
		},
	}
}

// goldenSkippedStory returns the skipped StatusNotification story fixture.
func goldenSkippedStory() runner.StoryResult {
	return runner.StoryResult{
		Order:       2,
		TestID:      "tc_status_notification",
		ScopeKey:    scopeKeyCP01,
		OCPPVersion: ocppVersion16,
		Status:      runner.StatusSkipped,
		Failure:     runner.FailureWire,
		CacheStatus: runner.CacheBypassed,
		StartedAt:   fixedTime(startAt20),
		FinishedAt:  fixedTime(startAt20),
		Cause:       "tc_heartbeat/CP01",
		CauseChain:  []string{"tc_heartbeat/CP01"},
	}
}

// buildGoldenResult constructs a canned runner.RunResult with known
// data: three stories (passed, failed, skipped). The skipped story has
// a cause chain.
func buildGoldenResult() *runner.RunResult {
	return &runner.RunResult{
		RunID:      "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		StartedAt:  fixedTime(0),
		FinishedAt: fixedTime(finishedAtSec),
		Summary: runner.Summary{
			Total:     totalStories,
			Passed:    1,
			Failed:    1,
			Skipped:   1,
			CacheHits: 1,
		},
		Stories: []runner.StoryResult{
			goldenPassedStory(),
			goldenFailedStory(),
			goldenSkippedStory(),
		},
	}
}

// render returns result as octane.json.
func render(t *testing.T, result *runner.RunResult, options model.Options) []byte {
	t.Helper()

	var out bytes.Buffer

	err := reportjson.Write(&out, model.FromRunner(result, options))
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	return out.Bytes()
}

// updateGoldenJSONFile rewrites the golden JSON file with got.
// Called by Test_json_Golden when the -update flag is set.
func updateGoldenJSONFile(t *testing.T, got []byte) {
	t.Helper()

	err := os.MkdirAll("testdata", dirPerms)
	if err != nil {
		t.Fatalf("creating testdata: %v", err)
	}

	err = os.WriteFile(goldenFilePath, got, filePerms)
	if err != nil {
		t.Fatalf("updating golden file: %v", err)
	}

	t.Logf("golden file updated: %s", goldenFilePath)
}

// Test_json_UTC asserts that the times are in UTC, as in the other formats.
func Test_json_UTC(t *testing.T) {
	t.Parallel()

	zone := time.FixedZone("", 3600)
	at := time.Date(2026, time.January, 2, 0, 30, 0, 0, zone)
	got := string(render(t, &runner.RunResult{
		StartedAt: at, FinishedAt: at, Stories: []runner.StoryResult{{TestID: "s", StartedAt: at, FinishedAt: at}},
	}, model.Options{}))

	if count := strings.Count(got, `"2026-01-01T23:30:00Z"`); count != 4 {
		t.Errorf("got %d times in UTC, want 4:\n%s", count, got)
	}
}

// Test_json_FindingOrder asserts that the most severe finding comes first.
func Test_json_FindingOrder(t *testing.T) {
	t.Parallel()

	got := string(render(t, &runner.RunResult{Stories: []runner.StoryResult{{TestID: "s", Findings: []runner.Finding{
		{Message: "m1", Severity: "info"},
		{Message: "m2", Severity: "warning"},
		{Message: "m4", Severity: "error"},
		{Message: "m3", Severity: "error"},
	}}}}, model.Options{}))

	order := regexp.MustCompile(`"m\d"`).FindAllString(got, -1)
	if want := []string{`"m3"`, `"m4"`, `"m2"`, `"m1"`}; !slices.Equal(order, want) {
		t.Errorf("got %q, want %q", order, want)
	}
}

// Test_json_Golden verifies byte-deterministic JSON output. When the
// -update flag is set, the golden file is regenerated.
func Test_json_Golden(t *testing.T) {
	t.Parallel()

	result := buildGoldenResult()
	options := model.Options{OctaneVersion: "0.1.0-test"}

	got := render(t, result, options)

	// determinism — write a second time and compare bytes.
	got2 := render(t, result, options)

	if !bytes.Equal(got, got2) {
		t.Error("non-deterministic output: first and second runs differ")
	}

	if *updateFlag {
		updateGoldenJSONFile(t, got)

		return
	}

	want, err := os.ReadFile(goldenFilePath)
	if err != nil {
		t.Fatalf(
			"reading golden file %s: %v (run with -update to create it)",
			goldenFilePath, err,
		)
	}

	if !bytes.Equal(got, want) {
		t.Errorf(
			"output differs from golden file %s\n"+
				"--- got ---\n%s\n--- want ---\n%s",
			goldenFilePath,
			got,
			want,
		)
	}
}

// The lists are arrays also when they are empty, so that a reader needs no
// check for null.
func Test_json_NoFindings(t *testing.T) {
	t.Parallel()

	got := string(render(t, &runner.RunResult{Stories: []runner.StoryResult{{TestID: "s"}}}, model.Options{}))
	if !strings.Contains(got, `"findings": []`) {
		t.Errorf("a story without findings gives %s, want an empty array", got)
	}
}
