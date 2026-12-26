// SPDX-License-Identifier: MIT

package pattern

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// errUnknownPlaceholderType is returned when a placeholder's type is
// not supported.
var errUnknownPlaceholderType = errors.New("internal: unknown placeholder type")

// float64BitSize is the bit-width passed to strconv.ParseFloat.
const float64BitSize = 64

// CoercionError is returned by [Coerce] when a captured string
// token cannot be converted to the Go type declared by its
// placeholder. It carries the three fields that the registry layer
// needs to construct a [registry.TypeMismatchError] value for the
// caller.
//
// Callers outside the internal package (i.e., the registry itself)
// should inspect this error with [errors.As] and then wrap the
// fields in a registry.TypeMismatchError before returning to
// consumers. The split avoids a circular import: the registry
// package imports internal/pattern, so internal/pattern must not
// import the registry package.
type CoercionError struct {
	// ArgName is the placeholder name as declared in the pattern
	// (e.g., "n" in {n:int}).
	ArgName string

	// Expected is the placeholder type name as declared in the
	// pattern (e.g., "int", "bool", "duration").
	Expected string

	// Got is the raw string token supplied by the step text that
	// could not be converted to the expected type.
	Got string
}

// Error returns a human-readable description of the failed
// coercion in the same format used by registry.TypeMismatchError so
// that test assertions can compare message strings without
// importing the registry package.
func (e *CoercionError) Error() string {
	return fmt.Sprintf(
		"argument %q: expected type %s, got %q",
		e.ArgName,
		e.Expected,
		e.Got,
	)
}

// Coerce converts the raw string captures produced by [Match] into
// typed Go values according to the declared [PlaceholderType] of
// each [KindPlaceholder] token in tokens.
//
// The captures map must be the map returned by a successful [Match]
// call: keys are placeholder names, values are the raw step-text
// words. The tokens slice must be the slice returned by [Parse] for
// the same pattern. Only KindPlaceholder tokens are processed; all
// KindLiteral tokens are ignored.
//
// Coerce first removes the double quotes around a quoted value, so the
// step text station "CP01" gives the string CP01. Quotes are optional:
// station CP01 gives the same value.
//
// Coerce returns a new map[string]any whose keys are placeholder
// names and whose values have the following Go types:
//
//   - TypeString   → string (no conversion required)
//   - TypeAny      → string (stored as a raw string)
//   - TypeStation  → string (station handles are strings at the wire
//     level; semantic validation is the registry's job)
//   - TypeInt      → int   (base-10; strconv.Atoi)
//   - TypeFloat    → float64 (strconv.ParseFloat, bit-size 64; no Inf or NaN)
//   - TypeBool     → bool  ("true"/"false", case-insensitive)
//   - TypeDuration → time.Duration (time.ParseDuration, or a number and a
//     unit in words, such as "5 seconds"; see [durationUnits])
//
// If any conversion fails, Coerce returns nil and a *[CoercionError]
// identifying the argument name, declared type, and raw value that
// triggered the failure. The registry layer is expected to wrap the
// *CoercionError fields into a registry.TypeMismatchError before
// surfacing it to callers.
func Coerce(
	captures map[string]string,
	tokens []Token,
) (map[string]any, error) {
	result := make(map[string]any, len(captures))

	for i := range tokens {
		tok := tokens[i]
		if tok.Kind != KindPlaceholder {
			continue
		}

		raw, ok := captures[tok.Name]
		if !ok {
			continue
		}

		coerced, err := coerceOne(tok.Name, tok.Type, unquote(raw))
		if err != nil {
			return nil, err
		}

		result[tok.Name] = coerced
	}

	return result, nil
}

// coerceOne converts a single raw string value to the Go type
// declared by pType. It returns a *CoercionError when the
// conversion fails.
func coerceOne(
	name string,
	pType PlaceholderType,
	raw string,
) (any, error) {
	switch pType {
	case TypeString, TypeAny, TypeStation:
		return raw, nil

	case TypeInt:
		return coerceInt(name, raw)

	case TypeFloat:
		return coerceFloat(name, raw)

	case TypeBool:
		return coerceBool(name, raw)

	case TypeDuration:
		return coerceDuration(name, raw)

	default:
		// Parse rejects unknown types at registration time, so
		// reaching this branch indicates an internal invariant
		// violation rather than a user-facing authoring error.
		return nil, fmt.Errorf(
			"%w %q for argument %q",
			errUnknownPlaceholderType,
			pType,
			name,
		)
	}
}

