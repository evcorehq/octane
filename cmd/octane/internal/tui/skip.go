// SPDX-License-Identifier: MIT

package tui

import (
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/evcorehq/octane/pkg/runner"
)

// toggleSkip opens the field for the reason to skip the chosen stories. When
// all of them have a skip, it takes the skips away.
func (m *Model) toggleSkip() tea.Cmd {
	if m.selected == "" && len(m.marked) == none {
		m.warn("no story is selected")

		return nil
	}

	ids := m.chosenIDs()
	if !slices.ContainsFunc(ids, func(id string) bool { return !m.isSkip(id) }) {
		m.execute(ids)

		return nil
	}

	m.skipping = ids
	m.reason.Reset()

	return m.reason.Focus()
}

// pressReason takes a key of the field for the reason.
func (m *Model) pressReason(msg tea.KeyPressMsg) tea.Cmd {
	var cmd tea.Cmd

	switch msg.String() {
	case escape:
		m.reason.Blur()
	case enter:
		m.reason.Blur()
		m.skip(m.skipping, oneLine(m.reason.Value()))
	default:
		m.reason, cmd = m.reason.Update(msg)
	}

	return cmd
}

// skip records that stories are not to run.
func (m *Model) skip(ids []string, reason string) {
	skips, err := m.cfg.Skip(ids, reason)
	if m.takeSkips(skips, err) {
		m.notice = notice{text: plural(len(ids), "story", "stories") + " skipped: counts as failed"}
	}
}

// execute records that stories are to run again.
func (m *Model) execute(ids []string) {
	skips, err := m.cfg.Execute(ids)
	if !m.takeSkips(skips, err) {
		return
	}

	// The result of a skip says nothing about a story that runs.
	for _, id := range ids {
		if one := m.records[id]; one != nil && one.isSkip {
			delete(m.records, id)
		}
	}

	m.notice = notice{text: plural(len(ids), "story", "stories") + " to execute"}
}

// takeSkips keeps the recorded skips, and takes the marks away. It returns
// false, after a warning, when they could not be recorded.
func (m *Model) takeSkips(skips map[string]runner.Skip, err error) bool {
	if err != nil {
		m.warn(oneLine(err.Error()))

		return false
	}

	m.skips = skips
	clear(m.marked)

	return true
}

// isSkip reports whether a story has a recorded skip.
func (m *Model) isSkip(id string) bool {
	_, found := m.skips[id]

	return found
}

// skipCount returns how many stories of the list have a recorded skip.
func (m *Model) skipCount() int {
	count := none

	for id := range m.stories {
		if m.isSkip(id) {
			count++
		}
	}

	return count
}

// skipText returns a recorded skip in words.
func skipText(skip runner.Skip) string {
	text := "skip, counts as failed"
	if skip.Reason != "" {
		text += ": " + skip.Reason
	}

	who := skip.By
	if !skip.At.IsZero() {
		who += space + skip.At.Local().Format(time.DateOnly)
	}

	if who = oneLine(who); who != "" {
		text += " (" + who + ")"
	}

	return oneLine(text)
}
