// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package score_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/score"
)

const (
	refBoot        = "OCPP-J 1.6 -4.2 BootNotification, -4.9 StatusNotification"
	refColdBoot    = "OCPP 2.0.1 and 2.1 Part 2 -B01 Cold Boot"
	refReset       = "OCPP-J 1.6 -5.14 Reset"
	refReserve     = "OCPP-J 1.6 -5.13 ReserveNow"
	refLocalList   = "OCPP-J 1.6 -5.15 SendLocalList, -7.1 AuthorizationData"
	reservation    = "Reservation"
	bootStory      = "boot_accepted"
	reserveStory   = "reservation_accepted"
	localListStory = "localauthlist_accepted"
)

// story returns a result of OCPP 1.6.
func story(id, specRef string, outcome score.Outcome) score.Result {
	return score.Result{ID: id, OCPPVersion: "1.6", SpecRef: specRef, Outcome: outcome}
}

// calculate returns the score of the only version in the runs.
func calculate(t *testing.T, options score.Options, runs ...score.Run) score.VersionScore {
	t.Helper()

	report, err := score.Calculate(runs, options)
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}

	if len(report.Versions) != 1 || report.FormulaVersion != score.FormulaVersion {
		t.Fatalf("report %+v, want one version of the current formula", report)
	}

	return report.Versions[0]
}

// Core has the stories of the boot and the reset. The other areas have a use case of
// their own.
func TestCalculate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		run       score.Run
		score     int
		couldPass int
		grade     string
	}{
		"nothing passes": {
			run:   score.Run{story(bootStory, refBoot, score.Failed)},
			score: 0, couldPass: 0, grade: "E",
		},
		"two of three areas": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story(localListStory, refLocalList, score.Passed),
				story(reserveStory, refReserve, score.Failed),
			},
			score: 666, couldPass: 2, grade: "C",
		},
		"an area counts by its share of passed stories": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story("reset", refReset, score.Failed),
				story(reserveStory, refReserve, score.Passed),
			},
			score: 750, couldPass: 1, grade: "B",
		},
		"what is not proven did not pass": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story(reserveStory, refReserve, score.Passed),
				story("reservation_expired", refReserve, score.Absent),
			},
			score: 750, couldPass: 2, grade: "B",
		},
		"a wrong test setup is not proven": {
			run:   score.Run{story(bootStory, refBoot, score.NotProven)},
			score: 0, couldPass: 1, grade: "E",
		},
		"a helper has no area": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story("connect", "", score.Failed),
			},
			score: 1000, couldPass: 1, grade: "A",
		},
		"the worst station decides": {
			run: score.Run{
				story(bootStory, refBoot, score.Failed), story(bootStory, refBoot, score.Passed),
			},
			score: 0, couldPass: 0, grade: "E",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := calculate(t, score.Options{}, test.run)
			if got.Score != test.score || got.AreasCouldPass != test.couldPass || got.Grade != test.grade {
				t.Errorf("got %d, could pass %d, grade %s; want %d, %d, %s",
					got.Score, got.AreasCouldPass, got.Grade, test.score, test.couldPass, test.grade)
			}
		})
	}
}

// catalog has one area in each OCPP version, and a story that belongs to none.
func catalog() []score.Story {
	return []score.Story{
		{ID: bootStory, OCPPVersion: "1.6", SpecRef: refBoot},
		{ID: "connect", OCPPVersion: "1.6"},
		{ID: bootStory, OCPPVersion: "2.0.1", SpecRef: refColdBoot},
		{ID: bootStory, OCPPVersion: "2.1", SpecRef: refColdBoot},
	}
}

// everything returns a run in which every story of the catalog passed.
func everything() score.Run {
	stories := catalog()

	run := make(score.Run, len(stories))
	for index, one := range stories {
		run[index] = score.Result{ID: one.ID, OCPPVersion: one.OCPPVersion, SpecRef: one.SpecRef}
	}

	return run
}

