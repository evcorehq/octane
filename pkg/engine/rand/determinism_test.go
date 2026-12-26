// SPDX-License-Identifier: MIT

//go:build !functional && !integration

// Package rand_test contains black-box tests for the rand package.
package rand_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/engine/rand"
)

const (
	// goldenSeed is the seed of the golden sequence.
	goldenSeed uint64 = 0xDEADBEEF

	// intnBound is the upper bound for Intn calls in these tests.
	intnBound = 100

	// iterRange is the number of iterations for range-check loops.
	iterRange = 20
)

// TestGoldenSequence verifies that Deterministic(goldenSeed) produces the exact
// golden sequence, drawn in this order from one source. If it changes, a run is
// no longer repeatable with the seed of an earlier one: find out why before
// updating the values.
func TestGoldenSequence(t *testing.T) {
	t.Parallel()

	rng := rand.Deterministic(goldenSeed)

	for index, want := range []int64{
		597728187450255743, 5905879438849105626, 6200458422628470231,
		2156080055563053635, 4286555703373052804, 5935437820250642311,
		7785570495430472211, 8666312242828484705, 2997161554461854968,
		819933583207398863, 1145447176862202584, 7901221965921019868,
		5735419280001882410, 4177816216003567600, 2526656054580991210,
		1041471264482178515, 3980076034963716207, 50058807992993355,
		546392340153015798, 6361685935628303573,
	} {
		if got := rng.Int63(); got != want {
			t.Errorf("Int63[%d] = %d, want %d", index, got, want)
		}
	}

	for index, want := range []float64{
		0.7922225762829015, 0.15961138887565152, 0.271398117795402,
		0.8832252330479566, 0.8992383559120135, 0.13199738542030615,
		0.2597513076824052, 0.371252640695678, 0.8601252495371617,
		0.7564041323089473, 0.8052411702769897, 0.07068325071343995,
		0.583139569620237, 0.5545883153616629, 0.49428323722299106,
		0.4960427280051176, 0.6815548018092786, 0.9964235903383537,
		0.019301430454382484, 0.5164767780532273,
	} {
		if got := rng.Float64(); got != want {
			t.Errorf("Float64[%d] = %v, want %v", index, got, want)
		}
	}

	for index, want := range []int{
		16, 82, 16, 77, 99, 61, 92, 25, 4, 11,
	} {
		if got := rng.Intn(intnBound); got != want {
			t.Errorf("Intn[%d] = %d, want %d", index, got, want)
		}
	}
}

// TestDeterministicDifferentSeedsDiffer verifies that two different seeds
// produce different sequences, guarding against degenerate implementations.
func TestDeterministicDifferentSeedsDiffer(t *testing.T) {
	t.Parallel()

	rng1 := rand.Deterministic(goldenSeed)
	rng2 := rand.Deterministic(goldenSeed + 1)

	differ := false

	for range iterRange {
		if rng1.Int63() != rng2.Int63() {
			differ = true

			break
		}
	}

	if !differ {
		t.Error("expected different seeds to produce different sequences")
	}
}

// assertInt63NonNegative asserts that count consecutive Int63 calls produce
// non-negative values.
func assertInt63NonNegative(
	t *testing.T,
	rng interface{ Int63() int64 },
	count int,
) {
	t.Helper()

	for idx := range count {
		if val := rng.Int63(); val < 0 {
			t.Errorf("Int63[%d]=%d is negative", idx, val)
		}
	}
}

// assertFloat64InRange asserts that count consecutive Float64 calls produce
// values in [0.0, 1.0).
func assertFloat64InRange(
	t *testing.T,
	rng interface{ Float64() float64 },
	count int,
) {
	t.Helper()

	for idx := range count {
		val := rng.Float64()
		if val < 0.0 || val >= 1.0 {
			t.Errorf("Float64[%d]=%g out of [0.0, 1.0)", idx, val)
		}
	}
}

// assertIntnInRange asserts that count consecutive Intn(bound) calls produce
// values in [0, bound).
func assertIntnInRange(
	t *testing.T,
	rng interface{ Intn(n int) int },
	count, bound int,
) {
	t.Helper()

	for idx := range count {
		val := rng.Intn(bound)
		if val < 0 || val >= bound {
			t.Errorf("Intn(%d)[%d]=%d out of [0, %d)", bound, idx, val, bound)
		}
	}
}

// TestDeterministic_Ranges verifies that the numbers are in the ranges that the
// Rand interface gives.
func TestDeterministic_Ranges(t *testing.T) {
	t.Parallel()

	rng := rand.Deterministic(1)

	assertInt63NonNegative(t, rng, iterRange)
	assertFloat64InRange(t, rng, iterRange)
	assertIntnInRange(t, rng, iterRange, intnBound)
}
