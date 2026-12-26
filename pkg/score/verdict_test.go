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
		{minA, true, "A"},
		{minA, false, "B"},
		{minA - 1, true, "B"},
		{minB, true, "B"},
		{minB - 1, true, "C"},
		{minC, true, "C"},
		{minC - 1, true, "D"},
		{minD, true, "D"},
		{minD - 1, true, "E"},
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
		if one := got[Area{OCPPVersion: "1.6", Name: "a"}]; len(got) != 1 || one.Outcome != want.Outcome ||
			one.Cached != want.Cached || one.Skipped != want.Skipped {
			t.Errorf("mergeResults = %+v, want only %+v", got, want)
		}
	}
}

func TestTally(t *testing.T) {
	t.Parallel()

	const (
		wantLow  = 0.1
		wantHigh = 0.6
	)

	one := tally{passed: 1, absent: 2, unsure: 3, failed: 4}
	if one.runs() != 10 || one.low() != wantLow || one.high() != wantHigh {
		t.Errorf("runs %d, low %v, high %v; want 10, %v, %v", one.runs(), one.low(), one.high(), wantLow, wantHigh)
	}
}

func TestAreaName(t *testing.T) {
	t.Parallel()

	if got := AreaName("2.0.1", "OCPP 2.0.1 Part 2 -B01 Cold Boot Charging Station"); got == "" {
		t.Error("no area for a known use case")
	}

	if got := AreaName("2.0.1", "nothing"); got != "" {
		t.Errorf("area %q for an unknown Spec-Ref, want none", got)
	}
}
