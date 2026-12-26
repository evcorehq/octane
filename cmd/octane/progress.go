// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/runner"
)

// durationStep is the smallest part of a duration in text progress.
const durationStep = 10 * time.Millisecond

// progressEvent is one line of "octane run --progress json".
type progressEvent struct {
	Event       string           `json:"event"`
	Time        time.Time        `json:"time"`
	RunID       string           `json:"runId"`
	Stories     []progressStory  `json:"stories,omitempty"`
	TestID      string           `json:"testId,omitempty"`
	ScopeKey    string           `json:"scopeKey,omitempty"`
	OCPPVersion string           `json:"ocppVersion,omitempty"`
	Step        *progressStep    `json:"step,omitempty"`
	Message     *progressMessage `json:"message,omitempty"`
	Result      *progressResult  `json:"result,omitempty"`
	Summary     *progressSummary `json:"summary,omitempty"`
	ReportDir   string           `json:"reportDir,omitempty"`
}

// progressStory names a story of the run.
type progressStory struct {
	TestID      string `json:"testId"`
	ScopeKey    string `json:"scopeKey,omitempty"`
	OCPPVersion string `json:"ocppVersion"`
}

// progressStep is a step that starts or ended.
type progressStep struct {
	Kind         string   `json:"kind"`
	Text         string   `json:"text"`
	Section      string   `json:"section"`
	Prerequisite string   `json:"prerequisite,omitempty"`
	Status       string   `json:"status,omitempty"`
	Error        string   `json:"error,omitempty"`
	Requirements []string `json:"requirements,omitempty"`
}

// progressMessage is an OCPP message.
type progressMessage struct {
	Station   string `json:"station"`
	Direction string `json:"direction"`
	Text      string `json:"text"`
}

// progressResult is how a story ended.
type progressResult struct {
	Status      string            `json:"status"`
	Failure     string            `json:"failure,omitempty"`
	CacheStatus string            `json:"cacheStatus"`
	DurationMS  int64             `json:"durationMs"`
	Cause       string            `json:"cause,omitempty"`
	Findings    []progressFinding `json:"findings,omitempty"`
}

// progressFinding is a finding of a story.
type progressFinding struct {
	Message      string   `json:"message"`
	Severity     string   `json:"severity"`
	Requirements []string `json:"requirements,omitempty"`
}

// progressSummary holds the counts of a run.
type progressSummary struct {
	Total     int `json:"total"`
	Passed    int `json:"passed"`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped"`
	CacheHits int `json:"cacheHits"`
}

// newProgress returns the observer for the value of --progress, or nil when
// it is empty. It exits with a configuration error for another value.
func newProgress(out io.Writer, format string) func(runner.Event) {
	switch format {
	case emptyFlagValue:
		return nil
	case formatText:
		return (&textProgress{out: out}).observe
	case formatJSON:
		return func(event runner.Event) { writeProgressEvent(out, describeEvent(event)) }
	default:
		dieErrf(exitcode.ConfigError, "octane: --progress: got %q, want %q or %q\n",
			format, formatText, formatJSON)

		return nil
	}
}

// textProgress prints a line for each story that ends.
type textProgress struct {
	out   io.Writer
	done  int
	total int
}

// observe prints event when it ends a story.
func (p *textProgress) observe(event runner.Event) {
	if event.Kind == runner.EventRunStarted {
		p.total = len(event.Planned)
	}

	if event.Kind != runner.EventStoryFinished {
		return
	}

	p.done++
	result := event.Result

	_, _ = lipgloss.Fprintf(p.out, "[%d/%d] %s %s (OCPP %s, %s)\n",
		p.done, p.total,
		statusStyle(result.Status).Render(fmt.Sprintf("%-7s", result.Status)),
		event.Story.TestID, event.Story.OCPPVersion, howLong(result))

	if result.Status == runner.StatusPassed {
		return
	}

	for _, finding := range result.Findings {
		if finding.Severity != "info" {
			_, _ = lipgloss.Fprintf(p.out, "        %s\n", finding.Message)
		}
	}
}

// statusStyle returns the colour of a status.
func statusStyle(status runner.Status) lipgloss.Style {
	style := lipgloss.NewStyle()

	switch status {
	case runner.StatusPassed:
		return style.Foreground(lipgloss.Green)
	case runner.StatusFailed:
		return style.Foreground(lipgloss.Red)
	case runner.StatusSkipped:
		return style.Foreground(lipgloss.Yellow)
	default:
		return style
	}
}

// howLong returns how long a story took, or that it came from the cache.
func howLong(result *runner.StoryResult) string {
	if result.CacheStatus == runner.CacheHitPass || result.CacheStatus == runner.CacheHitSkip {
		return "cached"
	}

	return result.FinishedAt.Sub(result.StartedAt).Round(durationStep).String()
}

// writeProgressEvent writes event to out as one line of JSON.
func writeProgressEvent(out io.Writer, event progressEvent) {
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)

	_ = encoder.Encode(event) // the result of the run does not depend on it
}

// describeEvent returns event as --progress json prints it.
func describeEvent(event runner.Event) progressEvent {
	described := progressEvent{
		Event:       string(event.Kind),
		Time:        event.Time,
		RunID:       event.RunID,
		TestID:      event.Story.TestID,
		ScopeKey:    event.Story.ScopeKey,
		OCPPVersion: event.Story.OCPPVersion,
		Result:      describeResult(event.Result),
	}

	for _, story := range event.Planned {
		described.Stories = append(described.Stories, progressStory(story))
	}

	if event.Step != nil {
		described.Step = describeStep(event.Step)
	}

	if event.Message != nil {
		direction := "sent"
		if event.Message.IsReceived {
			direction = "received"
		}

		described.Message = &progressMessage{
			Station:   event.Message.Station,
			Direction: direction,
			Text:      string(event.Message.Text),
		}
	}

	if event.Summary != nil {
		summary := progressSummary(*event.Summary)
		described.Summary = &summary
	}

	return described
}

// describeStep returns a step as --progress json prints it.
func describeStep(step *runner.StepEvent) *progressStep {
	described := &progressStep{
		Kind:         step.Kind,
		Text:         step.Text,
		Section:      step.Section,
		Prerequisite: step.Prerequisite,
		Error:        step.Error,
		Requirements: step.Requirements,
	}

	if step.Status != 0 {
		described.Status = step.Status.String()
	}

	return described
}

// describeResult returns a result as --progress json prints it.
func describeResult(result *runner.StoryResult) *progressResult {
	if result == nil {
		return nil
	}

	described := &progressResult{
		Status:      result.Status.String(),
		Failure:     string(result.Failure),
		CacheStatus: result.CacheStatus.String(),
		DurationMS:  result.FinishedAt.Sub(result.StartedAt).Milliseconds(),
		Cause:       result.Cause,
	}

	for _, finding := range result.Findings {
		described.Findings = append(described.Findings, progressFinding(finding))
	}

	return described
}