// Only a CSMS that passes every story of every version gets 1000.
func TestCalculate_AllVersions(t *testing.T) {
	t.Parallel()

	without := func(index int) score.Run { return slices.Delete(everything(), index, index+1) }
	failed := func(index int) score.Run {
		run := everything()
		run[index].Outcome = score.Failed

		return run
	}

	tests := map[string]struct {
		runs      []score.Run
		score     int
		grade     string
		noResults []string
	}{
		"everything passes": {runs: []score.Run{everything(), everything()}, score: 1000, grade: "A"},
		"one version has no result": {
			runs:      []score.Run{without(3)},
			score:     666,
			grade:     "C",
			noResults: []string{"2.1"},
		},
		"one story failed":               {runs: []score.Run{failed(0)}, score: 666, grade: "C"},
		"one story failed in one run":    {runs: []score.Run{everything(), failed(0)}, score: 666, grade: "C"},
		"the story without area failed":  {runs: []score.Run{failed(1)}, score: 999, grade: "A"},
		"the story without area not run": {runs: []score.Run{without(1)}, score: 999, grade: "A"},
		"only one version": {
			runs: []score.Run{everything()[:2]}, score: 333, grade: "E", noResults: []string{"2.0.1", "2.1"},
		},
	}

	for name, test := range tests {
		got, err := score.Calculate(test.runs, score.Options{Catalog: catalog()})
		if err != nil {
			t.Fatalf("%s: Calculate: %v", name, err)
		}

		if got.Score != test.score || got.Grade != test.grade || got.Areas != 3 ||
			!slices.Equal(got.NoResults, test.noResults) {
			t.Errorf("%s: got %+v, want %d of 3 areas, grade %s, no results for %v",
				name, got, test.score, test.grade, test.noResults)
		}
	}
}

// A story that no run has did not pass, and is not in the list of the stories
// that a run could not prove.
func TestCalculate_NotRun(t *testing.T) {
	t.Parallel()

	options := score.Options{Catalog: []score.Story{
		{ID: bootStory, OCPPVersion: "1.6", SpecRef: refBoot}, {ID: "reset", OCPPVersion: "1.6", SpecRef: refReset},
	}}

	got := calculate(t, options, score.Run{story(bootStory, refBoot, score.Passed)})
	if got.Score != 500 || got.AreasCouldPass != 1 || got.Runs != 1 || len(got.NotProven) != 0 ||
		!slices.Equal(got.NotRun, []string{"reset"}) || got.StoriesPassed != 1 || got.Stories != 2 {
		t.Errorf("got %+v, want 1 of 2 stories passed, and reset as not run", got)
	}
}

// Ten areas with one story each, of which only the reset of Core fails, give 900. That is an A only when
// no essential story fails.
func TestCalculate_EssentialStoryHoldsTheGrade(t *testing.T) {
	t.Parallel()

	refs := []string{
		refReserve, refLocalList, "OCPP-J 1.6 -5.5 Clear", "OCPP-J 1.6 -5.17 Trigger", "OCPP-J 1.6 -5.19 Update",
		"OCPP 1.6 Security Whitepaper -2.6 A05 Upgrade", "OCPP 1.6 Security Whitepaper -5.21 SignedUpdateFirmware",
		"OCPP 1.6 Security Whitepaper -5.11 InstallCertificate", "OCPP 1.6 Security Whitepaper -5.9 GetLog",
	}

	run := make(score.Run, len(refs), len(refs)+1)
	for index, ref := range refs {
		run[index] = story(fmt.Sprintf("story_%d", index), ref, score.Passed)
	}

	run = append(run, story("reset", refReset, score.Failed))

	got := calculate(t, score.Options{}, run)
	if got.Score != 900 || got.Grade != "B" || !slices.Equal(got.EssentialNotPassed, []string{"reset"}) {
		t.Errorf("got %d, grade %s, essential stories not passed %v", got.Score, got.Grade, got.EssentialNotPassed)
	}
}

