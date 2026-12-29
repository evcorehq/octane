// SPDX-License-Identifier: MIT

// Package reportjson writes octane.json, the native report of OCTANE. [Write]
// turns a [model.Report] into byte-deterministic JSON.
//
// It is the format for programs, and the commands of OCTANE that read an earlier
// run read this file. Its times are in seconds and its durations in
// milliseconds, so a short duration can read 0. The member schemaVersion changes
// when a reader has to change.
package reportjson

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/score"
)

// jsonReport is the top-level JSON serialization struct for the report.
type jsonReport struct {
	SchemaVersion int         `json:"schemaVersion"`
	OctaneVersion string      `json:"octaneVersion"`
	RunID         string      `json:"runId"`
	Suite         string      `json:"suite"`
	Connection    string      `json:"connection,omitempty"`
	Target        string      `json:"target,omitempty"`
	Shard         string      `json:"shard,omitempty"`
	OCPPVersions  []string    `json:"ocppVersions"`
	StartedAt     string      `json:"startedAt"`
	FinishedAt    string      `json:"finishedAt"`
	DurationMS    int64       `json:"durationMs"`
	Summary       jsonSummary `json:"summary"`
	Score         *jsonTotal  `json:"score,omitempty"`
	Scores        []jsonScore `json:"scores,omitempty"`
	Stories       []jsonStory `json:"stories"`
}

// jsonSummary is the JSON serialization struct for the run summary.
type jsonSummary struct {
	Total       int     `json:"total"`
	Passed      int     `json:"passed"`
	Failed      int     `json:"failed"`
	Errors      int     `json:"errors"`
	Skipped     int     `json:"skipped"`
	CacheHits   int     `json:"cacheHits"`
	CacheMisses int     `json:"cacheMisses"`
	PassRate    float64 `json:"passRate"`
}

// jsonTotal is the JSON serialization struct for the score over all OCPP versions.
type jsonTotal struct {
	FormulaVersion int    `json:"formulaVersion"`
	Score          int    `json:"score"`
	Grade          string `json:"grade"`
}

// jsonScore is the JSON serialization struct for the score of one OCPP version.
type jsonScore struct {
	OCPPVersion    string `json:"ocppVersion"`
	FormulaVersion int    `json:"formulaVersion"`
	Score          int    `json:"score"`
	Grade          string `json:"grade"`
	Areas          int    `json:"areas"`
	AreasPassed    int    `json:"areasPassed"`
	AreasCouldPass int    `json:"areasCouldPass"`
	Stories        int    `json:"stories"`
	StoriesPassed  int    `json:"storiesPassed"`
	StorySet       string `json:"storySet"`
}

// jsonStory is the JSON serialization struct for a single story result.
type jsonStory struct {
	TestID       string        `json:"testId"`
	Name         string        `json:"name,omitempty"`
	ScopeKey     string        `json:"scopeKey"`
	OCPPVersion  string        `json:"ocppVersion"`
	SpecRef      string        `json:"specRef,omitempty"`
	Category     string        `json:"category"`
	Tags         []string      `json:"tags,omitempty"`
	Status       string        `json:"status"`
	Failure      string        `json:"failure,omitempty"`
	Skip         *jsonSkip     `json:"skip,omitempty"`
	CacheStatus  string        `json:"cacheStatus"`
	StartedAt    string        `json:"startedAt"`
	FinishedAt   string        `json:"finishedAt"`
	DurationMS   int64         `json:"durationMs"`
	Findings     []jsonFinding `json:"findings"`
	TracePresent bool          `json:"tracePresent"`
	Trace        *jsonTrace    `json:"trace,omitempty"`
	Cause        string        `json:"cause,omitempty"`
	CauseChain   []string      `json:"causeChain,omitempty"`
}

// jsonSkip is the JSON serialization struct for a recorded skip.
type jsonSkip struct {
	Reason string `json:"reason,omitempty"`
	By     string `json:"by,omitempty"`
	At     string `json:"at,omitempty"`
}

// jsonTrace is the JSON serialization struct for a story's wire trace.
type jsonTrace struct {
	Frames []json.RawMessage `json:"frames"`
}

// jsonFinding is the JSON serialization struct for a diagnostic finding.
type jsonFinding struct {
	Message      string   `json:"message"`
	Severity     string   `json:"severity"`
	Requirements []string `json:"requirements,omitempty"`
}

// Write writes rep to out as JSON with 2-space indentation.
func Write(out io.Writer, rep *model.Report) error {
	data, err := json.MarshalIndent(buildJSONReport(rep), "", "  ")
	if err != nil {
		return fmt.Errorf("report: marshal JSON: %w", err)
	}

	_, err = out.Write(data)
	if err != nil {
		return fmt.Errorf("report: write JSON: %w", err)
	}

	return nil
}

