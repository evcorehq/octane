// SPDX-License-Identifier: MIT

package tui

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// record is what the interface knows about the last run of a story. A story
// that runs in more than one scope has one record, with the worst result.
type record struct {
	state state
	// worst is the worst result of the scopes that ended.
	worst             state
	started, finished time.Time
	isCached          bool
	// fromReport tells that the result comes from a report, which has no
	// steps.
	fromReport bool
	// isSkip tells that a recorded skip kept the story from running.
	isSkip   bool
	cause    string
	findings []runner.Finding
	steps    []runner.StepEvent
	messages []message
	names    names
}

// newRecord returns the record of a story that waits.
func newRecord() *record {
	return &record{state: stateWaiting, names: names{}}
}

// stateOf returns the state for the result of a story.
func stateOf(status runner.Status) state {
	switch status {
	case runner.StatusPassed:
		return statePassed
	case runner.StatusFailed:
		return stateFailed
	case runner.StatusSkipped:
		return stateSkipped
	default:
		return stateNew
	}
}

// take adds the event of a story.
func (r *record) take(event runner.Event) {
	switch event.Kind { //nolint:exhaustive // the others need nothing
	case runner.EventStoryStarted:
		if r.started.IsZero() {
			r.started = event.Time
		}

		if r.state != stateFailed {
			r.state = stateRunning
		}
	case runner.EventStepStarted:
		r.steps = append(r.steps, *event.Step)
	case runner.EventStepFinished:
		r.endStep(*event.Step)
	case runner.EventMessage:
		from := source{
			at: event.Time, station: event.Message.Station, isReceived: event.Message.IsReceived, isLive: true,
		}
		r.messages = append(r.messages, newMessage(event.Message.Text, event.Story.OCPPVersion, from, r.names))
	case runner.EventStoryFinished:
		r.end(event.Result)
	default:
	}
}

// endStep replaces the step that started last.
func (r *record) endStep(step runner.StepEvent) {
	if last := len(r.steps) - 1; last >= none {
		r.steps[last] = step
	}
}

// end adds the result of the story.
func (r *record) end(result *runner.StoryResult) {
	if got := stateOf(result.Status); r.worst != stateFailed && (r.worst != stateSkipped || got == stateFailed) {
		r.worst = got
	}

	r.state = r.worst

	if r.started.IsZero() {
		r.started = result.StartedAt
	}

	r.finished = result.FinishedAt
	r.isCached = result.CacheStatus == runner.CacheHitPass || result.CacheStatus == runner.CacheHitSkip
	r.cause = cmp.Or(r.cause, result.Cause)
	r.isSkip = result.Failure == runner.FailureSkip && result.Status == runner.StatusFailed
	r.findings = append(r.findings, result.Findings...)
}

// fromResult returns the record of a story of a report.
func fromResult(result *runner.StoryResult) *record {
	made := newRecord()
	made.fromReport = true
	made.addReported(result)

	return made
}

// addReported adds the result of the story in one scope, with its messages.
func (r *record) addReported(result *runner.StoryResult) {
	r.end(result)

	if result.Trace == nil {
		return
	}

	for _, frame := range result.Trace.Frames {
		r.messages = append(r.messages, newMessage(frame, result.OCPPVersion, source{}, r.names))
	}
}

// took returns how long the story ran, until now when it still runs.
func (r *record) took(now time.Time) time.Duration {
	if r.state == stateRunning {
		return now.Sub(r.started)
	}

	return r.finished.Sub(r.started)
}

// reason says in one line why the story did not pass.
func (r *record) reason() string {
	if r.cause != "" && r.state == stateSkipped {
		return "needs " + r.cause + ", which did not pass"
	}

	// The warning says why a story was skipped. An error of such a story comes
	// from its Teardown.
	severities := []string{severityError, severityWarning}
	if r.state == stateSkipped {
		slices.Reverse(severities)
	}

	for _, severity := range severities {
		for _, finding := range r.findings {
			if finding.Severity == severity {
				return oneLine(withoutStep(finding.Message))
			}
		}
	}

	return ""
}

// The severities of a finding.
const (
	severityError   = "error"
	severityWarning = "warning"
)

// stepPrefix starts the finding of a step. The name of the step follows.
const stepPrefix = `step "`

// withoutStep returns the message of a finding without the name of its step.
func withoutStep(message string) string {
	if !strings.HasPrefix(message, stepPrefix) {
		return message
	}

	_, reason, found := strings.Cut(message, `": `)
	if !found {
		return message
	}

	return reason
}

// notes returns the findings that no step shows.
func (r *record) notes() []runner.Finding {
	return slices.DeleteFunc(slices.Clone(r.findings), func(one runner.Finding) bool {
		return len(r.steps) > none && strings.HasPrefix(one.Message, stepPrefix)
	})
}

// Names of the sections of a story, as the events give them.
const (
	sectionBackground = "Background"
	sectionSetup      = "Setup"
	sectionTeardown   = "Teardown"
)

// planned returns the steps that a story declares, in the order in which they
// run.
func planned(story *ast.Story) []runner.StepEvent {
	var steps []runner.StepEvent

	add := func(section string, declared []ast.Step) {
		for _, one := range declared {
			steps = append(steps, runner.StepEvent{Kind: one.Kind.String(), Text: one.Text, Section: section})
		}
	}

	add(sectionBackground, story.Background)
	add(sectionSetup, story.Setup)

	for _, scenario := range story.Scenarios {
		add(scenario.Name, scenario.Steps)
	}

	add(sectionTeardown, story.Teardown)

	return steps
}

// ahead returns the declared steps that did not start yet, or nothing once the
// Teardown started: it also runs after a story that stopped early.
func (r *record) ahead(declared []runner.StepEvent) []runner.StepEvent {
	own := none

	for _, step := range r.steps {
		if step.Prerequisite != "" {
			continue
		}

		if step.Section == sectionTeardown {
			return nil
		}

		own++
	}

	return declared[min(own, len(declared)):]
}