// Three areas with 7 of 10 stories have the mean 0.7. The rounding down does not take
// a point from it.
func TestCalculate_Rounding(t *testing.T) {
	t.Parallel()

	const stories = 10

	refs := []string{refBoot, refReserve, refLocalList}
	run := make(score.Run, 0, stories*len(refs))

	for _, ref := range refs {
		for index := range stories {
			outcome := score.Passed
			if index < 3 {
				outcome = score.Failed
			}

			run = append(run, story(fmt.Sprintf("%s_%d", ref, index), ref, outcome))
		}
	}

	got := calculate(t, score.Options{}, run)
	if got.Score != 700 || got.Areas[0].Score != 700 || got.AreasPassed != 0 {
		t.Errorf("score %d, first area %d, complete areas %d; want 700, 700, 0",
			got.Score, got.Areas[0].Score, got.AreasPassed)
	}
}

func TestPercent(t *testing.T) {
	t.Parallel()

	for points, want := range map[int]string{0: "0.0%", 7: "0.7%", 859: "85.9%", 1000: "100.0%"} {
		if got := score.Percent(points); got != want {
			t.Errorf("Percent(%d) = %q, want %q", points, got, want)
		}
	}
}

func TestCalculate_Runs(t *testing.T) {
	t.Parallel()

	passed := score.Run{story(bootStory, refBoot, score.Passed)}
	cached := score.Run{story(bootStory, refBoot, score.Passed)}
	cached[0].Cached = true

	got := calculate(t, score.Options{}, passed, passed, cached)
	if got.Score != 1000 || got.Runs != 2 {
		t.Errorf("score %d with %d runs, want 1000 with 2, since a cached story did not run", got.Score, got.Runs)
	}
}

func TestCalculate_Areas(t *testing.T) {
	t.Parallel()

	tests := []struct {
		version string
		specRef string
		area    string
	}{
		{"1.6", "OCPP-J 1.6 -3.5.1 Authorization Cache, -4.9 StatusNotification", "Core"},
		{"1.6", "OCPP-J 1.6 -5.1 CancelReservation, -5.13 ReserveNow", reservation},
		{"1.6", "OCPP-J 1.6 -5.10 GetLocalListVersion", "Local list"},
		{"1.6", "OCPP-J 1.6 §5.16 SetChargingProfile", "Smart charging"},
		{"1.6", "OCPP 1.6 Security Whitepaper -2.6 A05 Upgrade Charge Point Security Profile", "Station security"},
		{"1.6", "OCPP 1.6 Security Whitepaper -5.21 SignedUpdateFirmware", "Signed firmware"},
		{"1.6", "OCPP 1.6 Security Whitepaper -5.11 InstallCertificate", "Certificates"},
		{"1.6", "OCPP 1.6 Security Whitepaper -5.9 GetLog", "Security log"},
		{"2.0.1", "OCPP 2.0.1 and 2.1 Part 2 -B01 Cold Boot Charging Station, -G02 Heartbeat", "Provisioning"},
		{"2.0.1", "OCPP 2.0.1 and 2.1 Part 2 -A 1.3.4 TLS with Basic Authentication Profile", "Security"},
		{"2.1", "OCPP 2.1 Part 4 -3.1.2 OCPP version", "Transport"},
		{"2.1", "OCPP 2.1 Part 2 -S02 Battery Swap", "Battery swapping"},
	}

	for _, test := range tests {
		result := score.Result{ID: "one", OCPPVersion: test.version, SpecRef: test.specRef}

		got := calculate(t, score.Options{}, score.Run{result})
		if got.Areas[0].Name != test.area {
			t.Errorf("%s: area %q, want %q", test.specRef, got.Areas[0].Name, test.area)
		}
	}
}

