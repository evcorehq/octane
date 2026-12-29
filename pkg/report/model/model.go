// SPDX-License-Identifier: MIT

// Package model defines the in-memory representation of an OCTANE run result.
// Every report format is written from a [Report] and nothing else, so the formats
// always agree (ADR 0043). [FromRunner] makes it from a [runner.RunResult], and
// hides the credentials. It is read-only after that.
package model

import (
	"cmp"
	"slices"
	"time"

	"github.com/evcorehq/octane/pkg/score"
)

// The statuses of a story.
const (
	StatusPassed  = "passed"
	StatusFailed  = "failed"
	StatusSkipped = "skipped"
)

// OutcomeError is the outcome of a story that failed because of the test setup.
// See [StoryReport.Outcome].
const OutcomeError = "error"

// The severities of a finding.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
	SeverityInfo    = "info"
)

// The categories of a story whose Spec-Ref names no area of the specification.
const (
	// CategoryHelper is that of a story without a Spec-Ref.
	CategoryHelper = "Helper"

	// CategoryOther is that of a Spec-Ref that OCTANE does not know.
	CategoryOther = "Other"
)

// ScopeRun is the scope of a story that runs once in each run.
const ScopeRun = "run"

// failureSetup is the failure of a story whose test setup is wrong (ADR 0034).
const failureSetup = "setup"

// Report is the top-level in-memory representation of an OCTANE run
// result. Every emitter operates on this struct.
type Report struct {
	// SchemaVersion is the integer version of the report schema. The
	// current version is 1.
	SchemaVersion int

	// OctaneVersion is the version string of the OCTANE binary that
	// produced the report. Defaults to "dev" when not set.
	OctaneVersion string

	// RunID is the unique identifier of this run.
	RunID string

	// Suite is the name of the test suite.
	Suite string

	// Connection is the name of the connection profile of the run. Empty
	// without one.
	Connection string

	// Target names the CSMS: the connection profile or, without one, the
	// scheme and the host of its address. It may be empty.
	Target string

	// Shard is the part of the stories that the run had, such as "1/4". Empty
	// for all stories.
	Shard string

	// OCPPVersions holds the OCPP versions of the stories, sorted.
	OCPPVersions []string

	// StartedAt is the wall-clock time when the run began.
	StartedAt time.Time

	// FinishedAt is the wall-clock time when the run completed.
	FinishedAt time.Time

	// Summary holds the counts of the run.
	Summary Summary

	// Score is the score of this run alone, from 0 to 1000 over all OCPP versions
	// (ADR 0045), and Grade its grade. Grade is empty when no story counts.
	Score int
	Grade string

	// Scores holds the part of each OCPP version that this run has. It is empty
	// when no story counts for a score.
	Scores []score.VersionScore

	// Stories holds the per-story reports sorted by (TestID, ScopeKey)
	// for byte-deterministic output.
	Stories []StoryReport
}

// Duration returns how long the run took.
func (r *Report) Duration() time.Duration {
	return max(r.FinishedAt.Sub(r.StartedAt), 0)
}

// Group holds the stories of one category in one OCPP version.
type Group struct {
	OCPPVersion string
	Category    string
	Summary     Summary
	Stories     []StoryReport
}

// Groups returns the stories for each OCPP version and category, sorted.
func (r *Report) Groups() []Group {
	type key struct{ version, category string }

	stories := make(map[key][]StoryReport)

	for _, story := range r.Stories {
		one := key{story.OCPPVersion, story.Category}
		stories[one] = append(stories[one], story)
	}

	groups := make([]Group, 0, len(stories))

	for one, members := range stories {
		groups = append(groups, Group{
			OCPPVersion: one.version, Category: one.category, Summary: summarize(members), Stories: members,
		})
	}

	slices.SortFunc(groups, func(a, b Group) int {
		return cmp.Or(cmp.Compare(a.OCPPVersion, b.OCPPVersion), cmp.Compare(a.Category, b.Category))
	})

	return groups
}

// Summary holds the aggregate counts for a completed run.
type Summary struct {
	// Total is the number of stories in the resolved dependency graph.
	Total int

	// Passed is the number of stories that passed.
	Passed int

	// Failed is the number of stories that failed, Errors included.
	Failed int

	// Errors is the number of failed stories whose test setup is wrong. They
	// say nothing about the CSMS.
	Errors int

	// Skipped is the number of stories that were skipped.
	Skipped int

	// CacheHits is the number of stories served from the cache.
	CacheHits int

	// CacheMisses is the number of stories that the cache did not hold.
	CacheMisses int

	// PassRate is the percentage of all stories that passed, rounded down to
	// one decimal. Only a run in which every story passed has 100.
	PassRate float64
}

