// SPDX-License-Identifier: MIT

package runner

import (
	"sync"
	"time"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/internal/redact"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// EventKind says what an [Event] reports.
type EventKind string

// The kinds of events, in the order in which a run gives them.
const (
	// EventRunStarted is the first event. Planned holds the stories.
	EventRunStarted EventKind = "run-started"

	// EventStoryStarted says that a story starts. A story that the cache
	// answers, or that is skipped because of another one, never starts.
	EventStoryStarted EventKind = "story-started"

	// EventStepStarted says that a step starts. Step holds it.
	EventStepStarted EventKind = "step-started"

	// EventMessage reports an OCPP message. Message holds it.
	EventMessage EventKind = "message"

	// EventStepFinished says how a step ended. Step holds it.
	EventStepFinished EventKind = "step-finished"

	// EventStoryFinished gives the result of a story, also of one that did
	// not start. Result holds it.
	EventStoryFinished EventKind = "story-finished"

	// EventRunFinished is the last event. Summary holds the counts.
	EventRunFinished EventKind = "run-finished"
)

// Event is one thing that happened in a run (ADR 0033). Its text holds no
// password and no token, as the report.
type Event struct {
	// Kind says what happened, and which fields are set.
	Kind EventKind

	// Time is when it happened.
	Time time.Time

	// RunID is the id of the run.
	RunID string

	// Story is the story of the event. It is empty for an event of the run.
	Story PlannedStory

	// Planned holds the stories of the run, in the order in which they start
	// when nothing runs in parallel.
	Planned []PlannedStory

	// Step is the step of the event, or nil.
	Step *StepEvent

	// Message is the OCPP message of the event, or nil.
	Message *MessageEvent

	// Result is the result of the story, or nil.
	Result *StoryResult

	// Summary holds the counts of the run, or nil.
	Summary *Summary
}

// PlannedStory names a story in one scope.
type PlannedStory struct {
	// TestID is the id of the story.
	TestID string

	// ScopeKey is the scope, as in [StoryResult].
	ScopeKey string

	// OCPPVersion is the version that the story runs in.
	OCPPVersion string
}

// StepEvent is a step of a story that starts or ended.
type StepEvent struct {
	// Kind is the keyword: Given, When, Then, And or But.
	Kind string

	// Text is the text of the step, with its parameters filled in.
	Text string

	// Section is Background, Setup, Teardown, or the name of the scenario.
	Section string

	// Prerequisite is the id of the prerequisite that the step belongs to.
	// It is empty for a step of the story itself.
	Prerequisite string

	// Status is how the step ended. A step that cannot run against this CSMS
	// is skipped. It is zero for a step that starts.
	Status Status

	// Error says why the step did not pass.
	Error string

	// Requirements names the requirements that the CSMS broke, when the step
	// failed because of the CSMS.
	Requirements []string
}

// MessageEvent is an OCPP message that a station sent or received.
type MessageEvent struct {
	// Station is the handle of the station, such as "CP01".
	Station string

	// IsReceived is true for a message from the CSMS, and false for a message
	// from the station.
	IsReceived bool

	// Text is the message as JSON.
	Text []byte
}

// emitter gives the events of a run to its observer, one at a time.
type emitter struct {
	mu      sync.Mutex
	observe func(Event)
	clk     clock.Clock
	runID   string
}

// emit gives event to the observer, when there is one.
func (e *emitter) emit(event Event) {
	if e.observe == nil {
		return
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	event.Time = e.clk.Now()
	event.RunID = e.runID
	e.observe(event)
}

// storyEvents gives the events of one story. A nil *storyEvents gives none.
type storyEvents struct {
	emitter *emitter
	story   PlannedStory
	hide    redactor
}

// step reports a step. status is zero when it starts.
func (s *storyEvents) step(place stepPlace, step ast.Step, text string, status Status, err error, broken []string) {
	if s == nil {
		return
	}

	event := Event{
		Kind:  EventStepStarted,
		Story: s.story,
		Step: &StepEvent{
			Kind:         step.Kind.String(),
			Text:         s.clean(text),
			Section:      place.section,
			Prerequisite: place.prerequisite,
			Status:       status,
			Requirements: broken,
		},
	}

	if status != 0 {
		event.Kind = EventStepFinished
	}

	if err != nil {
		event.Step.Error = s.clean(err.Error())
	}

	s.emitter.emit(event)
}

// clean returns text without passwords and tokens.
func (s *storyEvents) clean(text string) string {
	return redact.FindingMessage(string(s.hide.text([]byte(text))))
}

// message reports an OCPP message. The caller has hidden the passwords.
func (s *storyEvents) message(station string, isReceived bool, text []byte) {
	if s == nil {
		return
	}

	s.emitter.emit(Event{
		Kind:    EventMessage,
		Story:   s.story,
		Message: &MessageEvent{Station: station, IsReceived: isReceived, Text: redact.Frame(text)},
	})
}
