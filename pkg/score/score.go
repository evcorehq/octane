// SPDX-License-Identifier: MIT

package score

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// FormulaVersion is the version of the formula. Two scores are comparable only
// when they have the same one. A change needs an ADR.
const FormulaVersion = 2

// PublishedRuns is the number of runs that a published score needs.
const PublishedRuns = 3

const (
	// maxScore is the highest score.
	maxScore = 1000

	// perPercent is how many points one percent has.
	perPercent = 10

	// lastDigits is more than what the order of a sum changes in a score, and less
	// than what one story changes.
	lastDigits = 1e-6

	// hashLength is how much of the hash of the story set is shown.
	hashLength = 8
)

// allVersions returns the OCPP versions that the score of a CSMS counts.
func allVersions() []string {
	return []string{ocpp16, ocpp201, ocpp21}
}

// The lowest score of each grade.
const (
	minA = 900
	minB = 750
	minC = 600
	minD = 400
)

// ErrNoStory is returned when no run has a story that counts.
var ErrNoStory = errors.New("no story has a Spec-Ref")

// Outcome is what one run says about a story. A later value decides over an
// earlier one when a run has more results for one story.
type Outcome int

const (
	// Passed means that the wire showed what the specification requires.
	Passed Outcome = iota

	// Absent means that the story cannot run against this CSMS.
	Absent

	// NotProven means that a wrong test setup, or the failure of another
	// story, kept the story from giving an answer.
	NotProven

	// Failed means that the wire showed a failure.
	Failed
)

// OutcomeOf returns what the status and the failure of a story in a report say.
// Both have the words of octane.json.
func OutcomeOf(status, failure string) Outcome {
	switch {
	case status == "passed":
		return Passed
	case status == "skipped" && failure == "":
		return Absent
	case status == "failed" && failure != "setup":
		return Failed
	default:
		return NotProven
	}
}

// Result is the result of one story in one run.
type Result struct {
	ID          string
	OCPPVersion string
	// SpecRef is the Spec-Ref of the story. A story without one does not count.
	SpecRef string
	Outcome Outcome
	// Cached is true when the result comes from an earlier run.
	Cached bool
	// Skipped is true when a person decided not to run the story. The outcome
	// is then [Failed].
	Skipped bool
}

// Run holds the results of one run.
type Run []Result

// Story names a story that a CSMS can run.
type Story struct {
	ID          string
	OCPPVersion string
	SpecRef     string
}

// Options change what [Calculate] does.
type Options struct {
	// Catalog holds the stories that the score expects. One that no run has
	// counts as 0, like one that every run skipped.
	Catalog []Story

	// Certificates holds the certificates to rate the CSMS for.
	Certificates []Certificate
}

// Report is the score of a CSMS.
type Report struct {
	FormulaVersion int `json:"formulaVersion"`
	// Score is the mean of all areas of all OCPP versions, from 0 to 1000. It is
	// 1000 only when every story of [Options.Catalog] passed in every
	// run.
	Score int    `json:"score"`
	Grade string `json:"grade"`
	// AreasPassed is the number of areas in which every story passed.
	AreasPassed int `json:"areasPassed"`
	Areas       int `json:"areas"`
	// Versions holds the OCPP versions that the runs have.
	Versions []VersionScore `json:"versions"`
	// NoResults holds the versions of [Options.Catalog] that no run has. Their
	// areas count as 0.
	NoResults []string `json:"noResults"`
	// NotRated holds the version and the id of the stories that do not count, as
	// in [VersionScore], when their version has no score.
	NotRated []string `json:"notRated,omitempty"`
}

