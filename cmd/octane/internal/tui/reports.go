// SPDX-License-Identifier: MIT

package tui

import (
	"path/filepath"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// maxReports is the number of earlier reports that the menu offers.
const maxReports = 50

// openReports opens the list of the earlier reports.
func (m *Model) openReports() tea.Cmd {
	if m.session != nil {
		m.warn("a run goes on: press s to stop it")

		return nil
	}

	paths, err := m.cfg.Reports()

	switch {
	case err != nil:
		m.warn(oneLine(err.Error()))

		return nil
	case len(paths) == none:
		m.warn("no report yet")

		return nil
	}

	var choices []choice

	for _, path := range paths[:min(len(paths), maxReports)] {
		choices = append(choices, choice{
			key.NewBinding(key.WithHelp(space, clean(filepath.Base(path)))),
			func() tea.Cmd {
				m.openReport(path)

				return nil
			},
		})
	}

	m.openMenu("Reports, the last run first", choices)

	return nil
}

// openReport shows the results of an earlier run.
func (m *Model) openReport(path string) {
	report, err := m.cfg.Open(path)
	if err != nil {
		m.warn(oneLine(err.Error()))

		return
	}

	clear(m.records)

	m.last = summary{
		started: report.StartedAt, finished: report.FinishedAt,
		report: report.Path, isEarlier: true,
	}

	for index := range report.Stories {
		result := &report.Stories[index]

		if known := m.records[result.TestID]; known != nil {
			known.end(result)

			continue
		}

		m.records[result.TestID] = fromResult(result)

		// A report may hold a story that is not on the list.
		if _, isListed := m.stories[result.TestID]; isListed {
			m.last.ids = append(m.last.ids, result.TestID)
		}
	}

	m.shown = ""
	m.notice = notice{text: "opened " + clean(report.Path)}
}
