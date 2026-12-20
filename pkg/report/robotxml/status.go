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
	case "passed":
		return robotStatusPass
	case "failed":
		return robotStatusFail
	case "skipped":
		return robotStatusSkip
	default:
		return "NOT RUN"
	}
}

// suiteStatus computes the suite-level Robot Framework status from all
// story statuses. Returns "FAIL" when any story failed; "PASS" otherwise.
func suiteStatus(stories []model.StoryReport) string {
	for _, s := range stories {
		if s.Status == "failed" {
			return robotStatusFail
		}
	}

	return robotStatusPass
}

// robotTime formats a time.Time value for the generated, start and time
// attributes: "YYYY-MM-DDTHH:MM:SS.ffffff" in UTC, as the Robot Framework
// 7.x schema requires.
func robotTime(t time.Time) string {
	return t.UTC().Format(robotTimeLayout)
}

// robotElapsed formats the time from start to end for an elapsed attribute:
// seconds with six decimals. An end before start gives zero, because Robot
// Framework has no negative elapsed time.
func robotElapsed(start, end time.Time) string {
	elapsed := max(end.Sub(start), time.Duration(0))

	return strconv.FormatFloat(elapsed.Seconds(), 'f', elapsedDecimals, floatBits)
}
