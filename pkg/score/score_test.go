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

// The expected values follow the formula of ADR 0034 and ADR 0045 by hand. Core has the
// use cases 4.2 and 5.14 with weight 2 each, so its weight is 2. The other
// areas have one use case of weight 1, so their weight is 1.
func TestCalculate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		run        score.Run
		score      int
		couldReach int
		grade      string
	}{
		"everything passes": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story(reserveStory, refReserve, score.Passed),
			},
			score: 1000, couldReach: 1000, grade: "A",
		},
		"nothing passes": {
			run:   score.Run{story(bootStory, refBoot, score.Failed)},
			score: 0, couldReach: 0, grade: "E",
		},
		// ((2*1 + 1*0) / 3)^2
		"a dead area costs more than its share": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story("reset", refReset, score.Passed),
				story(reserveStory, refReserve, score.Failed),
			},
			score: 444, couldReach: 444, grade: "D",
		},
		// Core is the mean of 1 and 0: ((2*sqrt(0.5) + 1) / 3)^2
		"stories of one use case share its weight": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story("boot_pending", refBoot, score.Passed),
				story("reset", refReset, score.Failed), story(reserveStory, refReserve, score.Passed),
			},
			score: 648, couldReach: 648, grade: "C",
		},
		// Reservation is the mean of 1 and an unknown value.
		"what is not proven counts as zero": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story("reset", refReset, score.Passed),
				story(reserveStory, refReserve, score.Passed), story("reservation_expired", refReserve, score.Absent),
			},
			score: 814, couldReach: 1000, grade: "B",
		},
		"a wrong test setup is not proven": {
			run:   score.Run{story(bootStory, refBoot, score.NotProven)},
			score: 0, couldReach: 1000, grade: "E",
		},
		"a helper does not count": {
			run: score.Run{
				story(bootStory, refBoot, score.Passed), story("connect", "", score.Failed),
			},
			score: 1000, couldReach: 1000, grade: "A",
		},
		"the worst station decides": {
			run: score.Run{
				story(bootStory, refBoot, score.Failed), story(bootStory, refBoot, score.Passed),
			},
			score: 0, couldReach: 0, grade: "E",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := calculate(t, score.Options{}, test.run)
			if got.Score != test.score || got.CouldReach != test.couldReach || got.Grade != test.grade {
				t.Errorf("got %d, could reach %d, grade %s; want %d, %d, %s",
					got.Score, got.CouldReach, got.Grade, test.score, test.couldReach, test.grade)
			}

			if got.Low > got.Score || got.High < got.Score {
				t.Errorf("the range %d to %d does not hold the score %d", got.Low, got.High, got.Score)
			}
		})
	}
}

// Ten essential stories of one use case, one of which fails, give 900. That is
// an A only when no essential story fails.
func TestCalculate_EssentialStoryHoldsTheGrade(t *testing.T) {
	t.Parallel()

	run := make(score.Run, 10)
	for index := range run {
		run[index] = story(fmt.Sprintf("boot_%d", index), refBoot, score.Passed)
	}

	run[0].Outcome = score.Failed

	got := calculate(t, score.Options{}, run)
	if got.Score != 900 || got.Grade != "B" || !slices.Equal(got.EssentialNotPassed, []string{"boot_0"}) {
		t.Errorf("got %d, grade %s, essential stories not passed %v", got.Score, got.Grade, got.EssentialNotPassed)
	}
}

func TestCalculate_MoreRuns(t *testing.T) {
	t.Parallel()

	passed := score.Run{story(bootStory, refBoot, score.Passed)}
	cached := score.Run{story(bootStory, refBoot, score.Passed)}
	cached[0].Cached = true

	got := calculate(t, score.Options{},
		passed, passed, cached, score.Run{story(bootStory, refBoot, score.Failed)})
	if got.Score != 750 || got.Grade != "B" {
		t.Errorf("three of four runs passed: got %d, grade %s; want 750, B", got.Score, got.Grade)
	}

	if got.Runs != 3 {
		t.Errorf("runs: got %d, want 3, since a cached story did not run", got.Runs)
	}
}

