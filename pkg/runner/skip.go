// SPDX-License-Identifier: MIT

package runner

import (
	"context"
	"time"

	"github.com/evcorehq/octane/pkg/internal/redact"
)

// cancelNodes marks every node that has no result yet as skipped, because
// the run was canceled, and returns their ids in the order of the run. The time
// of each result is now. It does nothing when ctx is not canceled.
func cancelNodes(ctx context.Context, state *schedulerState, now time.Time) []string {
	if ctx.Err() == nil {
		return nil
	}

	var canceled []string

	for _, nodeID := range state.order {
		if state.status[nodeID] == nodeDone {
			continue
		}

		storyID, scopeKey := splitNodeID(nodeID)

		state.status[nodeID] = nodeDone
		state.result[nodeID] = StoryResult{
			TestID:      storyID,
			ScopeKey:    scopeKey,
			Status:      StatusSkipped,
			Failure:     FailureSetup,
			CacheStatus: CacheMiss,
			StartedAt:   now,
			FinishedAt:  now,
			Findings: []Finding{{
				Message:  "skipped: run cancelled: " + ctx.Err().Error(),
				Severity: severityError,
			}},
		}

		canceled = append(canceled, nodeID)
	}

	return canceled
}

// recordedSkipResult returns the result of a story that a person decided not
// to run (ADR 0038): a failure without a run.
func recordedSkipResult(params execParams, skip Skip, startedAt time.Time) StoryResult {
	skip.Reason = redact.Text(skip.Reason)

	message := "skipped on purpose"
	if skip.By != "" {
		message += " by " + skip.By
	}

	if !skip.At.IsZero() {
		message += " on " + skip.At.UTC().Format(time.DateOnly)
	}

	if skip.Reason != "" {
		message += ": " + skip.Reason
	}

	return StoryResult{
		TestID:      params.storyNode.story.Meta.ID,
		ScopeKey:    params.storyNode.scopeKey,
		Status:      StatusFailed,
		Failure:     FailureSkip,
		Skip:        &skip,
		CacheStatus: CacheBypassed,
		StartedAt:   startedAt,
		FinishedAt:  params.clk.Now(),
		Findings:    []Finding{{Message: message, Severity: severityError}},
	}
}
