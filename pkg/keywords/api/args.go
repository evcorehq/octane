// SPDX-License-Identifier: MIT

package api

import (
	"fmt"
	"time"
)

// Args holds the named parameter values extracted by the pattern
// matcher when a step text is resolved against a keyword pattern.
//
// Every typed accessor (String, Int, Float, Bool, Duration,
// Station, Any) panics if the requested key is absent or if the
// stored value is not the expected Go type. This is intentional:
// the resolver binds every placeholder of the pattern with its
// declared type, so a panic means that the keyword body and its
// pattern do not agree. Fix the keyword; do not guard the call with
// recover().
type Args struct {
	values map[string]any
}

// NewArgs creates an Args from the given key-value pairs. This
// constructor is called by the resolver after a successful
// pattern match; keyword authors do not call it directly.
func NewArgs(vals map[string]any) Args {
	return Args{values: vals}
}

// String returns the string value bound to name. It panics if
// name is absent or if the stored value is not a string.
func (a Args) String(name string) string {
	return lookup[string](a, name, "string")
}

// Int returns the int value bound to name. It panics if name
// is absent or if the stored value is not an int.
func (a Args) Int(name string) int {
	return lookup[int](a, name, "int")
}

// Float returns the float64 value bound to name. It panics if
// name is absent or if the stored value is not a float64.
func (a Args) Float(name string) float64 {
	return lookup[float64](a, name, "float64")
}

// Bool returns the bool value bound to name. It panics if name
// is absent or if the stored value is not a bool.
func (a Args) Bool(name string) bool {
	return lookup[bool](a, name, "bool")
}

// Duration returns the time.Duration value bound to name. It
// panics if name is absent or if the stored value is not a
// time.Duration.
func (a Args) Duration(name string) time.Duration {
	return lookup[time.Duration](a, name, "duration")
}

// Station returns the station handle string bound to name. The
// station type is semantically distinct from a bare string in
// the pattern grammar ({name:station}), but it is stored and
// retrieved as a Go string. It panics if name is absent or if
// the stored value is not a string.
func (a Args) Station(name string) string {
	return lookup[string](a, name, "station")
}

// Any returns the raw value bound to name without a type
// assertion. It panics if name is absent.
func (a Args) Any(name string) any {
	rawValue, ok := a.values[name]
	if !ok {
		panic(fmt.Sprintf(
			"api.Args: key %q not found; "+
				"this is a registry bug — the pattern "+
				"should declare {%s:<type>}",
			name, name,
		))
	}

	return rawValue
}

// Has reports whether name exists in the argument set. A
// keyword that has more than one pattern uses it to ask whether the
// step has an optional part.
func (a Args) Has(name string) bool {
	_, ok := a.values[name]

	return ok
}

// Len returns the number of bound arguments.
func (a Args) Len() int {
	return len(a.values)
}

// lookup returns the value of type T bound to name. It panics with a message
// that names the key and typeName when name is absent, or when its value has
// another type.
func lookup[T any](a Args, name, typeName string) T {
	raw, found := a.values[name]
	if !found {
		panic(fmt.Sprintf(
			"api.Args: key %q not found; "+
				"expected type %s — this is a registry "+
				"bug, not an authoring bug",
			name, typeName,
		))
	}

	value, ok := raw.(T)
	if !ok {
		panic(fmt.Sprintf(
			"api.Args: key %q has type %T, "+
				"want %s — the pattern type and the "+
				"accessor do not agree; fix the keyword "+
				"registration",
			name, raw, typeName,
		))
	}

	return value
}
