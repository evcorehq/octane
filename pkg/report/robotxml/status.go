// SPDX-License-Identifier: MIT

package robotxml

import (
	"strconv"
	"time"

	"github.com/evcorehq/octane/pkg/report/model"
)

// Robot Framework status values that the emitter names in more than one
// place.
const (
	robotStatusPass = "PASS"
	robotStatusFail = "FAIL"
	robotStatusSkip = "SKIP"
)

// robotTimeLayout is the xs:dateTime form that the Robot Framework 7.x
// schema requires for the generated, start and time attributes: ISO 8601
// with microseconds and no zone. OCTANE writes UTC.
// Example: "2026-04-26T08:00:01.000000"
const robotTimeLayout = "2006-01-02T15:04:05.000000"

// elapsedDecimals is the number of decimals of an elapsed attribute:
// microseconds, as Robot Framework writes.
const elapsedDecimals = 6

// floatBits is the size of the float that an elapsed attribute is formatted
// from.
const floatBits = 64

// statusString maps an OCTANE story status string to the Robot Framework
// status attribute value. "passed" → "PASS", "failed" → "FAIL",
// "skipped" → "SKIP", any other value (including "bypassed") → "NOT RUN".
func statusString(status string) string {
	switch status {
	case model.StatusPassed:
		return robotStatusPass
	case model.StatusFailed:
		return robotStatusFail
	case model.StatusSkipped:
		return robotStatusSkip
	default:
		return "NOT RUN"
	}
}

// suiteStatus computes the suite-level Robot Framework status from all
// story statuses, as Robot Framework does: "FAIL" when any story failed,
// "PASS" when at least one passed, and "SKIP" otherwise.
func suiteStatus(stories []model.StoryReport) string {
	status := robotStatusSkip

	for _, s := range stories {
		switch s.Status {
		case model.StatusFailed:
			return robotStatusFail
		case model.StatusPassed:
			status = robotStatusPass
		default:
		}
	}

	return status
}

// robotTime formats a time.Time value for the generated, start and time
// attributes: "YYYY-MM-DDTHH:MM:SS.ffffff" in UTC, as the Robot Framework
// 7.x schema requires.
func robotTime(t time.Time) string {
	return t.UTC().Format(robotTimeLayout)
}

// robotElapsed formats a duration for an elapsed attribute: seconds with six
// decimals.
func robotElapsed(took time.Duration) string {
	return strconv.FormatFloat(took.Seconds(), 'f', elapsedDecimals, floatBits)
}