// VersionScore is the part of one OCPP version.
type VersionScore struct {
	OCPPVersion string `json:"ocppVersion"`
	// Score is the mean of the areas of this version, from 0 to 1000.
	Score       int    `json:"score"`
	Grade       string `json:"grade"`
	AreasPassed int    `json:"areasPassed"`
	// AreasCouldPass is AreasPassed when every story that is not proven passes.
	AreasCouldPass int         `json:"areasCouldPass"`
	Areas          []AreaScore `json:"areas"`
	// Runs is how often the story with the fewest runs did run.
	Runs int `json:"runs"`
	// Stories is the number of stories that count, StoriesPassed how many of them
	// passed in every run, and StorySet a short hash of their ids.
	Stories       int    `json:"stories"`
	StoriesPassed int    `json:"storiesPassed"`
	StorySet      string `json:"storySet"`
	// EssentialNotPassed holds the essential stories that did not pass in
	// every run.
	EssentialNotPassed []string `json:"essentialNotPassed"`
	// NotProven holds the stories that at least one run could not prove.
	NotProven []string `json:"notProven"`
	// NotRun holds the stories of [Options.Catalog] that no run has.
	NotRun []string `json:"notRun,omitempty"`
	// Skipped holds the stories that a person decided not to run in at least one
	// run. They count as failed.
	Skipped []string `json:"skipped,omitempty"`
	// NotRated holds the stories whose Spec-Ref names no known section or use
	// case. They do not count.
	NotRated     []string           `json:"notRated,omitempty"`
	Certificates []CertificateScore `json:"certificates,omitempty"`
}

// AreaScore says whether one area of the specification works.
type AreaScore struct {
	Name string `json:"name"`
	// Score goes from 0 to 1000. It is the share of the stories that passed in every
	// run, divided by one more than the number of the others.
	Score int `json:"score"`
	// Passed is true when every story of the area passed in every run.
	Passed bool `json:"passed"`
	// CouldPass is true when no story of the area failed.
	CouldPass     bool `json:"couldPass"`
	Stories       int  `json:"stories"`
	StoriesPassed int  `json:"storiesPassed"`
}

// value returns the area from 0 to 1. Each story that did not pass lowers it twice:
// the share of the passed stories falls, and the divisor grows.
func (a AreaScore) value() float64 {
	missed := a.Stories - a.StoriesPassed

	return float64(a.StoriesPassed) / float64(a.Stories) / float64(missed+1)
}

// tally is what all runs say about one story.
type tally struct {
	id      string
	useCase useCase
	passed  int
	absent  int
	unsure  int
	failed  int
	fresh   int
	skipped int
	// notRun is true for a story of the catalog that no run has.
	notRun bool
}

// runs returns the number of results.
func (t tally) runs() int {
	return t.passed + t.absent + t.unsure + t.failed
}

// allPassed reports whether the story passed in every run.
func (t tally) allPassed() bool {
	return !t.notRun && t.passed == t.runs()
}

// Calculate returns the score of the CSMS that gave these runs.
func Calculate(runs []Run, options Options) (Report, error) {
	versions, notRated, err := tallies(runs)
	if err != nil {
		return Report{}, err
	}

	err = checkCertificates(options.Certificates)
	if err != nil {
		return Report{}, err
	}

	addNotRun(versions, options.Catalog)

	report := Report{FormulaVersion: FormulaVersion, NoResults: []string{}}
	essential := true

	var areas []AreaScore

	for _, version := range slices.Sorted(maps.Keys(versions)) {
		stories := versions[version]

		one := scoreVersion(version, stories)
		one.NotRated = notRated[version]
		one.Certificates = scoreCertificates(version, stories, options.Certificates)

		areas = append(areas, one.Areas...)
		report.AreasPassed += one.AreasPassed
		essential = essential && len(one.EssentialNotPassed) == 0

		if len(one.NotRun) == one.Stories {
			report.NoResults = append(report.NoResults, version)
		} else {
			report.Versions = append(report.Versions, one)
		}
	}

	report.Areas = len(areas)
	report.Score = mean(areas)

	if !everyStoryPassed(runs, options.Catalog) {
		report.Score = min(report.Score, maxScore-1)
	}

	report.Grade = grade(report.Score, essential)
	report.NotRated = withVersion(notRated, versions)

	return report, nil
}

// withVersion returns the version and the id of the stories that are not rated and
// whose version has no score.
func withVersion(notRated map[string][]string, versions map[string][]tally) []string {
	var names []string

	for _, version := range slices.Sorted(maps.Keys(notRated)) {
		if versions[version] != nil {
			continue
		}

		for _, id := range notRated[version] {
			names = append(names, version+" "+id)
		}
	}

	return names
}

