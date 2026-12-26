// SPDX-License-Identifier: MIT

package tui

import (
	"slices"
	"strconv"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// pane is a panel of the screen. Its number is the key that goes to it.
type pane int

const (
	stepsPane pane = iota
	runPane
	storiesPane
	failuresPane
	messagesPane
	// detailPane stands above the steps. It never has the focus.
	detailPane
)

// The sizes of the panes, in cells.
const (
	sideMinWidth      = 38
	sideMaxWidth      = 72
	sidePercent       = 42
	allPercent        = 100
	runHeight         = 7
	failuresMinHeight = 5
	failuresShare     = 4
	detailHeight      = 7
	halves            = 2
)

// box is the place of a pane on the screen.
type box struct {
	pane                pane
	x, y, width, height int
}

// boxes returns the panes on the screen. A zoomed one stands alone.
func (m *Model) boxes() []box {
	height := m.height - barsHeight

	if m.isZoomed {
		return []box{{m.focus, none, 1, m.width, height}}
	}

	side := min(max(sideMinWidth, m.width*sidePercent/allPercent), sideMaxWidth)
	failures := max(failuresMinHeight, height/failuresShare)
	stories := height - runHeight - failures
	right := m.width - side
	steps := (height - detailHeight + 1) / halves
	messages := height - detailHeight - steps

	return []box{
		{runPane, none, 1, side, runHeight},
		{storiesPane, none, 1 + runHeight, side, stories},
		{failuresPane, none, 1 + runHeight + stories, side, failures},
		{detailPane, side, 1, right, detailHeight},
		{stepsPane, side, 1 + detailHeight, right, steps},
		{messagesPane, side, 1 + detailHeight + steps, right, messages},
	}
}

// goTo gives a pane the focus. The Run pane follows the run again. The steps and
// the messages stay with their story, since the user reads them.
func (m *Model) goTo(target pane) {
	m.focus = target

	switch target { //nolint:exhaustive // the others need nothing
	case runPane:
		m.side = target
		m.isFollowing = m.session != nil
		m.isReading = m.isReading && !m.isFollowing
	case storiesPane:
		m.side = target

		if place := rowOf(&m.list, len(m.visible)); place >= none {
			m.selected = m.visible[place]
		}
	case failuresPane:
		m.side = target
		m.chooseFailure()
	case stepsPane, messagesPane:
		m.isFollowing = false
	default:
	}
}

// goBy goes to the pane that is steps further.
func (m *Model) goBy(steps int) {
	order := []pane{runPane, storiesPane, failuresPane, stepsPane, messagesPane}
	place := slices.Index(order, m.focus) + steps + len(order)
	m.goTo(order[place%len(order)])
}

// goBack leaves what was opened last.
func (m *Model) goBack() {
	switch {
	case m.isZoomed:
		m.isZoomed = false
	case m.focus == stepsPane || m.focus == messagesPane:
		m.goTo(m.side)
	case len(m.marked) > none:
		clear(m.marked)
	default:
		m.clearFilter()
	}
}

// open goes from a side pane to the steps, and opens a message.
func (m *Model) open() {
	if m.focus == messagesPane {
		m.openMessage()

		return
	}

	m.goTo(stepsPane)
}

// pressPane takes a key that goes to a pane. It returns false for any other
// key.
func (m *Model) pressPane(msg tea.KeyPressMsg) bool {
	switch {
	case key.Matches(msg, m.keys.left):
		m.goBy(-1)
	case key.Matches(msg, m.keys.right):
		m.goBy(1)
	case key.Matches(msg, m.keys.numbers):
		number, _ := strconv.Atoi(msg.String()) // the keys are numbers
		m.goTo(pane(number))
	case key.Matches(msg, m.keys.open):
		m.open()
	case key.Matches(msg, m.keys.back):
		m.goBack()
	default:
		return false
	}

	return true
}

// pressMove passes a key on to the pane that has the focus.
func (m *Model) pressMove(msg tea.KeyPressMsg) {
	// The tables have no commands.
	switch m.focus { //nolint:exhaustive // the others need nothing
	case storiesPane:
		m.list, _ = m.list.Update(msg)
		m.chooseStory()
	case failuresPane:
		m.failures, _ = m.failures.Update(msg)
		m.chooseFailure()
	case messagesPane:
		m.messages, _ = m.messages.Update(msg)
	case stepsPane:
		scroll(&m.steps, msg, &m.keys)

		m.isReading = true
	default:
	}
}

// chooseStory selects the story under the cursor of the list. The cursor then
// stays there, also when another story starts.
func (m *Model) chooseStory() {
	if place := rowOf(&m.list, len(m.visible)); place >= none {
		m.selected = m.visible[place]
		m.isFollowing = false
	}
}

// chooseFailure selects the story under the cursor of the failures.
func (m *Model) chooseFailure() {
	failed := m.failed()
	if place := rowOf(&m.failures, len(failed)); place >= none {
		m.selected = failed[place]
		m.isFollowing = false
	}
}

// follow moves the cursor to a story that started.
func (m *Model) follow(id string) {
	place := slices.Index(m.visible, id)
	if place >= none {
		m.selected = id
		m.list.SetCursor(place)
	}
}

// wheel scrolls the pane under the pointer, down when lines is above 0.
func (m *Model) wheel(target pane, lines int) {
	switch target { //nolint:exhaustive // the others need nothing
	case storiesPane:
		m.list.SetCursor(m.list.Cursor() + lines)
		m.chooseStory()
	case failuresPane:
		m.failures.SetCursor(m.failures.Cursor() + lines)
		m.chooseFailure()
	case messagesPane:
		m.messages.SetCursor(m.messages.Cursor() + lines)
	case stepsPane:
		m.steps.SetYOffset(m.steps.YOffset() + lines)

		m.isReading = true
	default:
	}
}

// The names of the layers that are not panes.
const (
	windowLayer = "window"
	footerLayer = "footer"
)

// name returns the name of the layer of a pane.
func (p pane) name() string { return strconv.Itoa(int(p)) }

// point takes the wheel and the buttons of the mouse.
func (m *Model) point(msg tea.MouseMsg) tea.Cmd {
	const lines = 3

	if m.form != nil || !m.fits() {
		return nil
	}

	mouse := msg.Mouse()
	hit := m.layers().Hit(mouse.X, mouse.Y)

	switch mouse.Button { //nolint:exhaustive // the others do nothing
	case tea.MouseWheelUp:
		m.roll(hit, -lines)
	case tea.MouseWheelDown:
		m.roll(hit, lines)
	case tea.MouseLeft:
		return m.click(hit, mouse.Y)
	default:
	}

	return nil
}

// roll turns the wheel over a layer.
func (m *Model) roll(hit lipgloss.LayerHit, lines int) {
	number, err := strconv.Atoi(hit.ID())

	switch {
	case m.menu != nil:
		m.menu.grid.SetCursor(m.menu.grid.Cursor() + lines)
	case m.reader != nil:
		m.reader.view.SetYOffset(m.reader.view.YOffset() + lines)
	case err == nil:
		m.wheel(pane(number), lines)
	default:
	}
}

// click takes a click on a layer, at line y of the screen.
func (m *Model) click(hit lipgloss.LayerHit, y int) tea.Cmd {
	line := y - hit.Bounds().Min.Y - 1 // the border

	switch {
	case m.menu != nil && hit.ID() == windowLayer:
		return m.clickMenu(line)
	case m.menu != nil, m.reader != nil:
		m.menu = nil

		if hit.ID() != windowLayer {
			m.reader = nil
		}

		return nil
	case hit.ID() == footerLayer:
		m.openMenu("Keys", m.commands())

		return nil
	default:
		number, err := strconv.Atoi(hit.ID())
		if err == nil {
			m.clickPane(pane(number), line)
		}

		return nil
	}
}

// clickPane goes to a pane and to the row under the pointer. A click on the
// row that has the cursor opens it.
func (m *Model) clickPane(target pane, line int) {
	hadFocus := m.focus == target

	if target == detailPane {
		target = stepsPane
	}

	grid := m.gridIn(target)
	if grid == nil {
		m.goTo(target)

		return
	}

	before := grid.Cursor()
	hasRow := clickGrid(grid, &m.colors, line)
	m.goTo(target)

	if target == storiesPane {
		m.chooseStory()
	}

	if hadFocus && hasRow && before == grid.Cursor() {
		m.open()
	}
}

// gridIn returns the table of a pane, or nil when it has none.
func (m *Model) gridIn(target pane) *table.Model {
	switch target { //nolint:exhaustive // the others need nothing
	case storiesPane:
		return &m.list
	case failuresPane:
		return &m.failures
	case messagesPane:
		return &m.messages
	default:
		return nil
	}
}
