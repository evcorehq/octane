// SPDX-License-Identifier: MIT

package score

import (
	"maps"
	"math"
	"slices"

	"github.com/evcorehq/octane/pkg/engine/rand"
)

const (
	// samples is how often a score is calculated with other weights.
	samples = 4000

	// sampleSeed starts the random numbers. It never changes, so that the same
	// runs always give the same range.
	sampleSeed = 34

	// minFactor is the smallest factor of a weight, and factorRange what is
	// between it and the largest one.
	minFactor   = 0.5
	factorRange = 1.0

	// tail is the share of the scores on each side of the 95% range.
	tail = 0.025

	// certain is the share of the calculations that a CSMS must win to rank
	// higher.
	certain = 0.95

	// tolerance is the largest difference between two equal scores: the order
	// of a sum changes its last digits.
	tolerance = 1e-6
)

// Winner says which CSMS ranks higher.
type Winner string

// The values of a [Winner].
const (
	WinnerFirst  Winner = "first"
	WinnerSecond Winner = "second"
	Tie          Winner = "tie"
)

// Ranking compares two CSMSs for one OCPP version.
type Ranking struct {
	OCPPVersion string `json:"ocppVersion"`
	Winner      Winner `json:"winner"`
	// First and Second are the scores over the stories and areas that both
	// CSMSs have, so they can differ from the scores of [Calculate].
	First  int `json:"first"`
	Second int `json:"second"`
	// FirstWins and SecondWins are the shares of the calculations with other
	// weights that each one wins.
	FirstWins  float64 `json:"firstWins"`
	SecondWins float64 `json:"secondWins"`
	// Areas holds the areas that are in the scope of both.
	Areas   []string `json:"areas"`
	Stories int      `json:"stories"`
}

// Rank compares the CSMS that gave the runs first with the one that gave
// second, for each OCPP version that both have. The areas that declared holds
// are out of the scope of the first one.
func Rank(first, second []Run, declared []Area) ([]Ranking, error) {
	firsts, _, err := tallies(first)
	if err != nil {
		return nil, err
	}

	seconds, _, err := tallies(second)
	if err != nil {
		return nil, err
	}

	rankings := []Ranking{}

	for _, version := range slices.Sorted(maps.Keys(firsts)) {
		if seconds[version] == nil {
			continue
		}

		out, err := outOfScope(version, firsts[version], declared)
		if err != nil {
			return nil, err
		}

		otherOut, err := outOfScope(version, seconds[version], nil)
		if err != nil {
			return nil, err
		}

		one := shared(inScope(firsts[version], out), inScope(seconds[version], otherOut))
		other := shared(inScope(seconds[version], otherOut), one)

		if len(one) > 0 {
			rankings = append(rankings, compareStories(version, one, other))
		}
	}

	return rankings, nil
}

// shared returns the stories that others has too.
func shared(stories, others []tally) []tally {
	ids := map[string]bool{}
	for _, story := range others {
		ids[story.id] = true
	}

	return slices.DeleteFunc(slices.Clone(stories), func(story tally) bool { return !ids[story.id] })
}

// compareStories compares two lists of the same stories.
func compareStories(version string, first, second []tally) Ranking {
	firstModel, secondModel := newModel(first), newModel(second)

	var firstWins, secondWins int

	// Both get the same weights, since both have the same use cases.
	others := secondModel.sample()
	for index, one := range firstModel.sample() {
		switch {
		case one-others[index] > tolerance:
			firstWins++
		case others[index]-one > tolerance:
			secondWins++
		default:
		}
	}

	result := Ranking{
		OCPPVersion: version,
		Winner:      Tie,
		First:       firstModel.score(lowValue),
		Second:      secondModel.score(lowValue),
		FirstWins:   float64(firstWins) / samples,
		SecondWins:  float64(secondWins) / samples,
		Stories:     len(first),
	}

	switch {
	case result.FirstWins >= certain:
		result.Winner = WinnerFirst
	case result.SecondWins >= certain:
		result.Winner = WinnerSecond
	default:
	}

	for _, area := range firstModel {
		result.Areas = append(result.Areas, area.name)
	}

	return result
}

// sample returns the scores that other weights give.
func (m model) sample() []float64 {
	random := rand.Deterministic(sampleSeed)
	factor := func() float64 { return minFactor + factorRange*random.Float64() }

	scores := make([]float64, samples)
	for index := range scores {
		scores[index] = m.calculate(lowValue, factor)
	}

	return scores
}

// spread returns the limits of the middle 95% of the scores that other weights
// give.
func (m model) spread() (low, high int) {
	scores := m.sample()
	slices.Sort(scores)

	cut := int(tail * samples)

	return int(math.Round(scores[cut])), int(math.Round(scores[samples-1-cut]))
}