// everyStoryPassed reports whether every story of the catalog passed in every run
// that has it. It also looks at the stories without a Spec-Ref, which belong to no
// area.
func everyStoryPassed(runs []Run, catalog []Story) bool {
	passed := map[storyKey]bool{}

	for _, run := range runs {
		for _, result := range run {
			key := storyKey{version: result.OCPPVersion, id: result.ID}
			before, known := passed[key]
			passed[key] = result.Outcome == Passed && (before || !known)
		}
	}

	return !slices.ContainsFunc(catalog, func(story Story) bool {
		return !passed[storyKey{version: story.OCPPVersion, id: story.ID}]
	})
}

// addNotRun adds the stories of the catalog that no run has.
func addNotRun(versions map[string][]tally, catalog []Story) {
	known := map[storyKey]bool{}

	for version, stories := range versions {
		for _, story := range stories {
			known[storyKey{version: version, id: story.id}] = true
		}
	}

	for _, story := range catalog {
		if known[storyKey{version: story.OCPPVersion, id: story.ID}] {
			continue
		}

		named, err := classify(story.OCPPVersion, story.SpecRef)
		if err != nil {
			continue // such a story belongs to no area
		}

		versions[story.OCPPVersion] = append(versions[story.OCPPVersion],
			tally{id: story.ID, useCase: named, absent: 1, notRun: true})
	}

	for _, stories := range versions {
		sortByID(stories)
	}
}

// sortByID sorts stories by their ids.
func sortByID(stories []tally) {
	slices.SortFunc(stories, func(a, b tally) int { return cmp.Compare(a.id, b.id) })
}

// IsRated reports whether the Spec-Ref of result names a section or a use case
// that the score knows. Another story does not count.
func IsRated(result Result) bool {
	_, err := classify(result.OCPPVersion, result.SpecRef)

	return err == nil
}

// storyKey names a story of one OCPP version.
type storyKey struct{ version, id string }

// tallies counts the results of each story, sorted by id, for each version. It
// also returns the ids of the stories that name no known section or use case.
func tallies(runs []Run) (map[string][]tally, map[string][]string, error) {
	counts := map[storyKey]*tally{}
	unknown := map[storyKey]error{}

	for _, run := range runs {
		for key, result := range mergeResults(run) {
			count := counts[key]
			if count == nil {
				named, err := classify(result.OCPPVersion, result.SpecRef)
				if err != nil {
					unknown[key] = fmt.Errorf("story %s: %w", result.ID, err)

					continue
				}

				count = &tally{id: result.ID, useCase: named}
				counts[key] = count
			}

			count.add(result)
		}
	}

	if len(counts) == 0 {
		errs := slices.SortedFunc(maps.Values(unknown), func(a, b error) int {
			return cmp.Compare(a.Error(), b.Error())
		})

		return nil, nil, cmp.Or(errors.Join(errs...), ErrNoStory)
	}

	versions := map[string][]tally{}
	for key, count := range counts {
		versions[key.version] = append(versions[key.version], *count)
	}

	for _, stories := range versions {
		sortByID(stories)
	}

	return versions, notRated(unknown, counts), nil
}

// notRated returns the sorted ids of the stories of each version that no run
// gave a known section or use case.
func notRated(unknown map[storyKey]error, counts map[storyKey]*tally) map[string][]string {
	versions := map[string][]string{}

	for key := range unknown {
		if counts[key] == nil {
			versions[key.version] = append(versions[key.version], key.id)
		}
	}

	for _, ids := range versions {
		slices.Sort(ids)
	}

	return versions
}

// mergeResults returns the result of each story that counts. The worst result
// decides when a story ran for more than one station.
func mergeResults(run Run) map[storyKey]Result {
	merged := map[storyKey]Result{}

	for _, result := range run {
		if result.SpecRef == "" {
			continue
		}

		key := storyKey{version: result.OCPPVersion, id: result.ID}
		if other, ok := merged[key]; ok {
			result.Outcome = max(result.Outcome, other.Outcome)
			result.Cached = result.Cached || other.Cached
			result.Skipped = result.Skipped || other.Skipped
		}

		merged[key] = result
	}

	return merged
}

// add counts one result.
func (t *tally) add(result Result) {
	switch result.Outcome {
	case Passed:
		t.passed++
	case Absent:
		t.absent++
	case NotProven:
		t.unsure++
	case Failed:
		t.failed++
	default:
	}

	if !result.Cached {
		t.fresh++
	}

	if result.Skipped {
		t.skipped++
	}
}

