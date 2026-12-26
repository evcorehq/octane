// SPDX-License-Identifier: MIT

package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
)

// reader is a window with a text, such as a whole OCPP message.
type reader struct {
	title string
	// source is what the key y copies, and name what it is called.
	source, name string
	view         viewport.Model
}

// openMessage opens the message under the cursor.
func (m *Model) openMessage() {
	one := m.records[m.selected]
	if one == nil || len(one.messages) == none {
		return
	}

	opened := &one.messages[rowOf(&m.messages, len(one.messages))]
	title := opened.kind

	if opened.action != "" {
		title = opened.action + ", " + opened.kind
	}

	text := opened.pretty()
	m.openReader(reader{title: clean(title), source: text, name: "message"}, m.colorJSON(text))
}

// openScore opens the score of the report that the Run pane shows.
func (m *Model) openScore() tea.Cmd {
	switch {
	case m.session != nil:
		m.warn("a run goes on: the score comes from its report")

		return nil
	case m.last.report == "":
		m.warn("no report yet: run stories, or press o to open a report")

		return nil
	}

	text, err := m.cfg.Score(m.last.report)
	if err != nil {
		m.warn(oneLine(err.Error()))

		return nil
	}

	m.openReader(reader{title: "Score", source: text, name: "score"}, cleanLines(text))

	return nil
}

// openReader opens a window that shows text.
func (m *Model) openReader(opened reader, text string) {
	const margin = 4

	view := viewport.New(
		viewport.WithWidth(windowWidth-frameWidth),
		viewport.WithHeight(m.height-barsHeight-frameHeight-margin),
	)
	view.KeyMap = m.keys.view()
	view.SoftWrap = true
	view.SetContent(text)

	if lines := view.TotalLineCount(); lines < view.Height() {
		view.SetHeight(lines)
	}

	opened.view = view
	m.reader = &opened
}

// colorJSON returns JSON with colors, or as it is when that fails.
func (m *Model) colorJSON(text string) string {
	style := "light"
	if m.colors.isDark {
		style = "dark"
	}

	plain := cleanLines(text)

	renderer, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle(style), glamour.WithWordWrap(none))
	if err != nil {
		return plain
	}

	colored, err := renderer.Render("```json\n" + plain + "\n```")
	if err != nil {
		return plain
	}

	return strings.Trim(colored, "\n")
}

// cleanLines cleans each line of a text, and keeps the ends of the lines.
func cleanLines(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for index, line := range lines {
		lines[index] = clean(line)
	}

	return strings.Join(lines, "\n")
}

// pressReader takes a key of the open text.
func (m *Model) pressReader(msg tea.KeyPressMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keys.back), key.Matches(msg, m.keys.open),
		key.Matches(msg, m.keys.quit):
		m.reader = nil
	case key.Matches(msg, m.keys.copy):
		m.notice = notice{text: "copied the " + m.reader.name}

		return tea.SetClipboard(m.reader.source)
	default:
		scroll(&m.reader.view, msg, &m.keys)
	}

	return nil
}

// scroll takes a key that moves a text.
func scroll(view *viewport.Model, msg tea.KeyPressMsg, keys *keyMap) {
	switch {
	case key.Matches(msg, keys.first):
		view.GotoTop()
	case key.Matches(msg, keys.last):
		view.GotoBottom()
	default:
		*view, _ = view.Update(msg) // it has no commands
	}
}

// panel draws the text.
func (r *reader) panel(colors *theme) panel {
	return panel{
		title: r.title, note: "y copies, esc closes",
		border: colors.accent, lines: strings.Split(r.view.View(), "\n"),
	}
}
