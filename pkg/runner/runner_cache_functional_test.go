// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package integration_test — runner integration tests for Spec 005 Phase 6.
//
// Task: T-005-51
// AC2: Cache hit on second run: both stories are served from cache on re-run.

package runner_test

import (
	"context"
	"testing"

	_ "github.com/evcorehq/octane/pkg/keywords/primitive"
	"github.com/evcorehq/octane/pkg/runner"
)

// storyPrereq is a simple passing story with no dependencies.
const storyPrereq = `Meta
    Name:      Cache prereq story
    Id:        cache_prereq
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Prereq passes
    When  wait 0s
`

// storyDependent depends on cache_prereq.
const storyDependent = `Meta
    Name:      Cache dependent story
    Id:        cache_dependent
    Tags:      helper
    Stations:  1
    Timeout:   10s
    Depends:
      - id:    cache_prereq
        scope: per-station

Scenario: Dependent passes
    When  wait 0s
`

// Test_runner_RunCacheHitOnSecondRun asserts that both stories are served from
// the cache (CacheHitPass) on the second identical run.
func Test_runner_RunCacheHitOnSecondRun(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	cacheDir := t.TempDir()

	writeFile(t, storyDir+"/cache_prereq.story", storyPrereq)
	writeFile(t, storyDir+"/cache_dependent.story", storyDependent)

	cfg := cachedCfg(storyDir, cacheDir)

	// First run: both stories are cache misses and get executed.
	firstResult, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("first runner.Run: %v", err)
	}

	const expectedStoriesCount = 2
	if len(firstResult.Stories) != expectedStoriesCount {
		t.Fatalf(
			"first run: len(Stories): want %d, got %d",
			expectedStoriesCount,
			len(firstResult.Stories),
		)
	}

	assertAllCacheMiss(t, firstResult.Stories)

	// Second run with same config: both stories should be cache hits.
	secondResult, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("second runner.Run: %v", err)
	}

	if len(secondResult.Stories) != expectedStoriesCount {
		t.Fatalf(
			"second run: len(Stories): want %d, got %d",
			expectedStoriesCount,
			len(secondResult.Stories),
		)
	}

	assertAllCacheHit(t, secondResult.Stories)

	// Invariant: Summary.CacheHits must equal the number of stories.
	const expectedCacheHits = 2
	if secondResult.Summary.CacheHits != expectedCacheHits {
		t.Errorf(
			"second run: Summary.CacheHits: want %d, got %d",
			expectedCacheHits,
			secondResult.Summary.CacheHits,
		)
	}
}

// assertAllCacheMiss verifies that every story has a CacheMiss status.
func assertAllCacheMiss(t *testing.T, stories []runner.StoryResult) {
	t.Helper()

	for _, sr := range stories {
		if sr.CacheStatus != runner.CacheMiss {
			t.Errorf(
				"first run: story %q: want CacheMiss, got %s",
				sr.TestID,
				sr.CacheStatus,
			)
		}
	}
}

// assertAllCacheHit verifies that every story has a CacheHitPass or
// CacheHitSkip status.
func assertAllCacheHit(t *testing.T, stories []runner.StoryResult) {
	t.Helper()

	for _, story := range stories {
		isHit := story.CacheStatus == runner.CacheHitPass ||
			story.CacheStatus == runner.CacheHitSkip
		if !isHit {
			t.Errorf(
				"second run: story %q: want CacheHit*, got %s",
				story.TestID,
				story.CacheStatus,
			)
		}
	}
}
