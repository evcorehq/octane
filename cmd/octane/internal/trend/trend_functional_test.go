// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package trend_test

import (
	"errors"
	"testing"
	"time"

	"github.com/evcorehq/octane/cmd/octane/internal/trend"
	"github.com/evcorehq/octane/pkg/score"
)

// run returns a run on a day. Its results belong to the stories boot, list and
// reserve, in this order.
func run(day int, results ...score.Result) trend.Run {
	names := []struct{ id, spec string }{
		{"boot", "OCPP-J 1.6 §4.2 Boot"},
		{"list", "OCPP-J 1.6 §5.15 SendLocalList"},
		{"reserve", "OCPP-J 1.6 §5.13 ReserveNow"},
	}

	for index := range results {
		results[index].ID, results[index].SpecRef = names[index].id, names[index].spec
		results[index].OCPPVersion = "1.6"
	}

	at := time.Date(2026, 12, day, 10, 0, 0, 0, time.UTC)

	return trend.Run{ID: at.Format(time.DateOnly), StartedAt: at, Results: results}
}

var (
	passed  = score.Result{Outcome: score.Passed}
	failed  = score.Result{Outcome: score.Failed}
	skipped = score.Result{Outcome: score.Failed, Skipped: true}
	absent  = score.Result{Outcome: score.Absent}
)

func TestCalculate(t *testing.T) {
	t.Parallel()

	helper := run(2, passed)
	helper.Results[0].SpecRef = ""

	// The runs are not in the order of their time.
	runs := []trend.Run{run(4, passed), run(1, failed), run(3, failed, skipped, absent), helper}

	versions, err := trend.Calculate(runs, nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	if len(versions) != 1 || versions[0].Stories != 3 || versions[0].Runs != 3 {
		t.Fatalf("got %+v, want 3 stories and 3 runs of one version", versions)
	}

	want := []trend.Counts{
		{Failed: 1, NotRun: 2},
		{Failed: 1, Skipped: 1, CannotRun: 1},
		{Passed: 1, Skipped: 1, CannotRun: 1}, // a run of one story keeps the others
	}
	for index, point := range versions[0].Points {
		if point.Counts != want[index] {
			t.Errorf("run %s: got %+v, want %+v", point.RunID, point.Counts, want[index])
		}
	}

	first, last := versions[0].Points[0], versions[0].Points[2]
	if first.AreasPassed != 0 || last.AreasPassed != 1 || first.Areas != 3 || last.Areas != 3 {
		t.Errorf("areas %d of %d and %d of %d, want 0 and 1 of 3",
			first.AreasPassed, first.Areas, last.AreasPassed, last.Areas)
	}

	short, err := trend.Calculate(runs, nil, 1)
	if err != nil {
		t.Fatal(err)
	}

	if points := short[0].Points; len(points) != 1 || points[0] != last || short[0].Runs != 3 {
		t.Errorf("last 1: got %+v, want only %+v", short[0], last)
	}
}

// The score does not rate a story whose Spec-Ref names no known section. The
// trend leaves it out too, also when its version has no other story.
func TestCalculate_NotRated(t *testing.T) {
	t.Parallel()

	own := run(1, passed, failed)
	own.Results[1].SpecRef = "our rule 7"

	alone := run(2, failed)
	alone.Results[0].SpecRef, alone.Results[0].OCPPVersion = "our rule 7", "2.0.1"

	versions, err := trend.Calculate([]trend.Run{own, alone}, nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	if len(versions) != 1 || versions[0].OCPPVersion != "1.6" || versions[0].Stories != 1 {
		t.Errorf("got %+v, want one story of OCPP 1.6", versions)
	}
}

func TestCalculate_NoRun(t *testing.T) {
	t.Parallel()

	_, err := trend.Calculate(nil, nil, 0)
	if !errors.Is(err, trend.ErrNoRun) {
		t.Errorf("got %v, want %v", err, trend.ErrNoRun)
	}
}

func TestCounts_Bar(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		counts trend.Counts
		width  int
		want   string
	}{
		{"all parts", trend.Counts{Passed: 4, Failed: 2, Skipped: 2, CannotRun: 1, NotRun: 1}, 10, "████▓▓▒▒░·"},
		{"a small part still shows", trend.Counts{Passed: 500, Failed: 1}, 10, "█████████▓"},
		{"small parts take from the longest", trend.Counts{Passed: 97, Failed: 1, Skipped: 1, NotRun: 1}, 8, "█████▓▒·"},
		{"cells that are left over", trend.Counts{Passed: 1, Failed: 2}, 10, "███▓▓▓▓▓▓▓"},
		{"no story", trend.Counts{}, 10, ""},
		{"no room", trend.Counts{Passed: 1}, 0, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.counts.Bar(test.width); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestPaint(t *testing.T) {
	t.Parallel()

	got := trend.Paint("1 ██▓· x", func(_ rune, row string) string { return "<" + row + ">" })
	if want := "1 <██><▓><·> x"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLegend_FitsInWindow(t *testing.T) {
	t.Parallel()

	const window = 72

	if width := len([]rune(trend.Legend)); width > window {
		t.Errorf("the legend has %d cells, want at most %d", width, window)
	}
}
