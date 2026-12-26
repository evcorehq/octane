// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package story_test — black-box tests for the story parser.

package story_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/evcorehq/octane/pkg/story"
)

// TestDeterminism parses every .story file under scenarios/ 50 times and
// asserts that the JSON-serialized AST is byte-identical on every iteration.
// The parser must produce the same output for the same input
// regardless of invocation count or runtime state.
func TestDeterminism(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..", "scenarios")

	storyPaths := collectStoryPaths(t, root)

	for _, p := range storyPaths {
		t.Run(filepath.ToSlash(p), func(t *testing.T) {
			t.Parallel()
			runDeterminismCheck(t, p)
		})
	}
}

// runDeterminismCheck parses path 50 times and asserts byte-identical JSON
// on every iteration. It is extracted from TestDeterminism to keep the parent
// function's cognitive complexity within the configured limit.
func runDeterminismCheck(t *testing.T, path string) {
	t.Helper()

	src, readErr := os.ReadFile(filepath.Clean(path))
	if readErr != nil {
		t.Fatalf("reading %s: %v", path, readErr)
	}

	first, parseErr := story.Parse(path, src)
	if parseErr != nil {
		t.Fatalf("first parse of %s failed: %v", path, parseErr)
	}

	ref, serErr := json.Marshal(first)
	if serErr != nil {
		t.Fatalf("serialize first parse of %s: %v", path, serErr)
	}

	// Go changes the order of a map in each iteration over it, so an order that
	// leaks shows within a few parses. The suite has hundreds of stories.
	const iterations = 50

	for idx := 1; idx < iterations; idx++ {
		assertIterationMatch(t, path, src, ref, idx)
	}
}

// assertIterationMatch performs one parse iteration and compares against ref.
func assertIterationMatch(
	t *testing.T,
	path string,
	src []byte,
	ref []byte,
	idx int,
) {
	t.Helper()

	got, parseErr := story.Parse(path, src)
	if parseErr != nil {
		t.Fatalf("iteration %d: parse of %s failed: %v", idx, path, parseErr)
	}

	gotBytes, serErr := json.Marshal(got)
	if serErr != nil {
		t.Fatalf("iteration %d: serialize of %s failed: %v", idx, path, serErr)
	}

	if !bytes.Equal(ref, gotBytes) {
		t.Errorf(
			"iteration %d: parse of %s is not deterministic: "+
				"JSON differs from first parse",
			idx, path,
		)
		t.Logf("reference: %s", ref)
		t.Logf("got:       %s", gotBytes)
	}
}
