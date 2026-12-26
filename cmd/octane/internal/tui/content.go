// SPDX-License-Identifier: MIT

package tui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"

	"github.com/evcorehq/octane/pkg/runner"
)

// The widths of the columns, in cells.
const (
	versionWidth = 5
	timeWidth    = 6
	clockWidth   = 8
	stationWidth = 6
	actionLimit  = 26
	labelWidth   = 9
	kindWidth    = 6

	// listKind is the kind of a step that has no keyword.
	listKind = "Action"
)

// storyTitle names a column, and the pane of a story.
const storyTitle = "Story"

// layOut gives the panes their size and content.
func (m *Model) layOut() {
	if !m.fits() {
		return
	}

	for _, one := range m.boxes() {
		width, height := one.width-frameWidth, one.height-frameHeight

		switch one.pane { //nolint:exhaustive // the others need nothing
		case storiesPane:
			m.fillStories(width, height)
		case failuresPane:
			m.fillFailures(width, height)
		case stepsPane:
			m.fillSteps(width, height)
		case messagesPane:
			m.fillMessages(width, height)
		default:
		}
	}

	m.shown = m.selected
}

// symbolOf returns the symbol of a story. That of a running one turns.
func (m *Model) symbolOf(one *record) string {
	if one == nil {
		symbol, _, ink := m.colors.looks(stateNew)

		return ink.Render(symbol)
	}

	symbol, _, ink := m.colors.looks(one.state)
	if one.state == stateRunning {
		symbol = m.spinner.View()
	}

	return ink.Render(symbol)
}

// fillStories brings the list of the stories up to date.
func (m *Model) fillStories(width, height int) {
	rows := make([]table.Row, len(m.visible))
	now := m.now()

	for index, id := range m.visible {
		one, mark, took := m.records[id], space, ""
		symbol := m.symbolOf(one)

		if m.marked[id] {
			mark = m.colors.key.Render("■")
		}

		switch {
		case m.isSkip(id):
			symbol, took = m.colors.badText.Render(skipSymbol), "skip"
		case one == nil, one.state == stateWaiting, one.state == stateSkipped:
		case one.isCached:
			took = "cached"
		default:
			took = howLong(one.took(now))
		}

		rows[index] = table.Row{
			space + mark, symbol, m.colors.plain.Render(clean(id)),
			m.colors.faint.Render(m.stories[id].OCPPVersion),
			m.colors.faint.Render(fmt.Sprintf("%*s", timeWidth, took)),
		}
	}

	fixed := 2 + 1 + versionWidth + timeWidth + 5
	setGrid(&m.list, width, height, []table.Column{
		{Width: 2},
		{Width: 1},
		{Title: storyTitle, Width: width - fixed},
		{Title: "OCPP", Width: versionWidth},
		{Title: "  Time"},
	}, rows)
}

func (m *Model) storiesPanel(box) panel {
	note := strconv.Itoa(len(m.visible))
	if len(m.visible) < len(m.cfg.Stories) {
		note += " of " + strconv.Itoa(len(m.cfg.Stories))
	}

	if filter := m.filterText(); filter != "" {
		note += ": " + clean(filter)
	}

	lines := gridLines(&m.list)
	if len(m.visible) == none {
		lines = []string{
			m.colors.plain.Render("No story matches the filter."),
			m.colors.faint.Render("Press c to see all stories."),
		}
	}

	return panel{title: "[2] Stories", note: note, lines: lines}
}

// failed returns the ids of the stories that failed, in the order of the
// stories.
func (m *Model) failed() []string {
	var ids []string

	for index := range m.cfg.Stories {
		id := m.cfg.Stories[index].Meta.ID
		if one := m.records[id]; one != nil && one.state == stateFailed {
			ids = append(ids, id)
		}
	}

	return ids
}

