// SPDX-License-Identifier: MIT

package tui

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	// minWidth and minHeight are the smallest terminal the screen fits.
	minWidth  = 80
	minHeight = 24
	// barsHeight is the height of the header and the footer.
	barsHeight = 2
	// windowWidth is the width of the windows.
	windowWidth = 76
)

// View draws the screen.
func (m *Model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.WindowTitle = "octane"

	return view
}

// fits reports whether the terminal is large enough.
func (m *Model) fits() bool { return m.width >= minWidth && m.height >= minHeight }

// render returns the whole screen as text.
func (m *Model) render() string {
	if !m.fits() {
		return fit("Make the terminal 80 by 24 or larger.", m.width)
	}

	return m.layers().Render()
}

// layers returns the bars, the panes and the open window. The mouse finds its
// target with them.
func (m *Model) layers() *lipgloss.Compositor {
	screen := lipgloss.NewCompositor(
		lipgloss.NewLayer(bar(m.header(), m.colors.bar)),
		lipgloss.NewLayer(bar(m.footer(), m.colors.bar)).ID(footerLayer).Y(m.height-1),
	)

	for _, one := range m.boxes() {
		screen.AddLayers(m.draw(one))
	}

	switch {
	case m.menu != nil:
		screen.AddLayers(m.window(m.menu.panel(&m.colors)))
	case m.reader != nil:
		screen.AddLayers(m.window(m.reader.panel(&m.colors)))
	case m.form != nil:
		screen.AddLayers(m.window(m.form.panel(&m.colors)))
	default:
	}

	return screen
}

// draw returns a pane as a layer.
func (m *Model) draw(one box) *lipgloss.Layer {
	drawn := map[pane]func(box) panel{
		runPane:      m.runPanel,
		storiesPane:  m.storiesPanel,
		failuresPane: m.failuresPanel,
		detailPane:   m.detailPanel,
		stepsPane:    m.stepsPanel,
		messagesPane: m.messagesPanel,
	}[one.pane](one)
	drawn.border = m.colors.line

	if one.pane == m.focus {
		drawn.border = m.colors.accent
		drawn.lines = highlight(drawn.lines, &m.colors)
	}

	return lipgloss.NewLayer(drawn.render(&m.colors, one.width, one.height)).
		ID(one.pane.name()).X(one.x).Y(one.y)
}

// window returns a panel as a layer in the middle of the screen.
func (m *Model) window(drawn panel) *lipgloss.Layer {
	height := min(len(drawn.lines)+frameHeight, m.height)

	return lipgloss.NewLayer(drawn.render(&m.colors, windowWidth, height)).
		ID(windowLayer).X((m.width - windowWidth) / halves).
		Y((m.height - height) / halves).Z(1)
}

// header returns the counts, the filter and the CSMS.
func (m *Model) header() string {
	left := space + m.colors.title.Render("⚡ octane") + gap + m.countsText()
	right := m.colors.warnText.Render("no CSMS, only reading") + space

	if m.cfg.Endpoint != "" {
		right = m.colors.faint.Render(clean(m.cfg.Endpoint)) + space
	}

	return spread(left, gap+right, m.width)
}

// countsText returns the number of stories in each state that has any.
func (m *Model) countsText() string {
	inState := make(map[state]int)
	for _, one := range m.records {
		inState[one.state]++
	}

	parts := []string{m.colors.strong.Render(plural(len(m.cfg.Stories), "story", "stories"))}

	for _, one := range []state{statePassed, stateFailed, stateSkipped, stateRunning, stateWaiting} {
		if inState[one] == none {
			continue
		}

		symbol, name, ink := m.colors.looks(one)
		if one == stateWaiting {
			name = "waiting"
		}

		parts = append(parts, ink.Render(symbol)+space+
			m.colors.strong.Render(strconv.Itoa(inState[one]))+space+m.colors.faint.Render(name))
	}

	if count := m.skipCount(); count > none {
		parts = append(parts, m.colors.badText.Render(skipSymbol)+space+
			m.colors.strong.Render(strconv.Itoa(count))+space+m.colors.faint.Render("to skip"))
	}

	return strings.Join(parts, gap)
}

// footer returns the most used keys, and the last news at its right.
func (m *Model) footer() string {
	if m.reason.Focused() {
		return fit(space+m.reason.View()+gap+m.colors.faint.Render(
			"enter skips "+plural(len(m.skipping), "story", "stories")+", esc closes"), m.width)
	}

	if m.search.Focused() {
		return fit(space+m.search.View()+gap+m.colors.faint.Render(
			"enter keeps the words, esc removes them"), m.width)
	}

	news := m.colors.plain.Render(m.notice.text)
	if m.notice.failed {
		news = m.colors.badText.Render("✗ " + m.notice.text)
	}

	// The keys give way to the news. The menu shows them all.
	keys := space + m.help.ShortHelpView(m.shortHelp())
	if lipgloss.Width(keys+news)+1 >= m.width {
		keys = space + m.help.ShortHelpView([]key.Binding{m.keys.menu}) + "   "

		return fit(keys+news, m.width)
	}

	return spread(keys, news+space, m.width)
}

// shortHelp returns the most used keys, the menu first, since a narrow
// terminal cuts the last ones.
func (m *Model) shortHelp() []key.Binding {
	run := m.keys.run
	if len(m.marked) > none {
		run.SetHelp("r", "run "+strconv.Itoa(len(m.marked))+" marked")
	}

	switch {
	case m.focus == stepsPane || m.focus == messagesPane:
		return []key.Binding{m.keys.menu, m.keys.move, m.keys.open, m.keys.back, run}
	case m.session != nil:
		return []key.Binding{m.keys.menu, m.keys.move, m.keys.panel, m.keys.open, m.keys.stop}
	default:
		mark, filter := m.keys.mark, m.keys.filter
		mark.SetHelp("space", "mark")
		filter.SetHelp("f", "filter")

		skip := m.keys.skip
		skip.SetHelp("x", "skip")

		if m.isSkip(m.selected) {
			skip.SetHelp("x", "execute")
		}

		return []key.Binding{m.keys.menu, run, mark, skip, m.keys.words, filter, m.keys.panel}
	}
}
