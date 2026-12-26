// SPDX-License-Identifier: MIT

// Package registry provides the global keyword registry for OCTANE's
// story DSL.
//
// Each keyword package has a Register function, which adds its keywords
// with [Register]. The registry is protected by a [sync.RWMutex], so
// several goroutines may call [Register] and [All] at the same time.
//
// Registration panics immediately on a collision: if two keywords
// share the same (Layer, OCPPVersion, Pattern) triple, the second
// [Register] call panics with a message that names both the new and
// existing registrant by their call sites (file and line number).
//
// [All] returns a fresh, stably-sorted copy of every registered
// keyword in (Layer ascending, OCPPVersion ascending, Pattern
// lexicographic) order, satisfying constitution principle IV
// (determinism).
package registry

import (
	"cmp"
	"fmt"
	"runtime"
	"slices"
	"sync"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern"
)

// registryKey is the uniqueness key for a keyword registration.
// Two keywords with the same (Layer, OCPPVersion, Pattern) triple
// are a collision and the second registration panics.
type registryKey struct {
	// layer is the keyword's layer (primitive or domain).
	layer api.Layer

	// version is the keyword's OCPP version scope.
	version api.OCPPVersion

	// pattern is the keyword's step-matching pattern string.
	pattern string
}

// global is the package-level registry state. It is never replaced;
// only its fields are mutated under mu. Zero value is correct.
var global = struct {
	mu       sync.RWMutex
	keywords []api.Keyword
	index    map[registryKey]string // the call site of each registration
}{
	index: make(map[registryKey]string),
}

// Register adds keyword to the global keyword registry. It panics if a
// keyword with the same (Layer, OCPPVersion, Pattern) triple has
// already been registered. The panic message includes the formatted
// call sites of both the existing and the new registrant so that
// keyword authors can locate the conflict quickly. It panics as well
// when the pattern is malformed, because no step can match it.
//
// Register is goroutine-safe. Programs call it at startup, before
// they run a story.
func Register(keyword api.Keyword) {
	caller := callerLocation()

	key := registryKey{
		layer:   keyword.Layer,
		version: keyword.OCPPVersion,
		pattern: keyword.Pattern,
	}

	if _, err := pattern.Parse(keyword.Pattern); err != nil {
		panic(fmt.Sprintf("registry: keyword at %s: %v", caller, err))
	}

	global.mu.Lock()
	defer global.mu.Unlock()

	if existing, dup := global.index[key]; dup {
		panic(fmt.Sprintf(
			"registry: keyword collision on pattern %q "+
				"(layer=%s, ocpp=%s): "+
				"existing registrant at %s, "+
				"new registrant at %s",
			keyword.Pattern,
			keyword.Layer,
			keyword.OCPPVersion,
			existing,
			caller,
		))
	}

	global.index[key] = caller
	global.keywords = append(global.keywords, keyword)
}

// All returns a fresh slice containing every registered keyword,
// sorted stably by (Layer ascending, OCPPVersion ascending, Pattern
// lexicographic). Callers may modify the returned slice without
// affecting the registry.
//
// The sort order satisfies constitution principle IV (determinism):
// repeated calls to All with the same set of registered keywords
// always return the same ordering regardless of registration order.
func All() []api.Keyword {
	global.mu.RLock()
	result := slices.Clone(global.keywords)
	global.mu.RUnlock()

	slices.SortStableFunc(result, func(left, right api.Keyword) int {
		return cmp.Or(
			cmp.Compare(left.Layer, right.Layer),
			cmp.Compare(left.OCPPVersion, right.OCPPVersion),
			cmp.Compare(left.Pattern, right.Pattern),
		)
	})

	return result
}

// callerSkip is the number of frames that runtime.Callers skips to reach the
// caller of [Register]: itself, callerLocation and Register.
const callerSkip = 3

// callerLocation returns the "file:line" of the code that called [Register],
// or "<unknown>".
func callerLocation() string {
	var pcs [1]uintptr

	count := runtime.Callers(callerSkip, pcs[:])

	frame, _ := runtime.CallersFrames(pcs[:count]).Next()
	if frame.File == "" {
		return "<unknown>"
	}

	return fmt.Sprintf("%s:%d", frame.File, frame.Line)
}
