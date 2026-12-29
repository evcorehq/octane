// SPDX-License-Identifier: MIT

// Package trend shows how the results of a CSMS change from run to run
// (ADR 0039).
//
// [Calculate] puts the runs in order and gives the points of each OCPP version.
// The text of a trend has one bar for each run. [Legend] explains the signs of
// a bar, and [Paint] colors them for a terminal.
package trend

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/score"
)

// ErrNoRun is returned when there is no run to show.
var ErrNoRun = errors.New("no run has a story with a Spec-Ref")

// The signs of the parts of a bar. Each one has its own look, so color is never
// the only signal.
const (
	Passed    = '█'
	Failed    = '▓'
	Skipped   = '▒'
	CannotRun = '░'
	NotRun    = '·'
)

// Legend says what the signs stand for. It fits in a window of the terminal
// interface, which has 72 cells.
const Legend = "█ passed  ▓ failed  ▒ skipped on purpose  ░ cannot run  · not run yet"

// Run is one run of the stories.
type Run struct {
	ID        string
	StartedAt time.Time
	Results   []score.Result
}

// Counts says how many stories have each result. Every story is in one count.
type Counts struct {
	Passed int `json:"passed"`
	// Failed leaves out the stories that a person decided to skip.
	Failed int `json:"failed"`
	// Skipped is the number of stories that a person decided to skip. They
	// count as failed for their area.
	Skipped int `json:"skipped"`
	// CannotRun is the number of stories that gave no answer: they do not work
	// with this CSMS, a prerequisite failed, or the test setup is wrong.
	CannotRun int `json:"cannotRun"`
	// NotRun is the number of stories that only a later run has.
	NotRun int `json:"notRun"`
}

// Point is what was known about the CSMS after one run.
type Point struct {
	RunID     string    `json:"runId"`
	StartedAt time.Time `json:"startedAt"`

	Counts

	// AreasPassed is the number of areas in which every story passed.
	AreasPassed int `json:"areasPassed"`
	Areas       int `json:"areas"`
}

// Version is the trend for one OCPP version.
type Version struct {
	OCPPVersion string `json:"ocppVersion"`
	// Stories is the number of stories in all runs, and Runs the number of
	// runs that have one of them.
	Stories int `json:"stories"`
	Runs    int `json:"runs"`
	// Points holds the last runs, the oldest one first.
	Points []Point `json:"points"`
}

// ran holds the results of one run for one OCPP version, by story id.
type ran struct {
	id      string
	at      time.Time
	results map[string]score.Result
}

// Calculate returns the trend for each OCPP version. A point uses the last
// result of every story up to its run, so a run of a few stories is no drop.
// Each version has at most last points; 0 means all. An area with a
// story of the catalog that no run has does not pass.
func Calculate(runs []Run, catalog []score.Story, last int) ([]Version, error) {
	runs = slices.SortedStableFunc(slices.Values(runs), func(a, b Run) int {
		return cmp.Or(a.StartedAt.Compare(b.StartedAt), cmp.Compare(a.ID, b.ID))
	})

	byVersion := map[string][]ran{}

	for _, run := range runs {
		for version, results := range merge(run.Results) {
			byVersion[version] = append(byVersion[version], ran{id: run.ID, at: run.StartedAt, results: results})
		}
	}

	if len(byVersion) == 0 {
		return nil, ErrNoRun
	}

	versions := make([]Version, 0, len(byVersion))

	for _, name := range slices.Sorted(maps.Keys(byVersion)) {
		version, err := follow(name, byVersion[name], catalog, last)
		if err != nil {
			return nil, err
		}

		versions = append(versions, version)
	}

	return versions, nil
}