// fillFailures brings the list of the failures up to date.
func (m *Model) fillFailures(width, height int) {
	failed := m.failed()
	rows := make([]table.Row, len(failed))
	idWidth := none

	for _, id := range failed {
		idWidth = max(idWidth, lipgloss.Width(id))
	}

	for index, id := range failed {
		rows[index] = table.Row{
			space, m.colors.plain.Render(clean(id)), m.colors.faint.Render(m.records[id].reason()),
		}
	}

	setGrid(&m.failures, width, height, []table.Column{
		{Width: 1}, {Title: storyTitle, Width: min(idWidth, width*2/3)}, {Title: "Reason"},
	}, rows)

	if place := slices.Index(failed, m.selected); place >= none {
		m.failures.SetCursor(place)
	}
}

func (m *Model) failuresPanel(box) panel {
	count := len(m.failures.Rows())
	lines := gridLines(&m.failures)

	if count == none {
		lines = []string{m.colors.faint.Render("No story failed.")}
	}

	return panel{title: "[3] Failures", note: strconv.Itoa(count), lines: lines}
}

// runPanel shows the counts of the last run, and its progress.
func (m *Model) runPanel(place box) panel {
	drawn := panel{title: "[1] Run", note: "cache on"}
	if m.request.NoCache {
		drawn.note = "cache off"
	}

	if m.last.started.IsZero() {
		drawn.lines = []string{
			m.colors.plain.Render("Nothing ran yet."), "",
			m.keyLine("r", "run the story, or the marked ones"),
			m.keyLine("R", "run all stories of the list"),
			m.keyLine("o", "open an earlier report"),
		}

		return drawn
	}

	inState := make(map[state]int)

	for _, id := range m.last.ids {
		if one := m.records[id]; one != nil {
			inState[one.state]++
		}
	}

	line := func(one state) string {
		symbol, name, ink := m.colors.looks(one)

		return ink.Render(symbol) + space + m.colors.faint.Render(fit(name, labelWidth)) +
			m.colors.strong.Render(fmt.Sprintf("%4d", inState[one]))
	}

	ended := inState[statePassed] + inState[stateFailed] + inState[stateSkipped]
	total := len(m.last.ids)
	width := place.width - frameWidth
	news, when := m.runText()

	m.bar.SetWidth(width - lipgloss.Width(fmt.Sprintf(" %d of %d", total, total)))

	drawn.lines = []string{
		fit(line(statePassed), width/halves) + news,
		fit(line(stateFailed), width/halves) + m.colors.faint.Render(when),
		line(stateSkipped),
		m.bar.ViewAs(float64(ended)/float64(max(1, total))) +
			m.colors.faint.Render(fmt.Sprintf(" %d of %d", ended, total)),
		m.colors.faint.Render(clean(m.last.report)),
	}

	return drawn
}

// runText says how the run goes, and how long it took.
func (m *Model) runText() (news, when string) {
	switch {
	case m.last.isEarlier:
		return m.colors.plain.Render("Earlier run"), m.last.started.Local().Format(time.DateTime)
	case m.last.isStopping:
		return m.colors.warnText.Render("Stopping"), howLong(m.now().Sub(m.last.started))
	case m.session != nil:
		return m.colors.busyText.Render("Running"), howLong(m.now().Sub(m.last.started))
	default:
		return m.colors.plain.Render("Ended"), "after " + howLong(m.last.finished.Sub(m.last.started))
	}
}

// keyLine returns a key with what it does.
func (m *Model) keyLine(name, does string) string {
	return m.colors.key.Render(name) + space + m.colors.faint.Render(does)
}

// detailPanel tells what is known about the selected story.
func (m *Model) detailPanel(box) panel {
	story := m.stories[m.selected]
	if story == nil {
		return panel{title: storyTitle, lines: []string{m.colors.faint.Render("No story is selected.")}}
	}

	line := func(label, value string) string {
		return m.colors.faint.Render(fit(label, labelWidth)) + value
	}

	drawn := panel{title: clean(m.selected), note: "OCPP " + story.OCPPVersion}
	drawn.lines = []string{
		line("State", m.stateText()),
		line("Purpose", m.colors.plain.Render(oneLine(story.Meta.Name))),
		line("Spec", m.colors.plain.Render(specText(story))),
		line("Tags", m.colors.faint.Render(oneLine(strings.Join(story.Meta.Tags, space)))),
		line("Needs", m.needsText(story)),
	}

	if blocked := m.blocked(); len(blocked) > none {
		drawn.lines[len(drawn.lines)-1] += m.colors.warnText.Render(
			gap + "○ " + plural(len(blocked), "story", "stories") + " skipped because of this one")
	}

	return drawn
}