// buildJSONReport converts a model.Report to the jsonReport
// serialization struct.
func buildJSONReport(rep *model.Report) jsonReport {
	return jsonReport{
		SchemaVersion: rep.SchemaVersion,
		OctaneVersion: rep.OctaneVersion,
		RunID:         rep.RunID,
		Suite:         rep.Suite,
		Connection:    rep.Connection,
		Target:        rep.Target,
		Shard:         rep.Shard,
		OCPPVersions:  rep.OCPPVersions,
		StartedAt:     rep.StartedAt.UTC().Format(time.RFC3339),
		FinishedAt:    rep.FinishedAt.UTC().Format(time.RFC3339),
		DurationMS:    rep.Duration().Milliseconds(),
		Summary:       jsonSummary(rep.Summary),
		Score:         buildJSONTotal(rep),
		Scores:        buildJSONScores(rep.Scores),
		Stories:       buildJSONStories(rep.Stories),
	}
}

// buildJSONTotal returns the score of a run, or nil when it has none.
func buildJSONTotal(rep *model.Report) *jsonTotal {
	if len(rep.Scores) == 0 {
		return nil
	}

	return &jsonTotal{FormulaVersion: score.FormulaVersion, Score: rep.Score, Grade: rep.Grade}
}

// buildJSONScores converts the scores of a run to a slice of jsonScore.
func buildJSONScores(src []score.VersionScore) []jsonScore {
	out := make([]jsonScore, len(src))

	for index, one := range src {
		out[index] = jsonScore{
			OCPPVersion:    one.OCPPVersion,
			FormulaVersion: score.FormulaVersion,
			Score:          one.Score,
			Grade:          one.Grade,
			Areas:          len(one.Areas),
			AreasPassed:    one.AreasPassed,
			AreasCouldPass: one.AreasCouldPass,
			Stories:        one.Stories,
			StoriesPassed:  one.StoriesPassed,
			StorySet:       one.StorySet,
		}
	}

	return out
}

// buildJSONStories converts a slice of model.StoryReport to a slice of
// jsonStory.
func buildJSONStories(stories []model.StoryReport) []jsonStory {
	out := make([]jsonStory, len(stories))

	for idx, sr := range stories {
		out[idx] = buildJSONStory(sr)
	}

	return out
}

// buildJSONStory converts a single model.StoryReport to a jsonStory.
func buildJSONStory(src model.StoryReport) jsonStory {
	return jsonStory{
		TestID:       src.TestID,
		Name:         src.Name,
		ScopeKey:     src.ScopeKey,
		OCPPVersion:  src.OCPPVersion,
		SpecRef:      src.SpecRef,
		Category:     src.Category,
		Tags:         src.Tags,
		Status:       src.Status,
		Failure:      src.Failure,
		Skip:         buildJSONSkip(src.Skip),
		CacheStatus:  src.CacheStatus,
		StartedAt:    src.StartedAt.UTC().Format(time.RFC3339),
		FinishedAt:   src.FinishedAt.UTC().Format(time.RFC3339),
		DurationMS:   src.Duration().Milliseconds(),
		Findings:     buildJSONFindings(src.Findings),
		TracePresent: src.Trace != nil,
		Trace:        buildJSONTrace(src.Trace),
		Cause:        src.Cause,
		CauseChain:   src.CauseChain,
	}
}

// buildJSONSkip converts a model.Skip to a jsonSkip, or nil to nil.
func buildJSONSkip(src *model.Skip) *jsonSkip {
	if src == nil {
		return nil
	}

	skip := &jsonSkip{Reason: src.Reason, By: src.By}
	if !src.At.IsZero() {
		skip.At = src.At.UTC().Format(time.RFC3339)
	}

	return skip
}

// buildJSONTrace converts a model.Trace to a jsonTrace, or nil to nil.
func buildJSONTrace(src *model.Trace) *jsonTrace {
	if src == nil {
		return nil
	}

	frames := make([]json.RawMessage, len(src.Frames))
	for index, frame := range src.Frames {
		frames[index] = jsonFrame(frame.Raw)
	}

	return &jsonTrace{Frames: frames}
}

// jsonFrame returns a frame of a trace. Bytes that are no JSON become a JSON
// string: one such frame must not cost the whole report.
func jsonFrame(raw []byte) json.RawMessage {
	if json.Valid(raw) {
		return raw
	}

	text, err := json.Marshal(string(raw))
	if err != nil {
		return json.RawMessage("null")
	}

	return text
}

// buildJSONFindings converts a slice of model.Finding to a slice of
// jsonFinding, the most severe first, then by message.
func buildJSONFindings(src []model.Finding) []jsonFinding {
	out := make([]jsonFinding, len(src))

	for idx, f := range src {
		out[idx] = jsonFinding(f)
	}

	order := []string{model.SeverityError, model.SeverityWarning, model.SeverityInfo}

	slices.SortFunc(out, func(a, b jsonFinding) int {
		return cmp.Or(
			cmp.Compare(slices.Index(order, a.Severity), slices.Index(order, b.Severity)),
			cmp.Compare(a.Message, b.Message),
		)
	})

	return out
}
