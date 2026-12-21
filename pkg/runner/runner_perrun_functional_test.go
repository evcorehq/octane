// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package integration_test — runner integration tests for Spec 005 Phase 6.
//
// Task: T-005-54
// AC6: Per-run prereq runs exactly once regardless of how many dependents
// reference it. Three dependents sharing a per-run prereq produce exactly
// one prereq StoryResult entry.

package runner_test

import (
	"context"
	"testing"

	_ "github.com/evcorehq/octane/pkg/keywords/primitive"
	"github.com/evcorehq/octane/pkg/runner"
)

// storyPerRunPrereq is a per-run-scoped prereq used by three stories.
const storyPerRunPrereq = `Meta
    Name:      Per-run prereq
    Id:        pr_prereq
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Per-run prereq passes
    When  wait 0s
`

// storyPerRunDep1 depends on pr_prereq with per-run scope.
const storyPerRunDep1 = `Meta
    Name:      Per-run dependent 1
    Id:        pr_dep1
    Tags:      helper
    Stations:  1
    Timeout:   10s
    Depends:
      - id:    pr_prereq
        scope: per-run

Scenario: Dependent 1 passes
    When  wait 0s
`

// storyPerRunDep2 depends on pr_prereq with per-run scope.
const storyPerRunDep2 = `Meta
    Name:      Per-run dependent 2
    Id:        pr_dep2
    Tags:      helper
    Stations:  1
    Timeout:   10s
    Depends:
      - id:    pr_prereq
        scope: per-run

Scenario: Dependent 2 passes
    When  wait 0s
`

// storyPerRunDep3 depends on pr_prereq with per-run scope.
const storyPerRunDep3 = `Meta
    Name:      Per-run dependent 3
    Id:        pr_dep3
    Tags:      helper
    Stations:  1
    Timeout:   10s
    Depends:
      - id:    pr_prereq
        scope: per-run

Scenario: Dependent 3 passes
    When  wait 0s
`

// Test_runner_RunPerRunPrereqRunsOnce asserts that a per-run prereq appears
// exactly once in the results (with ScopeKey == RunID) even though three
// dependents reference it.
func Test_runner_RunPerRunPrereqRunsOnce(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()

	writeFile(t, storyDir+"/pr_prereq.story", storyPerRunPrereq)
	writeFile(t, storyDir+"/pr_dep1.story", storyPerRunDep1)
	writeFile(t, storyDir+"/pr_dep2.story", storyPerRunDep2)
	writeFile(t, storyDir+"/pr_dep3.story", storyPerRunDep3)

	cfg := noopCfg(storyDir)

	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}

	prereqEntries := collectByTestID(result.Stories, "pr_prereq")

	// Invariant: per-run prereq must appear exactly once.
	const (
		expectedPrereqCount = 1
		firstEntry          = 0
	)

	if len(prereqEntries) != expectedPrereqCount {
		t.Fatalf(
			"pr_prereq instance count: want %d, got %d",
			expectedPrereqCount,
			len(prereqEntries),
		)
	}

	// Invariant: the single prereq instance ScopeKey must equal the RunID.
	if prereqEntries[firstEntry].ScopeKey != result.RunID {
		t.Errorf(
			"pr_prereq ScopeKey: want RunID %q, got %q",
			result.RunID,
			prereqEntries[firstEntry].ScopeKey,
		)
	}

	// Invariant: prereq must have passed.
	if prereqEntries[firstEntry].Status != runner.StatusPassed {
		t.Errorf(
			"pr_prereq: want StatusPassed, got %s",
			prereqEntries[firstEntry].Status,
		)
	}

	assertDependentsPassed(
		t, result.Stories, []string{"pr_dep1", "pr_dep2", "pr_dep3"},
	)

	// Invariant: exactly 4 stories total (1 prereq + 3 dependents).
	const expectedTotal = 4
	if len(result.Stories) != expectedTotal {
		t.Errorf(
			"total stories: want %d, got %d",
			expectedTotal,
			len(result.Stories),
		)
	}
}

// collectByTestID returns all StoryResult entries whose TestID equals id.
func collectByTestID(
	stories []runner.StoryResult,
	id string,
) []runner.StoryResult {
	var out []runner.StoryResult

	for _, sr := range stories {
		if sr.TestID == id {
			out = append(out, sr)
		}
	}

	return out
}

// assertDependentsPassed checks that each id in ids is present and passed.
func assertDependentsPassed(
	t *testing.T,
	stories []runner.StoryResult,
	ids []string,
) {
	t.Helper()

	byID := storyResultsByTestID(stories)

	for _, storyID := range ids {
		storyResult, ok := byID[storyID]
		if !ok {
			t.Errorf("story %q missing from results", storyID)

			continue
		}

		if storyResult.Status != runner.StatusPassed {
			t.Errorf(
				"story %q: want StatusPassed, got %s",
				storyID,
				storyResult.Status,
			)
		}
	}
}