// groupByArea returns the stories of each area.
func groupByArea(stories []tally) map[string][]tally {
	areas := map[string][]tally{}
	for _, story := range stories {
		areas[story.useCase.area] = append(areas[story.useCase.area], story)
	}

	return areas
}

// scoreVersion returns the score of the stories of one version.
func scoreVersion(version string, stories []tally) VersionScore {
	result := VersionScore{
		OCPPVersion:        version,
		Areas:              scoreAreas(stories),
		Runs:               fewestRuns(stories),
		Stories:            len(stories),
		StoriesPassed:      count(stories, tally.allPassed),
		StorySet:           storySet(stories),
		EssentialNotPassed: []string{},
		NotProven:          []string{},
	}

	for _, story := range stories {
		if story.useCase.essential && !story.allPassed() {
			result.EssentialNotPassed = append(result.EssentialNotPassed, story.id)
		}

		switch {
		case story.notRun:
			result.NotRun = append(result.NotRun, story.id)
		case story.absent+story.unsure > 0:
			result.NotProven = append(result.NotProven, story.id)
		default:
		}

		if story.skipped > 0 {
			result.Skipped = append(result.Skipped, story.id)
		}
	}

	result.AreasPassed = count(result.Areas, func(area AreaScore) bool { return area.Passed })
	result.Score = mean(result.Areas)
	result.AreasCouldPass = count(result.Areas, func(area AreaScore) bool { return area.CouldPass })
	result.Grade = grade(result.Score, len(result.EssentialNotPassed) == 0)

	return result
}

// scoreAreas returns the areas of the stories, in the order of their names.
func scoreAreas(stories []tally) []AreaScore {
	areas := groupByArea(stories)
	results := make([]AreaScore, 0, len(areas))

	for _, name := range slices.Sorted(maps.Keys(areas)) {
		members := areas[name]
		passed := count(members, tally.allPassed)
		area := AreaScore{
			Name:          name,
			Passed:        passed == len(members),
			CouldPass:     !slices.ContainsFunc(members, func(story tally) bool { return story.failed > 0 }),
			Stories:       len(members),
			StoriesPassed: passed,
		}
		area.Score = points(area.value())
		results = append(results, area)
	}

	return results
}

// count returns how many items match.
func count[T any](items []T, matches func(T) bool) int {
	total := 0

	for _, item := range items {
		if matches(item) {
			total++
		}
	}

	return total
}

// mean returns the mean of the areas, from 0 to 1000.
func mean(areas []AreaScore) int {
	if len(areas) == 0 {
		return 0
	}

	var sum float64
	for _, area := range areas {
		sum += area.value()
	}

	return points(sum / float64(len(areas)))
}

// points returns a value from 0 to 1 on the scale to 1000. It rounds down, so only a
// complete result has the highest score.
func points(value float64) int {
	return int(maxScore*value + lastDigits)
}

// Percent returns points from 0 to 1000 as a percentage. An area and an OCPP version
// are shown this way, since only the score of all versions counts to 1000.
func Percent(points int) string {
	return fmt.Sprintf("%d.%d%%", points/perPercent, points%perPercent)
}

// fewestRuns returns how often the story with the fewest runs did run. A story that
// no run has does not count.
func fewestRuns(stories []tally) int {
	fewest := math.MaxInt

	for _, story := range stories {
		if !story.notRun {
			fewest = min(fewest, story.fresh)
		}
	}

	return fewest
}

// grade returns the grade of a score. Only a CSMS that passes every essential
// story gets an A.
func grade(score int, essential bool) string {
	switch {
	case score >= minA && essential:
		return "A"
	case score >= minB:
		return "B"
	case score >= minC:
		return "C"
	case score >= minD:
		return "D"
	default:
		return "E"
	}
}

// storySet returns a short hash of the ids of the stories.
func storySet(stories []tally) string {
	ids := make([]string, len(stories))
	for index, story := range stories {
		ids[index] = story.id
	}

	sum := sha256.Sum256([]byte(strings.Join(ids, "\n")))

	return hex.EncodeToString(sum[:])[:hashLength]
}