// specText returns the section of the specification, or why there is none.
func specText(story *runner.SelectedStory) string {
	if story.Meta.SpecRef == nil {
		return "none: a helper for other stories"
	}

	return oneLine(*story.Meta.SpecRef)
}

// stateText says how the selected story did, and why it did not pass.
func (m *Model) stateText() string {
	if skip, found := m.skips[m.selected]; found {
		return m.colors.badText.Render(skipSymbol + space + skipText(skip))
	}

	one := m.records[m.selected]
	if one == nil {
		return m.colors.faint.Render("not run yet")
	}

	_, name, ink := m.colors.looks(one.state)
	text := m.symbolOf(one) + space + ink.Render(name)

	switch {
	case one.state == stateWaiting:
	case one.isCached:
		text += m.colors.faint.Render("  from the cache")
	default:
		text += m.colors.faint.Render(gap + howLong(one.took(m.now())))
	}

	if one.state == stateFailed || one.state == stateSkipped {
		text += gap + ink.Render(one.reason())
	}

	return text
}

// needsText returns the prerequisites of a story with their state.
func (m *Model) needsText(story *runner.SelectedStory) string {
	if len(story.Meta.Depends) == none {
		return m.colors.faint.Render("nothing")
	}

	needs := make([]string, len(story.Meta.Depends))
	for index, one := range story.Meta.Depends {
		needs[index] = m.symbolOf(m.records[one.ID]) + space + m.colors.plain.Render(clean(one.ID))
	}

	return strings.Join(needs, gap)
}

// blocked returns the stories that were skipped because of the selected one.
func (m *Model) blocked() []string {
	var ids []string

	for id, one := range m.records {
		if one.cause == m.selected {
			ids = append(ids, id)
		}
	}

	slices.Sort(ids)

	return ids
}

// fillSteps brings the steps of the selected story up to date. While the story
// runs, its last step stays in view, until the user scrolls.
func (m *Model) fillSteps(width, height int) {
	if m.shown != m.selected {
		m.isReading = false
	}

	m.steps.SetWidth(width)
	m.steps.SetHeight(height)

	lines, last := m.stepLines(width)
	m.steps.SetContentLines(lines)

	one := m.records[m.selected]
	isRunning := one != nil && one.state == stateRunning

	switch {
	case isRunning && !m.isReading:
		m.steps.SetYOffset(last - height)
	case m.shown != m.selected:
		m.steps.GotoTop()
	default:
	}
}

// stepLines returns the steps of the selected story as lines, and the number
// of lines up to the last step that started.
func (m *Model) stepLines(width int) ([]string, int) {
	story, one := m.stories[m.selected], m.records[m.selected]
	if story == nil {
		return nil, none
	}

	if one == nil {
		one = &record{}
	}

	var (
		lines []string
		place string
	)

	add := func(steps []runner.StepEvent, waiting string) {
		for _, step := range steps {
			if where := sectionOf(step); where != place {
				lines = append(lines, m.colors.faint.Render(where))
				place = where
			}

			lines = append(lines, m.oneStep(step, waiting, width)...)
		}
	}

	if note := cacheNote(one); note != "" {
		lines = append(lines, m.colors.warnText.Render(note), "")
	}

	add(one.steps, m.colors.busyText.Render(m.spinner.View()))

	last := len(lines)

	add(one.ahead(planned(story.Story)), m.colors.faint.Render("·"))

	return append(lines, m.noteLines(one, width)...), last
}

// cacheNote says why a story has a result and no steps.
func cacheNote(one *record) string {
	switch {
	case one.fromReport:
		return "A report has no steps. These are the steps of the story."
	case one.isCached:
		return "The cache had the result, so nothing ran. Press C to turn the cache off."
	default:
		return ""
	}
}

