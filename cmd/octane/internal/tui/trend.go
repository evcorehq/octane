// SPDX-License-Identifier: MIT

package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/evcorehq/octane/cmd/octane/internal/trend"
)

// trendMsg brings the chart of the earlier runs, or why there is none.
type trendMsg struct {
	text string
	err  error
}

// openTrend asks for the chart. It reads every report, so the screen does not
// wait for it.
func (m *Model) openTrend() tea.Cmd {
	m.notice = notice{text: "reads the reports"}

	return func() tea.Msg {
		text, err := m.cfg.Trend(windowWidth - frameWidth)

		return trendMsg{text: text, err: err}
	}
}

// showTrend opens the chart, unless the user went on with something else.
func (m *Model) showTrend(msg trendMsg) {
	switch {
	case msg.err != nil:
		m.warn(oneLine(msg.err.Error()))
	case m.menu != nil, m.reader != nil, m.form != nil, m.reason.Focused(), m.search.Focused():
		m.notice = notice{text: "the trend is ready: press t"}
	default:
		m.notice = notice{}
		m.openReader(reader{title: "Trend", source: msg.text, name: "trend"},
			trend.Paint(cleanLines(msg.text), m.paintSign))
	}
}

// paintSign gives a part of a bar its color.
func (m *Model) paintSign(sign rune, row string) string {
	switch sign {
	case trend.Passed:
		return m.colors.goodText.Render(row)
	case trend.Failed:
		return m.colors.badText.Render(row)
	case trend.Skipped:
		return m.colors.warnText.Render(row)
	default:
		return m.colors.faint.Render(row)
	}
}
