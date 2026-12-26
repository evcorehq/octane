// SPDX-License-Identifier: MIT

package pattern

import (
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/registry/internal/levenshtein"
)

const (
	// maxDistance is the largest distance of a pattern that is near a step.
	maxDistance = 5

	// valueDistance is the distance of a value that is missing, or that no
	// placeholder takes.
	valueDistance = 2
)

// Near returns the distance between a pattern and a step that does not match
// it, and whether they are near enough for a suggestion. The distance counts the
// letters that differ in the words of the pattern. The values that the
// placeholders take do not count, so a long value hides no small mistake.
//
// A pattern is near when the distance is 5 or less, and not more than half of
// its letters: "foo 5s" is not near "wait {duration:duration}".
func Near(tokens []Token, step string) (int, bool) {
	words := patternWords(tokens)
	letters := 0

	for _, word := range words {
		letters += len(word.literal)
	}

	distance := wordDistance(words, joinValues(splitWords(step)))

	return distance, distance <= min(maxDistance, letters/2)
}

// patternWord is one literal word of a pattern, or a placeholder.
type patternWord struct {
	literal       string
	isPlaceholder bool
}

// missing returns the distance of a step without the word.
func (w patternWord) missing() int {
	if w.isPlaceholder {
		return valueDistance
	}

	return len(w.literal)
}

// distance returns the distance between the word and a word of the step.
func (w patternWord) distance(word string) int {
	if w.isPlaceholder {
		return 0
	}

	return levenshtein.Distance(w.literal, word)
}

// patternWords returns the words of tokens.
func patternWords(tokens []Token) []patternWord {
	var words []patternWord

	for _, tok := range tokens {
		if tok.Kind == KindPlaceholder {
			words = append(words, patternWord{isPlaceholder: true})

			continue
		}

		for literal := range strings.FieldsSeq(tok.Text) {
			words = append(words, patternWord{literal: literal})
		}
	}

	return words
}

// joinValues makes one word of each JSON value and each duration in words, as
// [Match] does.
func joinValues(words []string) []string {
	var joined []string

	for pos := 0; pos < len(words); {
		end := pos + 1
		if isWordDuration(words, pos) {
			end++
		} else if jsonEnd, ok := jsonValueEnd(words, pos); ok {
			end = jsonEnd
		}

		joined = append(joined, strings.Join(words[pos:end], " "))
		pos = end
	}

	return joined
}

// extraDistance returns the distance of a word of the step that the pattern does
// not have.
func extraDistance(word string) int {
	if strings.ContainsAny(word[:1], `"[{0123456789`) {
		return valueDistance
	}

	return len(word)
}

// wordDistance returns the smallest distance between a pattern and a step, word
// by word.
func wordDistance(pattern []patternWord, step []string) int {
	// row[col] is the distance between the words of the pattern so far and the
	// first col words of the step.
	row := make([]int, len(step)+1)
	for col, word := range step {
		row[col+1] = row[col] + extraDistance(word)
	}

	for _, want := range pattern {
		diagonal := row[0]
		row[0] += want.missing()

		for col, word := range step {
			diagonal, row[col+1] = row[col+1], min(
				diagonal+want.distance(word),
				row[col+1]+want.missing(),
				row[col]+extraDistance(word),
			)
		}
	}

	return row[len(step)]
}
