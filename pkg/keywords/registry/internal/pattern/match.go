// SPDX-License-Identifier: MIT

package pattern

import (
	"strings"
	"unicode"
)

const (
	// startPos is the initial position index used when scanning tokens.
	startPos = 0

	// noMatch is the sentinel returned by consumeLiteral on failure.
	noMatch = -1

	// oneWord is the number of step words consumed by a single
	// KindPlaceholder token.
	oneWord = 1

	// twoWords is the number of step words a duration in words, such as
	// "5 seconds", consumes.
	twoWords = 2

	// emptyWord is the length of a word with no characters yet.
	emptyWord = 0
)

// Match attempts to match a parsed keyword pattern (expressed as a
// slice of [Token] values produced by [Parse]) against a step text
// string. It returns the raw captured strings keyed by placeholder
// name and a boolean indicating whether the match succeeded.
//
// Matching rules:
//   - The step text is tokenised into whitespace-delimited words
//     before comparison begins. Leading, trailing, and runs of
//     internal whitespace in the step are all normalised.
//   - A [KindLiteral] token is split into words. Each word is
//     compared case-insensitively with the corresponding step word.
//     If any word does not match, the entire match fails.
//   - A [KindPlaceholder] token consumes exactly one step word and
//     stores its raw value in the returned map under the placeholder
//     name. Two exceptions: a duration in words ("5 seconds") takes two
//     words, and an {name:any} placeholder whose word starts with "[" or
//     "{" takes every word up to the closing bracket, so it holds a JSON
//     array or object with spaces. No type coercion is performed; that responsibility
//     belongs to the coercer (see coerce.go, task T-003-12).
//   - The match succeeds only when every token has been consumed and
//     no step words remain unconsumed.
//
// An empty step string or a mismatch in word count returns
// (nil, false). A successful match with no placeholders returns
// (map[string]string{}, true) — a non-nil empty map.
func Match(
	tokens []Token,
	step string,
) (map[string]string, bool) {
	stepWords := splitWords(step)
	if len(stepWords) == startPos {
		return nil, false
	}

	captures := make(map[string]string)
	pos := startPos

	for idx := range tokens {
		newPos, ok := consumeToken(tokens[idx], stepWords, pos, captures)
		if !ok {
			return nil, false
		}

		pos = newPos
	}

	if pos != len(stepWords) {
		return nil, false
	}

	return captures, true
}

// consumeToken processes a single token against the step words at position
// pos, updating captures for placeholders. It returns the new position and
// whether the token was consumed successfully.
func consumeToken(
	tok Token,
	stepWords []string,
	pos int,
	captures map[string]string,
) (int, bool) {
	switch tok.Kind {
	case KindLiteral:
		newPos := consumeLiteral(tok.Text, stepWords, pos)
		if newPos == noMatch {
			return startPos, false
		}

		return newPos, true

	case KindPlaceholder:
		if pos >= len(stepWords) {
			return startPos, false
		}

		if tok.Type == TypeDuration && isWordDuration(stepWords, pos) {
			captures[tok.Name] = stepWords[pos] + " " + stepWords[pos+oneWord]

			return pos + twoWords, true
		}

		if tok.Type == TypeAny {
			if end, ok := jsonValueEnd(stepWords, pos); ok {
				captures[tok.Name] = strings.Join(stepWords[pos:end], " ")

				return end, true
			}
		}

		captures[tok.Name] = stepWords[pos]

		return pos + oneWord, true

	default:
		// Unknown token kinds are silently skipped; new token
		// kinds added in future must be handled explicitly above.
		return pos, true
	}
}

// splitWords splits s into words on any run of Unicode whitespace. A
// double-quoted value is one word, even when it holds whitespace, and
// keeps its quotes: [Coerce] removes them. A backslash inside quotes
// escapes the next character. An unclosed quote runs to the end of s.
func splitWords(s string) []string {
	var (
		words   []string
		word    strings.Builder
		inQuote bool
		escaped bool
	)

	flush := func() {
		if word.Len() > emptyWord {
			words = append(words, word.String())
			word.Reset()
		}
	}

	for _, r := range s {
		switch {
		case escaped:
			escaped = false
		case inQuote && r == '\\':
			escaped = true
		case r == '"':
			inQuote = !inQuote
		case !inQuote && unicode.IsSpace(r):
			flush()

			continue
		default:
			// Any other rune is part of the word.
		}

		word.WriteRune(r)
	}

	flush()

	return words
}

// noEnd is the position jsonValueEnd returns when no JSON value starts
// or ends.
const noEnd = -1

// jsonValueEnd reports whether the step word at pos starts a JSON array
// or object, and returns the position after the word that closes it.
// Brackets inside quoted strings do not count. It returns false when the
// word does not start with "[" or "{", or when no word closes the value.
func jsonValueEnd(stepWords []string, pos int) (int, bool) {
	if !strings.HasPrefix(stepWords[pos], "[") && !strings.HasPrefix(stepWords[pos], "{") {
		return noEnd, false
	}

	var scan bracketScanner

	for end := pos; end < len(stepWords); end++ {
		scan.word(stepWords[end])

		if scan.depth == 0 {
			return end + oneWord, true
		}
	}

	return noEnd, false
}

// bracketScanner counts open JSON brackets across words, ignoring those
// inside quoted strings.
type bracketScanner struct {
	depth   int
	inQuote bool
	escaped bool
}

// word scans one step word and updates the bracket depth.
func (b *bracketScanner) word(word string) {
	for _, r := range word {
		if b.quoted(r) {
			continue
		}

		switch r {
		case '[', '{':
			b.depth++
		case ']', '}':
			b.depth--
		default:
			// Any other rune does not change the depth.
		}
	}
}

// quoted tracks quoted strings and escapes. It reports whether r is part
// of a quoted string, its quotes included, so it does not count.
func (b *bracketScanner) quoted(r rune) bool {
	switch {
	case b.escaped:
		b.escaped = false
	case b.inQuote && r == '\\':
		b.escaped = true
	case r == '"':
		b.inQuote = !b.inQuote
	default:
		return b.inQuote
	}

	return true
}

// isWordDuration reports whether the step words at pos and pos+1 are a
// duration written in words, such as "5 seconds": a number followed by a
// unit that [durationUnits] knows.
func isWordDuration(stepWords []string, pos int) bool {
	if pos+oneWord >= len(stepWords) {
		return false
	}

	if _, ok := parseDurationAmount(stepWords[pos]); !ok {
		return false
	}

	_, ok := durationUnits[strings.ToLower(stepWords[pos+oneWord])]

	return ok
}

// consumeLiteral splits literalText into words and verifies that the
// step words starting at pos match each literal word
// case-insensitively. It returns the new position (pos + number of
// literal words) on success, or -1 if any word does not match or
// there are not enough step words remaining.
func consumeLiteral(
	literalText string,
	stepWords []string,
	pos int,
) int {
	litWords := strings.Fields(literalText)

	if len(litWords) == startPos {
		return pos
	}

	if pos+len(litWords) > len(stepWords) {
		return noMatch
	}

	for offset, word := range litWords {
		if !strings.EqualFold(word, stepWords[pos+offset]) {
			return noMatch
		}
	}

	return pos + len(litWords)
}