func TestCalculate_WrongInput(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		runs []score.Run
		want error
	}{
		"no run":        {want: score.ErrNoStory},
		"only a helper": {runs: []score.Run{{story("connect", "", score.Passed)}}, want: score.ErrNoStory},
		"no section":    {runs: []score.Run{{story("one", "OCPP-J 1.6", score.Passed)}}, want: score.ErrSpecRef},
		"block in 1.6":  {runs: []score.Run{{story("one", "OCPP -B01 Boot", score.Passed)}}, want: score.ErrSpecRef},
		"unknown version": {
			runs: []score.Run{{{ID: "one", OCPPVersion: "3.0", SpecRef: "OCPP -B01 Boot"}}},
			want: score.ErrSpecRef,
		},
		"no block in 2.1": {
			runs: []score.Run{{{ID: "one", OCPPVersion: "2.1", SpecRef: "OCPP -4.2 Boot"}}},
			want: score.ErrSpecRef,
		},
	}

	for name, test := range tests {
		_, err := score.Calculate(test.runs, score.Options{})
		if !errors.Is(err, test.want) {
			t.Errorf("%s: error %v, want %v", name, err, test.want)
		}
	}
}

// A story of a user can name something that OCTANE does not know. The other
// stories still get their score.
func TestCalculate_NotRated(t *testing.T) {
	t.Parallel()

	own := story("own", "our rule 7", score.Failed)
	boot := story(bootStory, refBoot, score.Passed)

	got := calculate(t, score.Options{}, score.Run{own, boot}, score.Run{boot, own})
	if got.Score != 1000 || got.Stories != 1 || !slices.Equal(got.NotRated, []string{"own"}) {
		t.Errorf("score %d of %d stories, not rated %v; want 1000 of 1, own", got.Score, got.Stories, got.NotRated)
	}

	// The report names it too when no other story has its version.
	own.OCPPVersion = "2.1"

	report, err := score.Calculate([]score.Run{{own, boot}}, score.Options{})
	if err != nil || !slices.Equal(report.NotRated, []string{"2.1 own"}) || len(report.Versions) != 1 {
		t.Errorf("report %+v, error %v; want 2.1 own as not rated", report, err)
	}

	// Also when the catalog has stories of that version.
	missing := score.Story{ID: "reset", SpecRef: "OCPP 2.1 Part 2 -K01 SetChargingProfile", OCPPVersion: "2.1"}

	report, err = score.Calculate([]score.Run{{own, boot}}, score.Options{Catalog: []score.Story{missing}})
	if err != nil || !slices.Equal(report.NotRated, []string{"2.1 own"}) {
		t.Errorf("not rated %v, error %v; want 2.1 own", report.NotRated, err)
	}
}

// A mistyped version would leave a certificate out without a word.
func TestCalculate_CertificateOfUnknownVersion(t *testing.T) {
	t.Parallel()

	options := score.Options{Certificates: []score.Certificate{{OCPPVersion: "2.01", Name: "Core"}}}

	_, err := score.Calculate([]score.Run{{story(bootStory, refBoot, score.Passed)}}, options)
	if !errors.Is(err, score.ErrCertificate) {
		t.Errorf("error %v, want %v", err, score.ErrCertificate)
	}
}

// A certificate counts only its own mandatory cases. A story that cannot run keeps
// the CSMS from being ready.
func TestCalculate_Certificates(t *testing.T) {
	t.Parallel()

	run := score.Run{
		story(bootStory, refBoot, score.Passed), story(reserveStory, refReserve, score.Absent),
		story(localListStory, refLocalList, score.Failed),
	}
	certificates := []score.Certificate{
		{OCPPVersion: "1.6", Name: "Boot", Cases: []score.Case{
			{ID: "case-1", Mandatory: true, Stories: []string{bootStory}},
			{ID: "case-2", Stories: []string{localListStory}},
		}},
		{OCPPVersion: "1.6", Name: "Reserve", Cases: []score.Case{
			{ID: "case-3", Mandatory: true, Stories: []string{reserveStory}},
			{ID: "case-4", Mandatory: true, Stories: []string{"no_run_has_this"}},
			{ID: "case-5", Mandatory: true},
		}},
		{OCPPVersion: "2.1", Name: "Other version"},
	}

	got := calculate(t, score.Options{Certificates: certificates}, run).Certificates
	if len(got) != 2 {
		t.Fatalf("got %d certificates, want the 2 of OCPP 1.6", len(got))
	}

	boot, reserve := got[0], got[1]
	if !boot.Ready || boot.Passed != 1 || boot.Mandatory != 1 {
		t.Errorf("Boot: %+v, want ready", boot)
	}

	if reserve.Ready || !slices.Equal(reserve.Missing, []string{"case-3", "case-4", "case-5"}) {
		t.Errorf("Reserve: %+v, want every case missing", reserve)
	}
}

