// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package rand_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/engine/rand"
)

// The same seed gives the same numbers in each run.
func ExampleDeterministic() {
	const seed = 42

	first, second := rand.Deterministic(seed), rand.Deterministic(seed)
	fmt.Println(first.Int63() == second.Int63())
	fmt.Println(first.Float64() == second.Float64())
	// Output:
	// true
	// true
}
