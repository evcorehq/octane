// SPDX-License-Identifier: MIT

// from_runner.go implements the projection from runner.RunResult
// to model.Report.

package model

import (
	"cmp"
	"slices"

	"github.com/evcorehq/octane/pkg/internal/redact"
	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/score"
)

// schemaVersion is the integer version of the report schema.
const schemaVersion = 1

// defaultOctaneVersion is used when the caller does not supply a version.
const defaultOctaneVersion = "dev"

// suiteName is the name of the test suite in every report.
const suiteName = "OCTANE Conformance"

// perMille and tenths turn a share into a percentage with one decimal.
const (
	perMille = 1000
	tenths   = 10
)

// Options holds what a report says about a run and [runner.RunResult] does not.
type Options struct {
	// OctaneVersion is the version of OCTANE. Empty means "dev".
	OctaneVersion string

	// Connection is the name of the connection profile. It may be empty.
	Connection string

	// Endpoint is the address of the CSMS. The report holds its scheme and host
	// only, and only when Connection is empty.
	Endpoint string

	// Shard is the part of the stories that the run had, such as "1/4". Empty
	// means all of them.
	Shard string

	// NoTraceOnPass leaves out the trace of the stories that passed.
	NoTraceOnPass bool
}

// FromRunner projects a runner.RunResult into a model.Report.
// Stories are sorted by (TestID, ScopeKey) for byte-deterministic output.
func FromRunner(result *runner.RunResult, options Options) *Report {
	stories := make([]StoryReport, len(result.Stories))
	for index, story := range result.Stories {
		stories[index] = projectStory(story, result.RunID)
		if options.NoTraceOnPass && story.Status == runner.StatusPassed {
			stories[index].Trace = nil
		}
	}

	slices.SortStableFunc(stories, func(a, b StoryReport) int {
		return cmp.Or(cmp.Compare(a.TestID, b.TestID), cmp.Compare(a.ScopeKey, b.ScopeKey))
	})

	rated := rate(stories)

	return &Report{
		SchemaVersion: schemaVersion,
		OctaneVersion: cmp.Or(options.OctaneVersion, defaultOctaneVersion),
		RunID:         result.RunID,
		Suite:         suiteName,
		Connection:    options.Connection,
		Target:        cmp.Or(options.Connection, redact.Endpoint(options.Endpoint)),
		Shard:         options.Shard,
		OCPPVersions:  versionsOf(stories),
		StartedAt:     result.StartedAt,
		FinishedAt:    result.FinishedAt,
		Summary:       summarize(stories),
		Score:         rated.Score,
		Grade:         rated.Grade,
		Scores:        rated.Versions,
		Stories:       stories,
	}
}

// summarize returns the counts of the stories.
func summarize(stories []StoryReport) Summary {
	outcomes, cached := make(map[string]int), make(map[string]int)

	for _, story := range stories {
		outcomes[story.Outcome()]++
		cached[story.CacheStatus]++
	}

	summary := Summary{
		Total:       len(stories),
		Passed:      outcomes[StatusPassed],
		Failed:      outcomes[StatusFailed] + outcomes[OutcomeError],
		Errors:      outcomes[OutcomeError],
		Skipped:     outcomes[StatusSkipped],
		CacheHits:   cached[runner.CacheHitPass.String()],
		CacheMisses: cached[runner.CacheMiss.String()],
	}

	if summary.Total > 0 {
		summary.PassRate = float64(summary.Passed*perMille/summary.Total) / tenths
	}

	return summary
}

// versionsOf returns the OCPP versions of the stories, sorted.
func versionsOf(stories []StoryReport) []string {
	versions := make([]string, 0, len(stories))
	for _, story := range stories {
		if story.OCPPVersion != "" {
			versions = append(versions, story.OCPPVersion)
		}
	}

	slices.Sort(versions)

	return slices.Compact(versions)
}

// rate returns the score of the stories (ADR 0034, ADR 0045). It has no version when
// they give none, for example because no story has a Spec-Ref.
func rate(stories []StoryReport) score.Report {
	if len(stories) == 0 {
		return score.Report{}
	}

	run := make(score.Run, len(stories))
	for index, story := range stories {
		run[index] = score.Result{
			ID:          story.TestID,
			OCPPVersion: story.OCPPVersion,
			SpecRef:     story.SpecRef,
			Outcome:     score.OutcomeOf(story.Status, story.Failure),
			Skipped:     story.Skip != nil,
		}
	}

	catalog, err := runner.Catalog()
	if err != nil {
		return score.Report{}
	}

	report, err := score.Calculate([]score.Run{run}, score.Options{Catalog: catalog})
	if err != nil {
		return score.Report{}
	}

	return report
}

// projectStory converts a single runner.StoryResult to a model.StoryReport.
func projectStory(src runner.StoryResult, runID string) StoryReport {
	story := StoryReport{
		TestID:      src.TestID,
		Name:        src.Name,
		ScopeKey:    src.ScopeKey,
		Scope:       src.ScopeKey,
		OCPPVersion: src.OCPPVersion,
		SpecRef:     src.SpecRef,
		Category:    categoryOf(src),
		Tags:        src.Tags,
		Status:      src.Status.String(),
		Failure:     string(src.Failure),
		Skip:        projectSkip(src.Skip),
		CacheStatus: src.CacheStatus.String(),
		StartedAt:   src.StartedAt,
		FinishedAt:  src.FinishedAt,
		Findings:    projectFindings(src.Findings),
		Cause:       src.Cause,
		CauseChain:  src.CauseChain,
		Trace:       projectTrace(src.Trace),
	}

	// The id of the run differs in every run, so it cannot name a scope.
	if runID != "" && src.ScopeKey == runID {
		story.Scope = ScopeRun
	}

	if len(story.CauseChain) == 0 && story.Cause != "" {
		story.CauseChain = []string{story.Cause}
	}

	return story
}

// categoryOf returns the category of a story.
func categoryOf(src runner.StoryResult) string {
	if src.SpecRef == "" {
		return CategoryHelper
	}

	return cmp.Or(score.AreaName(src.OCPPVersion, src.SpecRef), CategoryOther)
}

// projectSkip converts a *runner.Skip to a *Skip, or nil to nil. A person wrote
// its text, so it is scrubbed like a finding.
func projectSkip(src *runner.Skip) *Skip {
	if src == nil {
		return nil
	}

	return &Skip{Reason: redact.Text(src.Reason), By: src.By, At: src.At}
}

// projectFindings converts a slice of runner.Finding to a slice of
// model.Finding. Each finding message is scrubbed for JWT patterns and
// other credential-bearing strings before inclusion in the report.
func projectFindings(src []runner.Finding) []Finding {
	if len(src) == 0 {
		return nil
	}

	out := make([]Finding, len(src))

	for idx, f := range src {
		out[idx] = Finding{
			Message:      redact.Text(f.Message),
			Severity:     f.Severity,
			Requirements: f.Requirements,
		}
	}

	return out
}

// projectTrace converts a *runner.Trace to a *model.Trace. Returns nil when
// src is nil. Each raw OCPP-J frame is passed through the frame redactor
// before inclusion in the report.
func projectTrace(src *runner.Trace) *Trace {
	if src == nil {
		return nil
	}

	frames := make([]Frame, len(src.Frames))

	for idx, raw := range src.Frames {
		frames[idx] = Frame{Raw: redact.Frame(raw)}
	}

	return &Trace{Frames: frames}
}
