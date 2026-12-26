// SPDX-License-Identifier: MIT

package runner

import "context"

// cancelNodes marks every node that has no result yet as skipped, because
// the run was canceled, and returns their ids in the order of the run. It
// does nothing when ctx is not canceled.
func cancelNodes(ctx context.Context, state *schedulerState) []string {
	if ctx.Err() == nil {
		return nil
	}

	var canceled []string

	for _, nodeID := range state.order {
		if state.status[nodeID] == nodeDone {
			continue
		}

		parts := splitNodeID(nodeID)

		state.status[nodeID] = nodeDone
		state.result[nodeID] = StoryResult{
			TestID:      parts.storyID,
			ScopeKey:    parts.scopeKey,
			Status:      StatusSkipped,
			Failure:     FailureSetup,
			CacheStatus: CacheMiss,
			Findings: []Finding{{
				Message:  "skipped: run cancelled: " + ctx.Err().Error(),
				Severity: severityError,
			}},
		}

		canceled = append(canceled, nodeID)
	}

	return canceled
}
