// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package score

import "testing"

func TestOutcomeOf(t *testing.T) {
	t.Parallel()

	for words, want := range map[[2]string]Outcome{
		{"passed", ""}:       Passed,
		{"skipped", ""}:      Absent,
		{"skipped", "setup"}: NotProven,
		{"failed", "wire"}:   Failed,
		{"failed", "skip"}:   Failed,
		{"failed", ""}:       Failed,
		{"failed", "setup"}:  NotProven,
		{"", ""}:             NotProven,
	} {
		if got := OutcomeOf(words[0], words[1]); got != want {
			t.Errorf("OutcomeOf(%q, %q) = %v, want %v", words[0], words[1], got, want)
		}
	}
}

// Each limit belongs to the better grade.
func TestGrade(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		score     int
		essential bool
		want      string
	}{
		{1000, true, "A"},
		{900, true, "A"},
		{900, false, "B"},
		{899, true, "B"},
		{750, true, "B"},
		{749, true, "C"},
		{600, true, "C"},
		{599, true, "D"},
		{400, true, "D"},
		{399, true, "E"},
		{0, false, "E"},
	} {
		if got := grade(tc.score, tc.essential); got != tc.want {
			t.Errorf("grade(%d, %v) = %q, want %q", tc.score, tc.essential, got, tc.want)
		}
	}
}

// The worst result decides when a story ran for more than one station, in any
// order. What is true for one of them is true for the story.
func TestMergeResults(t *testing.T) {
	t.Parallel()

	good := Result{ID: "a", OCPPVersion: "1.6", SpecRef: "x", Outcome: Passed, Cached: true}
	bad := Result{ID: "a", OCPPVersion: "1.6", SpecRef: "x", Outcome: Failed, Skipped: true}
	want := Result{ID: "a", OCPPVersion: "1.6", SpecRef: "x", Outcome: Failed, Cached: true, Skipped: true}

	for _, run := range []Run{{good, bad}, {bad, good}} {
		got := mergeResults(append(run, Result{ID: "helper", OCPPVersion: "1.6"}))
		if one := got[storyKey{version: "1.6", id: "a"}]; len(got) != 1 || one.Outcome != want.Outcome ||
			one.Cached != want.Cached || one.Skipped != want.Skipped {
			t.Errorf("mergeResults = %+v, want only %+v", got, want)
		}
	}
}

func TestTally(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		story tally
		want  bool
	}{
		{tally{passed: 3}, true},
		{tally{passed: 2, failed: 1}, false},
		{tally{passed: 2, absent: 1}, false},
		{tally{passed: 2, unsure: 1}, false},
		{tally{absent: 1, notRun: true}, false},
	} {
		if got := tc.story.allPassed(); got != tc.want {
			t.Errorf("allPassed of %+v = %v, want %v", tc.story, got, tc.want)
		}
	}
}

func TestAreaName(t *testing.T) {
	t.Parallel()

	if got := AreaName("2.0.1", "OCPP 2.0.1 Part 2 -B01 Cold Boot Charging Station"); got != "Provisioning" {
		t.Errorf("area %q for the use case B01, want Provisioning", got)
	}

	if got := AreaName("2.0.1", "nothing"); got != "" {
		t.Errorf("area %q for an unknown Spec-Ref, want none", got)
	}
}
