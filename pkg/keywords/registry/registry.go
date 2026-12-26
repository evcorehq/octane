// SPDX-License-Identifier: MIT

// Package registry provides the global keyword registry for OCTANE's
// story DSL.
//
// Each keyword package registers its keywords with [Register] from an
// exported Register function, which the program calls before a run.
// The registry is protected by a [sync.RWMutex], so [Register] and
// [All] may be called concurrently.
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
	mu      sync.RWMutex
	entries []api.Keyword
	index   map[registryKey]string // maps key → formatted caller
}{
	index: make(map[registryKey]string),
}

// Register adds keyword to the global keyword registry. It panics if a
// keyword with the same (Layer, OCPPVersion, Pattern) triple has
// already been registered. The panic message includes the formatted
// call sites of both the existing and the new registrant so that
// keyword authors can locate the conflict quickly.
//
// Register is goroutine-safe. It is intended to be called at program
// startup; a later call is permitted but unusual.
func Register(keyword api.Keyword) {
	_, file, line, _ := runtime.Caller(1)
	caller := fmt.Sprintf("%s:%d", file, line)

	key := registryKey{
		layer:   keyword.Layer,
		version: keyword.OCPPVersion,
		pattern: keyword.Pattern,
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
	global.entries = append(global.entries, keyword)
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
	defer global.mu.RUnlock()

	result := slices.Clone(global.entries)

	slices.SortStableFunc(result, func(left, right api.Keyword) int {
		if left.Layer != right.Layer {
			return cmp.Compare(left.Layer, right.Layer)
		}

		if left.OCPPVersion != right.OCPPVersion {
			return cmp.Compare(left.OCPPVersion, right.OCPPVersion)
		}

		return cmp.Compare(left.Pattern, right.Pattern)
	})

	return result
}
