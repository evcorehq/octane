// SPDX-License-Identifier: MIT

package tui

import (
	"context"
	"slices"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/evcorehq/octane/pkg/runner"
)

// notice is the last news for the user.
type notice struct {
	text   string
	failed bool
}

// Model is the Bubble Tea model. Make one with [NewModel].
type Model struct {
	//nolint:containedctx // ends the runs when the program ends
	ctx context.Context
	cfg Config
	now func() time.Time

	width, height int
	colors        theme
	keys          keyMap
	notice        notice

	// stories finds a story by its id, and records what is known about its
	// last run.
	stories map[string]*runner.SelectedStory
	records map[string]*record

	// request holds the filter, and visible the ids of the stories that it
	// selects.
	request  Request
	visible  []string
	selected string
	marked   map[string]bool

	// skips holds the recorded skips. skipping are the stories that wait for a
	// reason, while the field for it is open.
	skips    map[string]runner.Skip
	skipping []string

	// session is the run that goes on, or nil, and last the one that the Run
	// pane shows.
	session *session
	last    summary
	// isFollowing tells that the cursor goes to each story that starts.
	isFollowing bool
	isQuitting  bool

	// focus is the pane that takes the keys, and side the side pane that had
	// it last.
	focus, side pane
	isZoomed    bool

	list, failures, messages table.Model
	steps                    viewport.Model
	// shown is the story that the steps and the messages belong to.
	shown string
	// isReading tells that the user scrolled the steps, which then stay.
	isReading bool

	help    help.Model
	spinner spinner.Model
	bar     progress.Model

	// form, menu, reader, reason and search take the keys while they are open.
	form   *form
	menu   *menu
	reader *reader
	search textinput.Model
	reason textinput.Model
}

// NewModel returns a model whose runs end with ctx.
func NewModel(ctx context.Context, cfg Config) *Model {
	keys, colors := newKeyMap(), newTheme(true)
	search := textinput.New()
	search.Prompt = "/ "
	reason := textinput.New()
	reason.Prompt = "Reason: "

	model := &Model{
		ctx: ctx, cfg: cfg, now: time.Now,
		keys:    keys,
		stories: make(map[string]*runner.SelectedStory, len(cfg.Stories)),
		records: map[string]*record{},
		request: cfg.Start,
		marked:  map[string]bool{},
		focus:   storiesPane,
		side:    storiesPane,
		steps:   viewport.New(),
		spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot)),
		search:  search,
		reason:  reason,
		skips:   cfg.Skips,
	}
	model.steps.KeyMap = keys.view()
	model.setTheme(colors)

	for index := range cfg.Stories {
		model.stories[cfg.Stories[index].Meta.ID] = &cfg.Stories[index]
	}

	model.refilter()

	if cfg.Report != "" {
		model.openReport(cfg.Report)
	}

	return model
}

// Init asks for the background color.
func (*Model) Init() tea.Cmd { return tea.RequestBackgroundColor }

// Update takes one message.
//
//nolint:ireturn // tea.Model asks for this signature
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.take(msg)
	m.layOut()

	return m, cmd
}

func (m *Model) take(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case eventsMsg:
		return m.receive(msg)
	case endMsg:
		return m.endRun(msg)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		m.setTheme(newTheme(msg.IsDark()))
	case spinner.TickMsg:
		return m.moveSpinner(msg)
	case tea.KeyPressMsg:
		return m.press(msg)
	case tea.MouseClickMsg:
		return m.point(msg)
	case tea.MouseWheelMsg:
		return m.point(msg)
	default:
		return m.passOn(msg)
	}

	return nil
}

// setTheme changes the colors.
func (m *Model) setTheme(colors theme) {
	m.colors = colors
	m.list = newGrid(&m.colors, &m.keys)
	m.pointAtSelected()
	m.failures = newGrid(&m.colors, &m.keys)
	m.messages = newGrid(&m.colors, &m.keys)
	m.help = newHelp(&m.colors)
	m.bar = progress.New(progress.WithColors(m.colors.good), progress.WithoutPercentage())
	m.bar.EmptyColor = m.colors.line
	m.shown = ""
}

// moveSpinner shows the next frame, while a run goes on.
func (m *Model) moveSpinner(msg spinner.TickMsg) tea.Cmd {
	if m.session == nil {
		return nil
	}

	var cmd tea.Cmd

	m.spinner, cmd = m.spinner.Update(msg)

	return cmd
}

// passOn gives a message, such as the blink of a cursor or a pasted text, to
// the field that has the focus. The chart of the runs has its own window.
func (m *Model) passOn(msg tea.Msg) tea.Cmd {
	if chart, isChart := msg.(trendMsg); isChart {
		m.showTrend(chart)

		return nil
	}

	if m.form != nil {
		return m.passForm(msg)
	}

	var cmd tea.Cmd

	switch {
	case m.reason.Focused():
		m.reason, cmd = m.reason.Update(msg)
	case m.search.Focused():
		m.search, cmd = m.search.Update(msg)
	default:
	}

	return cmd
}

// warn shows what the user must know.
func (m *Model) warn(text string) { m.notice = notice{text: text, failed: true} }

// warnError shows an error on one line.
func (m *Model) warnError(err error) { m.warn(oneLine(err.Error())) }

// press takes a key. An open window or field takes it first.
func (m *Model) press(msg tea.KeyPressMsg) tea.Cmd {
	switch {
	case msg.String() == interrupt:
		return m.interrupt()
	case m.menu != nil:
		return m.pressMenu(msg)
	case m.reader != nil:
		return m.pressReader(msg)
	case m.form != nil && msg.String() == escape:
		m.form = nil

		return nil
	case m.form != nil:
		return m.passForm(msg)
	case m.reason.Focused():
		return m.pressReason(msg)
	case m.search.Focused():
		return m.pressSearch(msg)
	default:
		return m.pressCommands(msg)
	}
}

