// SPDX-License-Identifier: MIT

package score

import (
	"cmp"
	"maps"
	"slices"
)

// Winner says which CSMS ranks higher.
type Winner string

// The values of a [Winner].
const (
	WinnerFirst  Winner = "first"
	WinnerSecond Winner = "second"
	Tie          Winner = "tie"
)

// Ranking compares two CSMSs for one OCPP version, over the stories that both have
// a result for. So the numbers can differ from those of [Calculate].
type Ranking struct {
	OCPPVersion string `json:"ocppVersion"`
	Winner      Winner `json:"winner"`
	First       Side   `json:"first"`
	Second      Side   `json:"second"`
	// Areas holds the areas of these stories.
	Areas   []string `json:"areas"`
	Stories int      `json:"stories"`
}

// Side is what one of the two CSMSs passed.
type Side struct {
	// Score is the mean of the areas, from 0 to 1000.
	Score         int `json:"score"`
	StoriesPassed int `json:"storiesPassed"`
}

// Rank compares the CSMS that gave the runs first with the one that gave
// second, for each OCPP version that both have. The one with the higher score ranks
// higher. When both have the same, the number of stories decides.
func Rank(first, second []Run) ([]Ranking, error) {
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
		one := shared(firsts[version], seconds[version])
		other := shared(seconds[version], one)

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
	one, other := scoreVersion(version, first), scoreVersion(version, second)

	result := Ranking{
		OCPPVersion: version,
		Winner:      Tie,
		First:       Side{Score: one.Score, StoriesPassed: one.StoriesPassed},
		Second:      Side{Score: other.Score, StoriesPassed: other.StoriesPassed},
		Stories:     one.Stories,
	}

	order := cmp.Or(
		cmp.Compare(one.Score, other.Score), cmp.Compare(one.StoriesPassed, other.StoriesPassed))

	switch {
	case order > 0:
		result.Winner = WinnerFirst
	case order < 0:
		result.Winner = WinnerSecond
	default:
	}

	for _, area := range one.Areas {
		result.Areas = append(result.Areas, area.Name)
	}

	return result
}
