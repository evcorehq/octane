// SPDX-License-Identifier: MIT

package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// panel is a box with a title in its top border.
type panel struct {
	title string
	// note stands at the right of the top border. A small panel cuts it.
	note   string
	border color.Color
	lines  []string
}

// The left and right borders with their padding, and the top and bottom
// borders, in cells.
const (
	frameWidth  = 4
	frameHeight = 2
	corners     = 2
	noteFrame   = 3
	// noteMinWidth is the room below which a panel has no note.
	noteMinWidth = 5
)

// render draws the panel. It cuts the lines that do not fit and fills the
// missing ones, so the result is always width by height cells.
func (p panel) render(colors *theme, width, height int) string {
	border := lipgloss.NewStyle().Foreground(p.border)
	side := border.Render("│")
	rows := make([]string, none, height)
	rows = append(rows, p.top(colors, border, width))

	for index := range height - frameHeight {
		line := ""
		if index < len(p.lines) {
			line = p.lines[index]
		}

		rows = append(rows, side+space+fit(line, width-frameWidth)+space+side)
	}

	rows = append(rows,
		border.Render("╰"+strings.Repeat("─", width-corners)+"╯"))

	return strings.Join(rows, "\n")
}

// top returns the top border with the title and the note in it.
func (p panel) top(colors *theme, border lipgloss.Style, width int) string {
	left := border.Render("╭─") + space + colors.strong.Render(p.title) + space
	right := border.Render("─╮")

	// Two spaces around the note, and a piece of the border before it.
	room := width - lipgloss.Width(left+right) - noteFrame
	if p.note != "" && room >= noteMinWidth {
		note := ansi.Truncate(p.note, room, "…")
		right = space + colors.faint.Render(note) + space + right
	}

	filler := max(none, width-lipgloss.Width(left)-lipgloss.Width(right))

	return left + border.Render(strings.Repeat("─", filler)) + right
}

// bar returns a line with the background of the header and the footer.
func bar(line string, background color.Color) string {
	width := lipgloss.Width(line)
	canvas := lipgloss.NewCanvas(width, lipgloss.Height(line))
	canvas.Compose(lipgloss.NewLayer(line))

	for column := range width {
		cell := canvas.CellAt(column, none)
		if cell != nil && cell.Style.Bg == nil {
			cell.Style.Bg = background
		}
	}

	return canvas.Render()
}