func TestRank(t *testing.T) {
	t.Parallel()

	both := func(boot, list score.Outcome, more ...score.Result) []score.Run {
		return []score.Run{append(score.Run{
			story(bootStory, refBoot, boot), story(localListStory, refLocalList, list),
		}, more...)}
	}

	tests := map[string]struct {
		first  []score.Run
		second []score.Run
		winner score.Winner
	}{
		"better in every way": {
			first: both(
				score.Passed,
				score.Passed,
			),
			second: both(score.Passed, score.Failed),
			winner: score.WinnerFirst,
		},
		"worse in every way": {
			first: both(
				score.Failed,
				score.Failed,
			),
			second: both(score.Passed, score.Failed),
			winner: score.WinnerSecond,
		},
		"equal": {
			first: both(score.Passed, score.Failed), second: both(score.Passed, score.Failed), winner: score.Tie,
		},
		"an area that only one has counts": {
			first:  both(score.Passed, score.Failed, story(reserveStory, refReserve, score.Passed)),
			second: both(score.Passed, score.Failed, story(reserveStory, refReserve, score.Absent)),
			winner: score.WinnerFirst,
		},
		"a missing area is no better than a broken one": {
			first:  both(score.Passed, score.Passed, story(reserveStory, refReserve, score.Failed)),
			second: both(score.Passed, score.Passed, story(reserveStory, refReserve, score.Absent)),
			winner: score.Tie,
		},
		"each one is better in one area": {
			first:  both(score.Passed, score.Failed),
			second: both(score.Failed, score.Passed),
			winner: score.Tie,
		},
		"one more story decides": {
			first:  both(score.Failed, score.Failed, story("reset", refReset, score.Passed)),
			second: both(score.Failed, score.Failed, story("reset", refReset, score.Failed)),
			winner: score.WinnerFirst,
		},
	}

	for name, test := range tests {
		got, err := score.Rank(test.first, test.second)
		if err != nil {
			t.Fatalf("%s: Rank: %v", name, err)
		}

		if len(got) != 1 || got[0].Winner != test.winner {
			t.Errorf("%s: got %+v, want winner %s", name, got, test.winner)
		}
	}
}

func TestRank_WrongInput(t *testing.T) {
	t.Parallel()

	runs := []score.Run{{story(bootStory, refBoot, score.Passed)}}

	_, err := score.Rank(nil, runs)
	if !errors.Is(err, score.ErrNoStory) {
		t.Errorf("no first run: %v", err)
	}

	_, err = score.Rank(runs, nil)
	if !errors.Is(err, score.ErrNoStory) {
		t.Errorf("no second run: %v", err)
	}

	other := []score.Run{{{ID: "one", OCPPVersion: "2.1", SpecRef: "OCPP 2.1 Part 2 -B01 Boot"}}}

	got, err := score.Rank(runs, other)
	if err != nil || len(got) != 0 {
		t.Errorf("no shared version: got %+v, %v", got, err)
	}
}

// A story that a person decided to skip counts as failed, so its area cannot be complete.
func TestCalculate_Skipped(t *testing.T) {
	t.Parallel()

	skipped := story("reserve", "OCPP-J 1.6 §5.13 ReserveNow", score.Failed)
	skipped.Skipped = true

	report, err := score.Calculate([]score.Run{{story(bootStory, refBoot, score.Passed), skipped}}, score.Options{})
	if err != nil {
		t.Fatal(err)
	}

	got := report.Versions[0]
	if got.AreasPassed != 1 || got.AreasCouldPass != 1 || len(got.Areas) != 2 ||
		!slices.Equal(got.Skipped, []string{"reserve"}) ||
		len(got.NotProven) != 0 {
		t.Errorf("got %+v", got)
	}
}
