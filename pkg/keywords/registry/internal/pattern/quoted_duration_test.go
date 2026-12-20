// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package pattern_test

import (
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern"
)

// resolveStep parses pat, matches step against it and coerces the
// captures. It fails the test when the step does not match.
func resolveStep(t *testing.T, pat, step string) (map[string]any, error) {
	t.Helper()

	tokens, err := pattern.Parse(pat)
	if err != nil {
		t.Fatalf(fmtParseErr, err)
	}

	captures, ok := pattern.Match(tokens, step)
	if !ok {
		t.Fatalf("Match(%q, %q): want a match", pat, step)
	}

	return pattern.Coerce(captures, tokens)
}

// Test_pattern_quotedValues checks that a quoted value is one word and
// reaches the keyword without its quotes, and that quotes stay optional.
func Test_pattern_quotedValues(t *testing.T) {
	t.Parallel()

	const pat = "station {station:station} sends {reason:string} with {n:int}"

	tests := []struct {
		name        string
		step        string
		wantStation string
		wantReason  string
		wantN       int
	}{
		{"quoted", `station "CP01" sends "PowerUp" with "3"`, "CP01", "PowerUp", 3},
		{"unquoted", `station CP01 sends PowerUp with 3`, "CP01", "PowerUp", 3},
		{"spaces inside quotes", `station "CP 01" sends "Power Up" with 3`, "CP 01", "Power Up", 3},
		{"escaped quote", `station "CP\"01" sends PowerUp with 3`, `CP"01`, "PowerUp", 3},
		{"empty quotes", `station "" sends PowerUp with 3`, "", "PowerUp", 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := resolveStep(t, pat, tc.step)
			if err != nil {
				t.Fatalf(fmtCoerceUnexpectedErr, err)
			}

			if got["station"] != tc.wantStation {
				t.Errorf("station = %#v, want %q", got["station"], tc.wantStation)
			}

			if got["reason"] != tc.wantReason {
				t.Errorf("reason = %#v, want %q", got["reason"], tc.wantReason)
			}

			if got["n"] != tc.wantN {
				t.Errorf("n = %#v, want %d", got["n"], tc.wantN)
			}
		})
	}
}

// Test_pattern_unclosedQuote checks that an unclosed quote runs to the
// end of the step, so the step does not match a pattern with more words.
func Test_pattern_unclosedQuote(t *testing.T) {
	t.Parallel()

	tokens, err := pattern.Parse("station {station:station} is up")
	if err != nil {
		t.Fatalf(fmtParseErr, err)
	}

	if _, ok := pattern.Match(tokens, `station "CP01 is up`); ok {
		t.Error("Match: want no match for an unclosed quote")
	}
}

// Test_pattern_durationInWords checks the durations story text uses, such
// as "5 seconds", next to the Go form.
func Test_pattern_durationInWords(t *testing.T) {
	t.Parallel()

	const pat = "it happens within {timeout:duration}"

	tests := []struct {
		step string
		want time.Duration
	}{
		{"it happens within 30s", 30 * time.Second},
		{"it happens within 5 seconds", 5 * time.Second},
		{"it happens within 1 second", time.Second},
		{"it happens within 2 Minutes", 2 * time.Minute},
		{"it happens within 1 hour", time.Hour},
		{"it happens within 3 hours", 3 * time.Hour},
		{"it happens within 1 minute", time.Minute},
		{"it happens within 250 milliseconds", 250 * time.Millisecond},
		{"it happens within 1 millisecond", time.Millisecond},
		{"it happens within 1.5 seconds", 1500 * time.Millisecond},
		{`it happens within "10 seconds"`, 10 * time.Second},
	}

	for _, tc := range tests {
		t.Run(tc.step, func(t *testing.T) {
			t.Parallel()

			got, err := resolveStep(t, pat, tc.step)
			if err != nil {
				t.Fatalf(fmtCoerceUnexpectedErr, err)
			}

			if got["timeout"] != tc.want {
				t.Errorf("timeout = %#v, want %v", got["timeout"], tc.want)
			}
		})
	}
}

// Test_pattern_durationInWordsRejected checks durations that are not
// valid: a negative amount in either form, an unknown unit, a missing
// number, Inf, NaN, and an amount too large for a time.Duration.
func Test_pattern_durationInWordsRejected(t *testing.T) {
	t.Parallel()

	tokens, err := pattern.Parse("{timeout:duration}")
	if err != nil {
		t.Fatalf(fmtParseErr, err)
	}

	for _, raw := range []string{
		`"-5 seconds"`, `"5 fortnights"`, `"many seconds"`, `"5 seconds later"`,
		`"Inf seconds"`, `"NaN seconds"`, `"+Inf minutes"`, `"1e300 hours"`,
		`"2562048 hours"`, `"-5s"`,
	} {
		_, coerceErr := pattern.Coerce(map[string]string{"timeout": raw}, tokens)
		if coerceErr == nil {
			t.Errorf("Coerce(%s): want an error", raw)
		}
	}
}

// Test_pattern_durationUnitOnlyForDurations checks that a number and a unit
// stay two words for a placeholder that is not a duration.
func Test_pattern_durationUnitOnlyForDurations(t *testing.T) {
	t.Parallel()

	tokens, err := pattern.Parse("wait {n:int} seconds")
	if err != nil {
		t.Fatalf(fmtParseErr, err)
	}

	captures, ok := pattern.Match(tokens, "wait 5 seconds")
	if !ok || captures["n"] != "5" {
		t.Errorf("Match = %v, %v; want n=5", captures, ok)
	}
}

// Test_pattern_nonFiniteDurationDoesNotMatch checks that a step with a
// non-finite amount is not read as a duration in words, so "Inf" stays a
// word of its own and the step does not match the pattern.
func Test_pattern_nonFiniteDurationDoesNotMatch(t *testing.T) {
	t.Parallel()

	tokens, err := pattern.Parse("it happens within {timeout:duration}")
	if err != nil {
		t.Fatalf(fmtParseErr, err)
	}

	for _, step := range []string{"it happens within Inf seconds", "it happens within NaN seconds"} {
		if _, ok := pattern.Match(tokens, step); ok {
			t.Errorf("Match(%q): want no match", step)
		}
	}
}

// Test_pattern_largestDurationInWords checks the largest amount that still
// fits: 2562047 hours is below the time.Duration limit (about 2562047.8
// hours), and 2562048 hours is above it.
func Test_pattern_largestDurationInWords(t *testing.T) {
	t.Parallel()

	got, err := resolveStep(t, "it happens within {timeout:duration}", "it happens within 2562047 hours")
	if err != nil {
		t.Fatalf(fmtCoerceUnexpectedErr, err)
	}

	if want := 2562047 * time.Hour; got["timeout"] != want {
		t.Errorf("timeout = %v, want %v", got["timeout"], want)
	}
}
