// SPDX-License-Identifier: MIT

package tui

import (
	"context"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/evcorehq/octane/pkg/runner"
)

// maxBatch is the number of events that one update takes at most, so the
// screen stays alive while many arrive.
const maxBatch = 256

// session is a run that the interface started.
type session struct {
	stop   context.CancelFunc
	events chan runner.Event
	// left is closed when nobody reads the events any more.
	left chan struct{}
	// report and err are set before events is closed.
	report string
	err    error
}

// summary is what the Run pane shows: the last run, or a report.
type summary struct {
	request Request
	// ids are the stories of the run, with the prerequisites.
	ids               []string
	started, finished time.Time
	report            string
	isEarlier         bool
	isStopping        bool
}

// eventsMsg brings events of a run.
type eventsMsg struct {
	from   *session
	events []runner.Event
}

// endMsg tells that a run ended.
type endMsg struct{ from *session }

// start runs the stories of a request.
func (m *Model) start(request Request) tea.Cmd {
	switch {
	case m.session != nil:
		m.warn("a run goes on: press s to stop it")

		return nil
	case m.cfg.Endpoint == "":
		m.warn("nothing can run: start octane tui with --csms-endpoint")

		return nil
	}

	request.Skips = m.skips
	ctx, stop := context.WithCancel(m.ctx)
	made := &session{
		stop:   stop,
		events: make(chan runner.Event, maxBatch),
		left:   make(chan struct{}),
	}
	m.session = made
	m.last = summary{request: request, started: m.now()}
	m.notice = notice{}
	m.isFollowing = true
	m.isReading = false

	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		go func() {
			defer close(made.events)

			made.report, made.err = m.cfg.Run(ctx, request, made.observe)
		}()

		return made.next()
	})
}

// observe passes an event on, unless nobody reads them any more.
func (s *session) observe(event runner.Event) {
	select {
	case s.events <- event:
	case <-s.left:
	}
}

// next waits for the next event, and takes those that are already there with
// it.
//
//nolint:ireturn // tea.Cmd asks for this signature
func (s *session) next() tea.Msg {
	var batch []runner.Event

	for event := range s.events {
		batch = append(batch, event)
		if len(s.events) == none || len(batch) == maxBatch {
			return eventsMsg{from: s, events: batch}
		}
	}

	return endMsg{from: s}
}

// close stops the run and waits for its end.
func (m *Model) close() {
	if m.session == nil {
		return
	}

	m.session.stop()
	close(m.session.left)

	for range m.session.events {
		continue // the run goes on until its Teardown ended
	}
}

// receive takes the events of the run.
func (m *Model) receive(msg eventsMsg) tea.Cmd {
	for _, event := range msg.events {
		m.takeEvent(event)
	}

	return msg.from.next
}

// takeEvent adds one event to what the screen shows.
func (m *Model) takeEvent(event runner.Event) {
	if event.Kind == runner.EventRunStarted {
		for _, story := range event.Planned {
			if _, known := m.stories[story.TestID]; known && !slices.Contains(m.last.ids, story.TestID) {
				m.last.ids = append(m.last.ids, story.TestID)
			}

			m.records[story.TestID] = newRecord()
		}
	}

	one := m.records[event.Story.TestID]
	if one == nil {
		return
	}

	one.take(event)

	if event.Kind == runner.EventStoryStarted && m.isFollowing {
		m.follow(event.Story.TestID)
	}
}

// endRun takes the end of the run.
func (m *Model) endRun(msg endMsg) tea.Cmd {
	msg.from.stop()

	m.session = nil
	m.last.finished = m.now()
	m.last.isStopping = false
	m.last.report = msg.from.report

	// A run that could not go on leaves stories without a result.
	for id, one := range m.records {
		if one.state == stateWaiting || one.state == stateRunning {
			delete(m.records, id)
		}
	}

	if m.isQuitting {
		return tea.Quit
	}

	if msg.from.err != nil {
		m.warn(oneLine(msg.from.err.Error()))
	} else {
		m.notice = notice{text: "the run ended"}
	}

	return nil
}

// stop stops the run. The story that runs still does its Teardown.
func (m *Model) stop() tea.Cmd {
	if m.session != nil {
		m.session.stop()
		m.last.isStopping = true
	}

	return nil
}

// quit ends the program. A run is stopped first, after a question.
func (m *Model) quit() tea.Cmd {
	if m.session == nil {
		return tea.Quit
	}

	m.ask("Stop the run and quit?", m.stopAndQuit)

	return nil
}

// stopAndQuit stops the run, and ends the program when it ended.
func (m *Model) stopAndQuit() tea.Cmd {
	if m.session == nil {
		return tea.Quit
	}

	m.isQuitting = true

	return m.stop()
}

// interrupt takes ctrl+c: the first one stops a run in order, and the second
// one quits at once.
func (m *Model) interrupt() tea.Cmd {
	if m.isQuitting {
		return tea.Quit
	}

	return m.stopAndQuit()
}
