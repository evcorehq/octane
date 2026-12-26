// SPDX-License-Identifier: MIT

package compare

import (
	"encoding/json"
	"errors"
	"fmt"
)

// schemaVersion is the only octane.json schema version that Compare reads.
const schemaVersion = 1

// scopeRun is the scope of a story that runs once in each run, as the other
// reports write it.
const scopeRun = "run"

// ErrSchemaVersion is returned when a report has a schema version that
// Compare does not read.
var ErrSchemaVersion = errors.New("unsupported report schema version")

// ErrDuplicateStory is returned when a report has two results of one story.
var ErrDuplicateStory = errors.New("two results of one story")

// report holds the parts of an octane.json report that Compare uses.
type report struct {
	SchemaVersion int     `json:"schemaVersion"`
	RunID         string  `json:"runId"`
	Stories       []story `json:"stories"`
}

// story holds the parts of one story result that Compare uses.
type story struct {
	TestID       string `json:"testId"`
	ScopeKey     string `json:"scopeKey"`
	OCPPVersion  string `json:"ocppVersion"`
	Status       string `json:"status"`
	TracePresent bool   `json:"tracePresent"`
	Trace        *trace `json:"trace"`
}

// trace holds the raw wire frames of one story.
type trace struct {
	Frames []json.RawMessage `json:"frames"`
}

// key returns the name Compare uses for a story in its differences.
func (s story) key() string {
	return s.TestID + "/" + s.ScopeKey
}

// hasTrace reports whether the story carries its wire trace.
func (s story) hasTrace() bool {
	return s.TracePresent && s.Trace != nil
}

// parseReport decodes an octane.json report. The name is used in errors.
func parseReport(name string, data []byte) (report, error) {
	var rep report

	err := json.Unmarshal(data, &rep)
	if err != nil {
		return report{}, fmt.Errorf("%s: %w", name, err)
	}

	if rep.SchemaVersion != schemaVersion {
		return report{}, fmt.Errorf(
			"%s: %w: %d",
			name,
			ErrSchemaVersion,
			rep.SchemaVersion,
		)
	}

	// Two results of one story would hide one of them in the comparison.
	seen := make(map[string]bool, len(rep.Stories))

	for index := range rep.Stories {
		one := &rep.Stories[index]

		// The id of the run is the scope of a story that runs once in each
		// run. It differs in every run, so it cannot name the story.
		if rep.RunID != "" && one.ScopeKey == rep.RunID {
			one.ScopeKey = scopeRun
		}

		if seen[one.key()] {
			return report{}, fmt.Errorf("%s: %w: %s", name, ErrDuplicateStory, one.key())
		}

		seen[one.key()] = true
	}

	return rep, nil
}