// merge returns one result for each story that the score rates, by OCPP version and
// story id. The worst one decides when a story ran for more than one station,
// as in the score.
func merge(results []score.Result) map[string]map[string]score.Result {
	merged := map[string]map[string]score.Result{}

	for _, result := range results {
		if !score.IsRated(result) {
			continue
		}

		stories := merged[result.OCPPVersion]
		if stories == nil {
			stories = map[string]score.Result{}
			merged[result.OCPPVersion] = stories
		}

		if other, isKnown := stories[result.ID]; isKnown {
			result.Outcome = max(result.Outcome, other.Outcome)
			result.Skipped = result.Skipped || other.Skipped
		}

		stories[result.ID] = result
	}

	return merged
}

// follow returns the trend of one OCPP version over its runs.
func follow(name string, runs []ran, catalog []score.Story, last int) (Version, error) {
	// At first no story did run.
	state, todo := map[string]score.Result{}, map[string]bool{}

	for _, run := range runs {
		for id, result := range run.results {
			result.Outcome, result.Skipped = score.NotProven, false
			state[id], todo[id] = result, true
		}
	}

	version := Version{OCPPVersion: name, Stories: len(state), Runs: len(runs)}

	for index, run := range runs {
		maps.Copy(state, run.results)
		maps.DeleteFunc(todo, func(id string, _ bool) bool {
			_, hasRun := run.results[id]

			return hasRun
		})

		if last > 0 && index < len(runs)-last {
			continue
		}

		report, err := score.Calculate(
			[]score.Run{slices.Collect(maps.Values(state))}, score.Options{Catalog: catalog})
		if err != nil {
			return version, fmt.Errorf("run %s: %w", run.id, err)
		}

		version.Points = append(version.Points, Point{
			RunID: run.id, StartedAt: run.at, Counts: count(state, len(todo)),
			Areas: len(report.Versions[0].Areas), AreasPassed: report.Versions[0].AreasPassed,
		})
	}

	return version, nil
}

// count returns the counts of a state in which notRun stories did not run yet.
func count(state map[string]score.Result, notRun int) Counts {
	counts := Counts{NotRun: notRun}

	for _, result := range state {
		switch {
		case result.Skipped:
			counts.Skipped++
		case result.Outcome == score.Passed:
			counts.Passed++
		case result.Outcome == score.Failed:
			counts.Failed++
		default:
			counts.CannotRun++
		}
	}

	counts.CannotRun -= notRun

	return counts
}

// Bar draws the counts as a bar of width cells. A count that is not 0 has at
// least one cell, when there is room.
func (c Counts) Bar(width int) string {
	parts := []struct {
		sign         rune
		count, cells int
	}{
		{sign: Passed, count: c.Passed},
		{sign: Failed, count: c.Failed},
		{sign: Skipped, count: c.Skipped},
		{sign: CannotRun, count: c.CannotRun},
		{sign: NotRun, count: c.NotRun},
	}

	// Each cell goes to the part that has the fewest cells for its count
	// (the method of Sainte-Laguë), and first to a part without a cell.
	share := func(count, cells int) float64 {
		if cells == 0 && count > 0 {
			return math.Inf(1)
		}

		return float64(count) / float64(cells+cells+1)
	}

	for range width {
		next := &parts[0]
		for index := range parts {
			if one := &parts[index]; share(one.count, one.cells) > share(next.count, next.cells) {
				next = one
			}
		}

		if next.count > 0 {
			next.cells++
		}
	}

	var bar strings.Builder
	for _, one := range parts {
		bar.WriteString(strings.Repeat(string(one.sign), one.cells))
	}

	return bar.String()
}

// Paint gives every row of equal signs in text to ink, which adds the color.
func Paint(text string, ink func(sign rune, row string) string) string {
	const signs = string(Passed) + string(Failed) + string(Skipped) + string(CannotRun) + string(NotRun)

	var (
		painted strings.Builder
		row     []rune
	)

	flush := func() {
		if len(row) > 0 {
			painted.WriteString(ink(row[0], string(row)))
			row = row[:0]
		}
	}

	for _, letter := range text {
		if len(row) > 0 && row[0] != letter {
			flush()
		}

		if strings.ContainsRune(signs, letter) {
			row = append(row, letter)
		} else {
			painted.WriteRune(letter)
		}
	}

	flush()

	return painted.String()
}