// pressCommands takes a key while no window and no field is open.
func (m *Model) pressCommands(msg tea.KeyPressMsg) tea.Cmd {
	m.notice = notice{}

	if key.Matches(msg, m.keys.menu) {
		m.openMenu("Keys", m.commands())

		return nil
	}

	for _, one := range m.commands() {
		if key.Matches(msg, one.Binding) {
			return one.run()
		}
	}

	if !m.pressPane(msg) {
		m.pressMove(msg)
	}

	return nil
}

// commands returns what the user can do.
func (m *Model) commands() []choice {
	return []choice{
		{m.keys.run, m.runChosen},
		{m.keys.runAll, m.runList},
		{m.keys.runFailed, m.runFailed},
		{m.keys.stop, m.stop},
		{m.keys.mark, m.toggleMark},
		{m.keys.markAll, m.toggleAll},
		{m.keys.skip, m.toggleSkip},
		{m.keys.words, m.openSearch},
		{m.keys.filter, m.openForm},
		{m.keys.clear, m.clearFilter},
		{m.keys.copy, m.copyCommand},
		{m.keys.cache, m.toggleCache},
		{m.keys.report, m.openReports},
		{m.keys.score, m.openScore},
		{m.keys.trend, m.openTrend},
		{m.keys.zoom, m.toggleZoom},
		{m.keys.quit, m.quit},
	}
}

func (m *Model) toggleZoom() tea.Cmd {
	m.isZoomed = !m.isZoomed

	return nil
}

func (m *Model) toggleCache() tea.Cmd {
	m.request.NoCache = !m.request.NoCache
	m.notice = notice{text: "the cache is on: a story that passed does not run again"}

	if m.request.NoCache {
		m.notice.text = "the cache is off: every story runs"
	}

	return nil
}

// toggleMark marks the selected story, or takes the mark away, and goes to
// the next one.
func (m *Model) toggleMark() tea.Cmd {
	if m.selected == "" {
		return nil
	}

	if m.marked[m.selected] {
		delete(m.marked, m.selected)
	} else {
		m.marked[m.selected] = true
	}

	switch {
	case m.focus == failuresPane:
		m.failures.MoveDown(1)
		m.chooseFailure()
	case slices.Contains(m.visible, m.selected):
		m.pointAtSelected()
		m.goTo(storiesPane)
		m.list.MoveDown(1)
		m.chooseStory()
	default: // the filter hides the story
	}

	return nil
}

// toggleAll marks all stories of the list, or takes all marks away.
func (m *Model) toggleAll() tea.Cmd {
	if len(m.marked) > none {
		clear(m.marked)

		return nil
	}

	for _, id := range m.visible {
		m.marked[id] = true
	}

	return nil
}

// chosen returns the request for the marked stories, or for the selected one.
func (m *Model) chosen() Request { return m.only(m.chosenIDs()) }

// chosenIDs returns the marked stories, or else the selected one.
func (m *Model) chosenIDs() []string {
	if len(m.marked) == none {
		return []string{m.selected}
	}

	var ids []string

	for index := range m.cfg.Stories {
		if id := m.cfg.Stories[index].Meta.ID; m.marked[id] {
			ids = append(ids, id)
		}
	}

	return ids
}

// only returns the request for some stories. The version of the filter counts for
// stories of any version, unless a story of another version is among them.
func (m *Model) only(ids []string) Request {
	version := m.request.OCPPVersion

	for index := range m.cfg.Stories {
		story := &m.cfg.Stories[index]
		if slices.Contains(ids, story.Meta.ID) && !story.AnyVersion && story.OCPPVersion != version {
			version = allVersions
		}
	}

	return Request{Filter: runner.Filter{IDs: ids}, OCPPVersion: version, NoCache: m.request.NoCache}
}

func (m *Model) runChosen() tea.Cmd {
	if m.selected == "" && len(m.marked) == none {
		m.warn("no story is selected")

		return nil
	}

	return m.start(m.chosen())
}

// runList runs the stories of the list, after a question when they are many.
func (m *Model) runList() tea.Cmd {
	const few = 10

	if len(m.visible) == none {
		m.warn("no story matches the filter")

		return nil
	}

	request := m.request
	run := func() tea.Cmd { return m.start(request) }

	if len(m.visible) <= few || m.session != nil {
		return run()
	}

	m.ask("Run "+plural(len(m.visible), "story", "stories")+"?", run)

	return nil
}

// runFailed runs the stories that failed again, and those that were skipped
// because of them.
func (m *Model) runFailed() tea.Cmd {
	var ids []string

	for index := range m.cfg.Stories {
		id := m.cfg.Stories[index].Meta.ID

		one := m.records[id]
		if one != nil && (one.state == stateFailed || one.cause != "") {
			ids = append(ids, id)
		}
	}

	if len(ids) == none {
		m.warn("no story failed")

		return nil
	}

	return m.start(m.only(ids))
}

// command returns the command that runs what the keys r and R run: the marked
// stories, or else those of the list.
func (m *Model) command() string {
	if len(m.marked) > none {
		return m.cfg.Command(m.chosen())
	}

	return m.cfg.Command(m.request)
}

func (m *Model) copyCommand() tea.Cmd {
	m.notice = notice{text: "copied the command of the " + map[bool]string{
		true: "marked stories", false: "list",
	}[len(m.marked) > none]}

	return tea.SetClipboard(m.command())
}
