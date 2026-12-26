// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package pattern_test

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern"
)

// FuzzParsePattern checks that an accepted pattern parses to the same tokens
// after it is written again from them.
func FuzzParsePattern(f *testing.F) {
	for _, seed := range []string{
		"",
		"wait {duration:duration}",
		"station {station:string} sends {frame:any}",
		"{a:int}{b:int}",
		"{", "}", "{}", "{a}", "{:int}", "{a:}", "{a:nothing}", "a } b", "{a:int:int}", "{{a:int}}",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		tokens, err := pattern.Parse(text)
		if err != nil {
			if tokens != nil {
				t.Fatalf("Parse(%q) = %v with error %v", text, tokens, err)
			}

			return
		}

		written := make([]string, len(tokens))
		for index, token := range tokens {
			written[index] = token.Text
		}

		again, err := pattern.Parse(strings.Join(written, " "))
		if err != nil || !reflect.DeepEqual(again, tokens) {
			t.Fatalf("Parse(%q) = %v, then %v, %v", text, tokens, again, err)
		}
	})
}

// FuzzMatchStep matches any step text with a keyword of each argument type. A
// value that does not fit is a *CoercionError, and a number or a duration is one
// that a story can use.
func FuzzMatchStep(f *testing.F) {
	for _, seed := range []string{
		"", `"CP01"`, `"a b"`, `"\"" x`, `"open`, "5 seconds", "1.5 minutes", "5s", "-5s", "1e300 hours",
		"NaN", "Inf", "0x1p-2", "1_000", "9223372036854775808", "TRUE", `{"a": [1, "}"]}`, `[2, "x`, "{ } }",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value string) {
		for _, kind := range []string{"string", "any", "station", "int", "float", "bool", "duration"} {
			tokens, err := pattern.Parse("take {value:" + kind + "} now")
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}

			captures, ok := pattern.Match(tokens, "take "+value+" now")
			if !ok {
				continue
			}

			values, err := pattern.Coerce(captures, tokens)
			if err != nil {
				var coercion *pattern.CoercionError
				if !errors.As(err, &coercion) || values != nil {
					t.Fatalf("%s: %v, error %v (%T); want a *CoercionError", kind, values, err, err)
				}

				continue
			}

			checkValue(t, kind, values["value"])
		}
	})
}

// checkValue checks the Go type of a value, and that a story can use it.
func checkValue(t *testing.T, kind string, value any) {
	t.Helper()

	var ok bool

	switch kind {
	case "int":
		_, ok = value.(int)
	case "float":
		var number float64

		number, ok = value.(float64)
		ok = ok && !math.IsNaN(number) && !math.IsInf(number, 0)
	case "bool":
		_, ok = value.(bool)
	case "duration":
		var duration time.Duration

		duration, ok = value.(time.Duration)
		ok = ok && duration >= 0
	default:
		_, ok = value.(string)
	}

	if !ok {
		t.Fatalf("%s: got %v (%T)", kind, value, value)
	}
}
