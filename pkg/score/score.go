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

	// essentialWeight and otherWeight are the weights of a use case.
	essentialWeight = 2.0
	otherWeight     = 1.0

	// hashLength is how much of the hash of the story set is shown.
	hashLength = 8
)

// The lowest score of each grade.
const (
	minA = 900
	minB = 750
	minC = 600
	minD = 400
)

var (
	// ErrNoStory is returned when no run has a story that counts.
	ErrNoStory = errors.New("no story has a Spec-Ref")

	// ErrScope is returned for an area that cannot be left out of the score.
	ErrScope = errors.New("the area cannot be out of scope")
)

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

// Area names an area of an OCPP version.
type Area struct {
	OCPPVersion string
	Name        string
}

// Options change what [Calculate] does.
type Options struct {
	// OutOfScope holds the areas that the developers of the CSMS leave out. They
	// leave [VersionScore.Supported], and still count for the score.
	OutOfScope []Area

	// Certificates holds the certificates to rate the CSMS for.
	Certificates []Certificate
}

// Report is the score of a CSMS for each OCPP version.
type Report struct {
	FormulaVersion int            `json:"formulaVersion"`
	Versions       []VersionScore `json:"versions"`
	// NotRated holds the version and the id of the stories that do not count, as
	// in [VersionScore], when their version has no score.
	NotRated []string `json:"notRated,omitempty"`
}

// VersionScore is the score for one OCPP version.
type VersionScore struct {
	OCPPVersion string `json:"ocppVersion"`
	// Score counts every area, also one that the CSMS does not have.
	Score int    `json:"score"`
	Grade string `json:"grade"`
	// Supported is the score of the areas in the scope alone: how well the CSMS
	// does what it supports.
	Supported int `json:"supported"`
	// CouldReach is the score when every story that is not proven passes.
	CouldReach int `json:"couldReach"`
	// Low and High hold 95% of the scores that other weights give.
	Low  int `json:"low"`
	High int `json:"high"`
	// Runs is how often the story with the fewest runs did run.
	Runs int `json:"runs"`
	// Stories is the number of stories that count, and StorySet a short hash
	// of their ids.
	Stories  int         `json:"stories"`
	StorySet string      `json:"storySet"`
	Areas    []AreaScore `json:"areas"`
	// EssentialNotPassed holds the essential stories that did not pass in
	// every run.
	EssentialNotPassed []string `json:"essentialNotPassed"`
	// NotProven holds the stories in the scope that at least one run could
	// not prove.
	NotProven []string `json:"notProven"`
	// Skipped holds the stories in the scope that a person decided not to run
	// in at least one run. They count as failed.
	Skipped []string `json:"skipped,omitempty"`
	// NotRated holds the stories whose Spec-Ref names no known section or use
	// case. They do not count.
	NotRated     []string           `json:"notRated,omitempty"`
	Certificates []CertificateScore `json:"certificates,omitempty"`
}

// AreaScore is the score of one area of the specification.
type AreaScore struct {
	Name string `json:"name"`
	// InScope is false for an area that the CSMS does not have. It counts as 0
	// for the score, and does not count for [VersionScore.Supported].
	InScope bool `json:"inScope"`
	// Score is the share of the area that works, from 0 to 1000.
	Score      int `json:"score"`
	CouldReach int `json:"couldReach"`
	Stories    int `json:"stories"`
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
}

// runs returns the number of results.
func (t tally) runs() int {
	return t.passed + t.absent + t.unsure + t.failed
}

// low returns the share of the runs in which the story passed.
func (t tally) low() float64 {
	return float64(t.passed) / float64(t.runs())
}

