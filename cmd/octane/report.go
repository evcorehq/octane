// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/evcorehq/octane/cmd/octane/internal/tui"
	"github.com/evcorehq/octane/pkg/runner"
)

// reportT is an octane.json, as the commands read it.
type reportT struct {
	Schema     int             `json:"schemaVersion"`
	RunID      string          `json:"runId"`
	Connection string          `json:"connection"`
	StartedAt  time.Time       `json:"startedAt"`
	FinishedAt time.Time       `json:"finishedAt"`
	Stories    []reportedStory `json:"stories"`
}

// reportedStory is one story of a report.
type reportedStory struct {
	TestID      string            `json:"testId"`
	OCPPVersion string            `json:"ocppVersion"`
	SpecRef     string            `json:"specRef"`
	Status      string            `json:"status"`
	Failure     string            `json:"failure"`
	Skip        *reportedSkip     `json:"skip"`
	CacheStatus string            `json:"cacheStatus"`
	StartedAt   time.Time         `json:"startedAt"`
	DurationMS  int64             `json:"durationMs"`
	Findings    []progressFinding `json:"findings"`
	Trace       reportedTrace     `json:"trace"`
	Cause       string            `json:"cause"`
}

// reportedSkip is the decision not to run a story.
type reportedSkip struct {
	Reason string    `json:"reason"`
	By     string    `json:"by"`
	At     time.Time `json:"at"`
}

// reportedTrace holds the OCPP messages of a story.
type reportedTrace struct {
	Frames []json.RawMessage `json:"frames"`
}

// parseReport reads the octane.json that path stands for, as [reportFile]
// says.
func parseReport(path string) (reportT, error) {
	data, err := readReport(path)
	if err != nil {
		return reportT{}, err
	}

	var report reportT

	err = json.Unmarshal(data, &report)
	if err != nil {
		return reportT{}, fmt.Errorf("read report %s: %w", path, err)
	}

	return report, nil
}

// loadReport returns a report as the TUI shows it.
func loadReport(path string) (tui.Report, error) {
	parsed, err := parseReport(path)
	if err != nil {
		return tui.Report{}, err
	}

	report := tui.Report{
		Path:       path,
		StartedAt:  parsed.StartedAt,
		FinishedAt: parsed.FinishedAt,
		Stories:    make([]runner.StoryResult, len(parsed.Stories)),
	}
	for index, story := range parsed.Stories {
		report.Stories[index] = story.result()
	}

	return report, nil
}

// result returns the story as the runner gave it.
func (s reportedStory) result() runner.StoryResult {
	result := runner.StoryResult{
		TestID:      s.TestID,
		OCPPVersion: s.OCPPVersion,
		SpecRef:     s.SpecRef,
		Status:      labelled(s.Status, runner.StatusPassed, runner.StatusFailed, runner.StatusSkipped),
		Failure:     runner.Failure(s.Failure),
		Skip:        (*runner.Skip)(s.Skip),
		CacheStatus: labelled(s.CacheStatus,
			runner.CacheHitPass, runner.CacheHitSkip, runner.CacheMiss, runner.CacheBypassed),
		StartedAt:  s.StartedAt,
		FinishedAt: s.StartedAt.Add(time.Duration(s.DurationMS) * time.Millisecond),
		Cause:      s.Cause,
	}

	for _, finding := range s.Findings {
		result.Findings = append(result.Findings, runner.Finding(finding))
	}

	if len(s.Trace.Frames) > 0 {
		result.Trace = &runner.Trace{Frames: make([][]byte, len(s.Trace.Frames))}
		for index, frame := range s.Trace.Frames {
			result.Trace.Frames[index] = frame
		}
	}

	return result
}

// labelled returns the value whose name is label, or the zero value.
func labelled[T fmt.Stringer](label string, values ...T) T {
	for _, value := range values {
		if value.String() == label {
			return value
		}
	}

	var zero T

	return zero
}