// coerceInt parses raw as a base-10 integer.
func coerceInt(name, raw string) (any, error) {
	intVal, err := strconv.Atoi(raw)
	if err != nil {
		return nil, &CoercionError{
			ArgName:  name,
			Expected: string(TypeInt),
			Got:      raw,
		}
	}

	return intVal, nil
}

// coerceFloat parses raw as a finite 64-bit float. No step can use Inf or NaN.
func coerceFloat(name, raw string) (any, error) {
	floatVal, err := strconv.ParseFloat(raw, float64BitSize)
	if err != nil || math.IsInf(floatVal, 0) || math.IsNaN(floatVal) {
		return nil, &CoercionError{
			ArgName:  name,
			Expected: string(TypeFloat),
			Got:      raw,
		}
	}

	return floatVal, nil
}

// coerceBool parses raw as a case-insensitive boolean ("true"/"false").
func coerceBool(name, raw string) (any, error) {
	switch strings.ToLower(raw) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return nil, &CoercionError{
			ArgName:  name,
			Expected: string(TypeBool),
			Got:      raw,
		}
	}
}

// durationUnits are the units a duration in words may use, such as
// "5 seconds" or "1 minute". Story text uses this form; the Go form
// ("5s") stays valid.
var durationUnits = map[string]time.Duration{
	"millisecond":  time.Millisecond,
	"milliseconds": time.Millisecond,
	"second":       time.Second,
	"seconds":      time.Second,
	"minute":       time.Minute,
	"minutes":      time.Minute,
	"hour":         time.Hour,
	"hours":        time.Hour,
}

// durationWords is the number of words in a duration in words.
const durationWords = 2

// coerceDuration parses raw with time.ParseDuration, or as a number and a
// unit in words, such as "5 seconds". A negative duration is rejected in
// both forms: a timeout or a pause below zero has no meaning.
func coerceDuration(name, raw string) (any, error) {
	durVal, err := time.ParseDuration(raw)
	if err == nil && durVal >= 0 {
		return durVal, nil
	}

	durVal, ok := parseWordDuration(raw)
	if !ok {
		return nil, &CoercionError{
			ArgName:  name,
			Expected: string(TypeDuration),
			Got:      raw,
		}
	}

	return durVal, nil
}

// parseWordDuration parses a duration in words, such as "5 seconds" or
// "1.5 minutes".
func parseWordDuration(raw string) (time.Duration, bool) {
	words := strings.Fields(raw)
	if len(words) != durationWords {
		return 0, false
	}

	amount, ok := parseDurationAmount(words[0])
	if !ok {
		return 0, false
	}

	unit, ok := durationUnits[strings.ToLower(words[1])]
	if !ok {
		return 0, false
	}

	nanos := amount * float64(unit)
	if nanos >= maxDurationNanos {
		return 0, false
	}

	return time.Duration(nanos), true
}

// maxDurationNanos is the first float64 above the largest time.Duration.
// A product at or above it would overflow the conversion, whose result Go
// leaves to the platform.
const maxDurationNanos = float64(math.MaxInt64)

// parseDurationAmount parses the number of a duration in words. It accepts
// a finite number that is not negative, and rejects Inf and NaN, which
// strconv.ParseFloat would otherwise accept.
func parseDurationAmount(word string) (float64, bool) {
	amount, err := strconv.ParseFloat(word, float64BitSize)
	if err != nil || amount < 0 || math.IsInf(amount, 0) || math.IsNaN(amount) {
		return 0, false
	}

	return amount, true
}

// unquote removes the double quotes around a quoted step value and
// resolves its backslash escapes. A value that is not quoted, or whose
// quotes are not valid Go string syntax, keeps its text with only the
// outer quotes removed.
func unquote(raw string) string {
	if len(raw) < len(`""`) || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return raw
	}

	value, err := strconv.Unquote(raw)
	if err != nil {
		return raw[1 : len(raw)-1]
	}

	return value
}