// high returns the share of the runs in which the story did not fail.
func (t tally) high() float64 {
	return 1 - float64(t.failed)/float64(t.runs())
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

	report := Report{FormulaVersion: FormulaVersion}

	for _, version := range slices.Sorted(maps.Keys(versions)) {
		stories := versions[version]

		out, err := outOfScope(version, stories, options.OutOfScope)
		if err != nil {
			return Report{}, err
		}

		one := scoreVersion(version, stories, out)
		one.NotRated = notRated[version]
		one.Certificates = scoreCertificates(version, stories, options.Certificates)
		report.Versions = append(report.Versions, one)
	}

	for _, version := range slices.Sorted(maps.Keys(notRated)) {
		if versions[version] != nil {
			continue
		}

		for _, id := range notRated[version] {
			report.NotRated = append(report.NotRated, version+" "+id)
		}
	}

	err = checkVersions(options.OutOfScope, versions)
	if err != nil {
		return Report{}, err
	}

	return report, nil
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
		slices.SortFunc(stories, func(a, b tally) int { return cmp.Compare(a.id, b.id) })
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

// outOfScope returns the names of the areas that the CSMS does not have: those
// that declared holds, and those of which no story could ever run.
func outOfScope(version string, stories []tally, declared []Area) (map[string]bool, error) {
	out := map[string]bool{}
	areas := groupByArea(stories)

	for name, members := range areas {
		out[name] = !hasEssential(members) && !slices.ContainsFunc(members, func(story tally) bool {
			return story.absent < story.runs()
		})
	}

	for _, area := range declared {
		if area.OCPPVersion != version {
			continue
		}

		name, members := findArea(areas, area.Name)

		switch {
		case members == nil:
			return nil, fmt.Errorf("%w: OCPP %s has no area %q, only %s",
				ErrScope, version, area.Name, strings.Join(slices.Sorted(maps.Keys(areas)), ", "))
		case hasEssential(members):
			return nil, fmt.Errorf("%w: %s of OCPP %s is essential", ErrScope, name, version)
		case slices.ContainsFunc(members, func(story tally) bool { return story.passed > 0 }):
			return nil, fmt.Errorf("%w: a story of %s passed with OCPP %s", ErrScope, name, version)
		default:
			out[name] = true
		}
	}

	return out, nil
}

// checkVersions returns an error for an area of a version that did not run.
func checkVersions(declared []Area, versions map[string][]tally) error {
	for _, area := range declared {
		if versions[area.OCPPVersion] == nil {
			return fmt.Errorf("%w: no run has a story of OCPP %q", ErrScope, area.OCPPVersion)
		}
	}

	return nil
}

// findArea returns the area with this name. Case does not count.
func findArea(areas map[string][]tally, wanted string) (string, []tally) {
	for name, members := range areas {
		if strings.EqualFold(name, wanted) {
			return name, members
		}
	}

	return wanted, nil
}

// groupByArea returns the stories of each area.
func groupByArea(stories []tally) map[string][]tally {
	areas := map[string][]tally{}
	for _, story := range stories {
		areas[story.useCase.area] = append(areas[story.useCase.area], story)
	}

	return areas
}

// hasEssential reports whether one of the stories is of an essential use case.
func hasEssential(stories []tally) bool {
	return slices.ContainsFunc(stories, func(story tally) bool { return story.useCase.essential })
}

// inScope returns the stories of the areas that the CSMS has.
func inScope(stories []tally, out map[string]bool) []tally {
	return slices.DeleteFunc(slices.Clone(stories), func(story tally) bool { return out[story.useCase.area] })
}

// scoreVersion returns the score of the stories of one version.
func scoreVersion(version string, stories []tally, out map[string]bool) VersionScore {
	supported := inScope(stories, out)
	model := newModel(stories)
	low, high := model.spread()

	result := VersionScore{
		OCPPVersion: version,
		Score:       model.score(lowValue),
		Supported:   newModel(supported).score(lowValue),
		CouldReach:  model.score(highValue),
		Low:         low,
		High:        high,
		Runs: slices.MinFunc(
			stories,
			func(a, b tally) int { return cmp.Compare(a.fresh, b.fresh) },
		).fresh,
		Stories:            len(stories),
		StorySet:           storySet(stories),
		EssentialNotPassed: []string{},
		NotProven:          []string{},
	}

	areas := groupByArea(stories)
	for _, name := range slices.Sorted(maps.Keys(areas)) {
		one := newModel(areas[name])
		result.Areas = append(result.Areas, AreaScore{
			Name:       name,
			InScope:    !out[name],
			Score:      one.score(lowValue),
			CouldReach: one.score(highValue),
			Stories:    len(areas[name]),
		})
	}

	for _, story := range supported {
		if story.useCase.essential && story.passed < story.runs() {
			result.EssentialNotPassed = append(result.EssentialNotPassed, story.id)
		}

		if story.absent+story.unsure > 0 {
			result.NotProven = append(result.NotProven, story.id)
		}

		if story.skipped > 0 {
			result.Skipped = append(result.Skipped, story.id)
		}
	}

	result.Grade = grade(result.Score, len(result.EssentialNotPassed) == 0)

	return result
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

// model holds the areas of a score, in the order of their names.
type model []modelArea

// modelArea holds the use cases of an area, in the order of their names.
type modelArea struct {
	name  string
	cases []modelCase
}

// modelCase is the mean of the stories of one use case.
type modelCase struct {
	weight float64
	low    float64
	high   float64
}

// newModel returns the model of these stories.
func newModel(stories []tally) model {
	areas := groupByArea(stories)
	result := make(model, 0, len(areas))

	for _, name := range slices.Sorted(maps.Keys(areas)) {
		cases := map[string][]tally{}
		for _, story := range areas[name] {
			cases[story.useCase.name] = append(cases[story.useCase.name], story)
		}

		area := modelArea{name: name}
		for _, name := range slices.Sorted(maps.Keys(cases)) {
			area.cases = append(area.cases, newCase(cases[name]))
		}

		result = append(result, area)
	}

	return result
}

// newCase returns the mean of the stories of a use case.
func newCase(stories []tally) modelCase {
	result := modelCase{weight: otherWeight}
	if hasEssential(stories) {
		result.weight = essentialWeight
	}

	for _, story := range stories {
		result.low += story.low() / float64(len(stories))
		result.high += story.high() / float64(len(stories))
	}

	return result
}

// lowValue returns what is proven.
func lowValue(one modelCase) float64 { return one.low }

// highValue returns what is left when everything that is not proven passes.
func highValue(one modelCase) float64 { return one.high }

// score returns the score with the weights of the formula.
func (m model) score(value func(modelCase) float64) int {
	return int(math.Round(m.calculate(value, func() float64 { return 1 })))
}

// calculate returns the power mean of the areas. It multiplies each weight by
// what factor returns.
func (m model) calculate(value func(modelCase) float64, factor func() float64) float64 {
	var total, weights float64

	for _, area := range m {
		var sum, size float64

		for _, one := range area.cases {
			weight := one.weight * factor()
			sum += weight * value(one)
			size += weight
		}

		weight := math.Sqrt(size) * factor()
		total += weight * math.Sqrt(sum/size)
		weights += weight
	}

	if weights == 0 {
		return 0
	}

	mean := total / weights

	return maxScore * mean * mean
}
