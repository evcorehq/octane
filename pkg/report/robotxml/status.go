// SPDX-License-Identifier: MIT

package robotxml

import (
	"time"

	"github.com/evcorehq/octane/pkg/report/model"
)

// robotTimeLayout is the Robot Framework datetime format.
// Example: "20260426 08:00:01.000"
const (
	robotStatusPass = "PASS"
	robotTimeLayout = "20060102 15:04:05.000"
)

// statusString maps an OCTANE story status string to the Robot Framework
// status attribute value. "passed" → "PASS", "failed" → "FAIL",
// "skipped" → "SKIP", any other value (including "bypassed") → "NOT RUN".
func statusString(status string) string {
	switch status {
	case "passed":
		return robotStatusPass
	case "failed":
		return "FAIL"
	case "skipped":
		return "SKIP"
	default:
		return "NOT RUN"
	}
}

// suiteStatus computes the suite-level Robot Framework status from all
// story statuses. Returns "FAIL" when any story failed; "PASS" otherwise.
func suiteStatus(stories []model.StoryReport) string {
	for _, s := range stories {
		if s.Status == "failed" {
			return "FAIL"
		}
	}

	return robotStatusPass
}

// robotTime formats a time.Time value for Robot Framework datetime fields.
// The format is "YYYYMMDD HH:MM:SS.mmm" as required by Robot Framework 7.x.
func robotTime(t time.Time) string {
	return t.UTC().Format(robotTimeLayout)
}