// sectionOf names the section of a step, and the prerequisite that it is in.
func sectionOf(step runner.StepEvent) string {
	where := oneLine(step.Section)
	if step.Prerequisite != "" {
		where = oneLine(step.Prerequisite) + ": " + where
	}

	return where
}

// oneStep returns a step as lines, with its error below it. A step without a
// result has the symbol waiting.
func (m *Model) oneStep(step runner.StepEvent, waiting string, width int) []string {
	symbol, _, ink := m.colors.looks(stateOf(step.Status))
	if step.Status != none {
		waiting = ink.Render(symbol)
	}

	head := space + waiting + space
	indent := lipgloss.Width(head)

	if step.Kind != listKind {
		head += m.colors.faint.Render(fit(step.Kind, kindWidth))
		indent += kindWidth
	}

	var lines []string

	for index, line := range wrap(oneLine(step.Text), width-indent) {
		if index > none {
			head = strings.Repeat(space, indent)
		}

		lines = append(lines, head+m.colors.plain.Render(line))
	}

	if step.Error != "" {
		reason := step.Error
		if len(step.Requirements) > none {
			reason = strings.Join(step.Requirements, ", ") + ": " + reason
		}

		for _, line := range wrap(oneLine(reason), width-indent) {
			lines = append(lines, strings.Repeat(space, indent)+ink.Render(line))
		}
	}

	return lines
}

// noteLines returns the findings that belong to no step.
func (m *Model) noteLines(one *record, width int) []string {
	notes := one.notes()
	if len(notes) == none {
		return nil
	}

	lines := []string{m.colors.faint.Render("Notes")}

	for _, note := range notes {
		ink := m.colors.plain
		if note.Severity == severityError {
			ink = m.colors.badText
		}

		for _, line := range wrap(oneLine(note.Message), width-1) {
			lines = append(lines, space+ink.Render(line))
		}
	}

	return lines
}

func (m *Model) stepsPanel(box) panel {
	note := ""
	if hidden := m.steps.TotalLineCount() - m.steps.YOffset() - m.steps.Height(); hidden > none {
		note = plural(hidden, "line", "lines") + " below"
	}

	return panel{title: "[0] Steps", note: note, lines: strings.Split(m.steps.View(), "\n")}
}

// fillMessages brings the messages of the selected story up to date. A cursor
// on the last one stays on the last one.
func (m *Model) fillMessages(width, height int) {
	var messages []message
	if one := m.records[m.selected]; one != nil {
		messages = one.messages
	}

	isLast := m.shown != m.selected || m.messages.Cursor() >= len(m.messages.Rows())-1
	rows := make([]table.Row, len(messages))
	actionWidth := none

	for index := range messages {
		one := &messages[index]
		at, ink := "", m.colors.plain
		actionWidth = max(actionWidth, lipgloss.Width(one.action))

		if one.isLive {
			at = clock(one.at)
		}

		if one.isError() {
			ink = m.colors.badText
		}

		rows[index] = table.Row{
			space, m.colors.faint.Render(at), m.colors.faint.Render(clean(one.station)),
			one.arrow(&m.colors), m.colors.strong.Render(clean(one.action)),
			ink.Render(oneLine(one.content)),
		}
	}

	setGrid(&m.messages, width, height, []table.Column{
		{Width: 1},
		{Title: "Time", Width: clockWidth},
		{Title: "Who", Width: stationWidth},
		{Width: 1},
		{Title: "Action", Width: max(len("Action"), min(actionWidth, actionLimit))},
		{Title: "Content"},
	}, rows)

	if isLast {
		m.messages.GotoBottom()
	}
}

func (m *Model) messagesPanel(box) panel {
	count := len(m.messages.Rows())
	drawn := panel{title: "[4] OCPP messages", note: plural(count, "message", "messages")}

	switch {
	case count > none:
		drawn.lines = gridLines(&m.messages)
	case m.records[m.selected] == nil:
		drawn.lines = []string{m.colors.faint.Render("Press r to run the story and see its messages.")}
	default:
		drawn.lines = []string{m.colors.faint.Render("No message.")}
	}

	return drawn
}