// Failures returns the number of stories that failed for another reason than the
// test setup.
func (s Summary) Failures() int {
	return s.Failed - s.Errors
}

// StoryReport captures the report data for a single story execution.
type StoryReport struct {
	// TestID is the stable snake_case identifier of the story.
	TestID string

	// Name is the name of the story for people.
	Name string

	// ScopeKey identifies the execution scope instance.
	ScopeKey string

	// Scope is ScopeKey in a form that is the same in every run: the handle of
	// the station, [ScopeRun], or nothing for the global scope.
	Scope string

	// OCPPVersion is the OCPP version declared by the story.
	OCPPVersion string

	// SpecRef is the Spec-Ref of the story. Empty for a helper.
	SpecRef string

	// Category is the area of the specification that the story belongs to,
	// such as "Smart charging". It is never empty.
	Category string

	// Tags holds the tags of the story.
	Tags []string

	// Status is the execution outcome: "passed", "failed", or "skipped".
	Status string

	// Failure says why the story failed, or why a failure kept it from
	// running: "wire", "setup" (ADR 0034) or "skip" (ADR 0038). Empty
	// otherwise.
	Failure string

	// Skip is the decision not to run the story, or nil (ADR 0038).
	Skip *Skip

	// CacheStatus describes cache participation: "hit-pass", "miss", or
	// "bypassed".
	CacheStatus string

	// StartedAt is the wall-clock time when execution began.
	StartedAt time.Time

	// FinishedAt is the wall-clock time when execution completed.
	FinishedAt time.Time

	// Findings holds the diagnostic messages produced during execution.
	Findings []Finding

	// Trace holds the captured wire-level I/O. Nil when not present.
	Trace *Trace

	// Cause names the prerequisite whose failure triggered this story's
	// skip. Empty when Status is not "skipped".
	Cause string

	// CauseChain is the transitive chain of prerequisite failures. Empty
	// when Status is not "skipped".
	CauseChain []string
}

// Label returns the id of the story with its scope, such as "boot (CP01)". It
// names the story in one OCPP version, and is the same in every run and in every
// shard.
func (s StoryReport) Label() string {
	if s.Scope == "" {
		return s.TestID
	}

	return s.TestID + " (" + s.Scope + ")"
}

// Duration returns how long the story took.
func (s StoryReport) Duration() time.Duration {
	return max(s.FinishedAt.Sub(s.StartedAt), 0)
}

// Outcome returns the status of the story, or [OutcomeError] when it failed
// because the test setup is wrong.
func (s StoryReport) Outcome() string {
	if s.Status == StatusFailed && s.Failure == failureSetup {
		return OutcomeError
	}

	return s.Status
}

// Reason returns the message of the first finding that says why the story did not
// pass. It is empty for a story that passed.
func (s StoryReport) Reason() string {
	if s.Status == StatusPassed {
		return ""
	}

	severities := []string{SeverityError, SeverityWarning, SeverityInfo}
	if s.Status == StatusSkipped {
		// An error is then one of the Teardown, which runs for a skipped story too.
		severities = []string{SeverityWarning, SeverityError, SeverityInfo}
	}

	for _, severity := range severities {
		for _, finding := range s.Findings {
			if finding.Severity == severity {
				return finding.Message
			}
		}
	}

	return ""
}

// Requirements returns the requirements that the CSMS broke in this story (ADR
// 0042), each one once.
func (s StoryReport) Requirements() []string {
	var names []string

	for _, finding := range s.Findings {
		for _, name := range finding.Requirements {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}

	return names
}

// Skip is the decision of a person not to run a story.
type Skip struct {
	// Reason says why, and By who decided. Both may be empty.
	Reason, By string

	// At is when they decided. It may be zero.
	At time.Time
}

// Finding is a single diagnostic message produced during story execution.
type Finding struct {
	// Message is the human-readable diagnostic text.
	Message string

	// Severity classifies the finding (e.g. "error", "warning", "info").
	Severity string

	// Requirements names the requirements that the CSMS broke (ADR 0042).
	Requirements []string
}

// Trace holds the raw wire-level I/O captured during a story's execution.
type Trace struct {
	// Frames contains the ordered sequence of OCPP-J frames exchanged
	// during execution.
	Frames []Frame
}