func TestCalculate_Scope(t *testing.T) {
	t.Parallel()

	declared := []score.Area{{OCPPVersion: "1.6", Name: "reservation"}}

	tests := map[string]struct {
		outcome  score.Outcome
		declared []score.Area
		inScope  bool
		wantErr  bool
	}{
		"absent area counts as 0":                {outcome: score.Absent},
		"a failure keeps the area":          {outcome: score.Failed, inScope: true},
		"a wrong setup keeps the area":      {outcome: score.NotProven, inScope: true},
		"declared area counts as 0":              {outcome: score.Failed, declared: declared},
		"declared area with a passed story": {outcome: score.Passed, declared: declared, wantErr: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			run := score.Run{story(bootStory, refBoot, score.Passed), story(reserveStory, refReserve, test.outcome)}

			report, err := score.Calculate([]score.Run{run}, score.Options{OutOfScope: test.declared})
			if test.wantErr {
				if !errors.Is(err, score.ErrScope) {
					t.Errorf("error %v, want ErrScope", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("Calculate: %v", err)
			}

			area := report.Versions[0].Areas[1]
			if area.Name != reservation || area.InScope != test.inScope {
				t.Errorf("area %+v, want %s with inScope %v", area, reservation, test.inScope)
			}

			// (sqrt(2) / (sqrt(2) + 1))^2: the area counts as 0, in the scope or not.
			if got := report.Versions[0]; got.Score != 343 {
				t.Errorf("score %d, want 343", got.Score)
			}

			want := 1000
			if test.inScope {
				want = 343
			}

			if got := report.Versions[0]; got.Supported != want {
				t.Errorf("supported areas %d, want %d", got.Supported, want)
			}
		})
	}
}

// The Core profile never leaves the scope, and a wrong name is no silent
// no-op.
func TestCalculate_WrongScope(t *testing.T) {
	t.Parallel()

	run := []score.Run{{story(bootStory, refBoot, score.Absent)}}

	got := calculate(t, score.Options{}, run...)
	if !got.Areas[0].InScope || got.Score != 0 {
		t.Errorf("Core: %+v with score %d, want it in the scope with 0", got.Areas[0], got.Score)
	}

	for _, area := range []score.Area{
		{OCPPVersion: "1.6", Name: "Core"},
		{OCPPVersion: "1.6", Name: "Reservations"},
		{OCPPVersion: "2.1", Name: reservation},
	} {
		_, err := score.Calculate(run, score.Options{OutOfScope: []score.Area{area}})
		if !errors.Is(err, score.ErrScope) {
			t.Errorf("%+v: error %v, want ErrScope", area, err)
		}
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

// A certificate counts only its own stories, and an absent area still keeps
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
	// Core has weight sqrt(2) and passes, Local list has weight 1 and fails.
	if !boot.Ready || boot.Passed != 1 || boot.Mandatory != 1 || boot.Score == nil || *boot.Score != 343 {
		t.Errorf("Boot: %+v, want ready with score 343", boot)
	}

	if reserve.Ready || reserve.Score == nil || *reserve.Score != 0 || !slices.Equal(reserve.Missing, []string{"case-3", "case-4", "case-5"}) {
		t.Errorf("Reserve: %+v, want score 0 and every case missing", reserve)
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
		"each one is better in an area of like weight": {
			first: both(score.Passed, score.Failed, story("firmware", "OCPP-J 1.6 -5.19 UpdateFirmware", score.Passed)),
			second: both(score.Passed, score.Passed,
				story("firmware", "OCPP-J 1.6 -5.19 UpdateFirmware", score.Failed)),
			winner: score.Tie,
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

// Two CSMSs that pass as many runs of one use case are equal, whichever story
// it is. The sums differ only in their last digits.
func TestRank_SameSharesInOtherStories(t *testing.T) {
	t.Parallel()

	const count = 10

	runs := func(passed ...int) []score.Run {
		all := make([]score.Run, count)

		for run := range all {
			for index, number := range passed {
				outcome := score.Failed
				if run < number {
					outcome = score.Passed
				}

				all[run] = append(all[run], story(fmt.Sprintf("reset_%d", index), refReset, outcome))
			}
		}

		return all
	}

	got, err := score.Rank(runs(1, 2, 3), runs(3, 2, 1))
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].Winner != score.Tie || got[0].FirstWins != 0 || got[0].SecondWins != 0 {
		t.Errorf("got %+v, want a tie without wins", got)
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

// A story that a person decided to skip counts as failed: it does not raise
// "could reach", and its area stays in the score.
func TestCalculate_Skipped(t *testing.T) {
	t.Parallel()

	skipped := story("reserve", "OCPP-J 1.6 §5.13 ReserveNow", score.Failed)
	skipped.Skipped = true

	report, err := score.Calculate([]score.Run{{story(bootStory, refBoot, score.Passed), skipped}}, score.Options{})
	if err != nil {
		t.Fatal(err)
	}

	got := report.Versions[0]
	if got.Score != got.CouldReach || got.Score == 1000 || !slices.Equal(got.Skipped, []string{"reserve"}) ||
		len(got.NotProven) != 0 {
		t.Errorf("got %+v", got)
	}
}
