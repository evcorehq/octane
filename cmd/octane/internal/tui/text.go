// SPDX-License-Identifier: MIT

package tui

import (
	"strconv"
	"strings"
	"time"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	none    = 0
	unknown = -1
	space   = " "
	gap     = "  "
)

// clean returns text without the characters that change the terminal and do
// not show: control characters, escape sequences, and the format characters
// that reorder a line. A CSMS chooses some of the texts.
func clean(text string) string {
	return strings.Map(func(letter rune) rune {
		if !unicode.IsPrint(letter) {
			return unicode.ReplacementChar
		}

		return letter
	}, text)
}

// oneLine returns text with every run of white space as one space.
func oneLine(text string) string {
	return clean(strings.Join(strings.Fields(text), space))
}

// fit returns one line of text that is exactly width cells wide: it cuts a
// longer line, with an ellipsis at its end, and fills a shorter one with spaces.
func fit(line string, width int) string {
	if width <= none {
		return ""
	}

	line = ansi.Truncate(lipgloss.NewStyle().Inline(true).Render(line), width, "…")

	return line + strings.Repeat(space, max(none, width-lipgloss.Width(line)))
}

// spread returns a line of width cells with left at its start and right at
// its end. When both do not fit, right stays whole.
func spread(left, right string, width int) string {
	room := width - lipgloss.Width(right)
	if room <= none {
		return fit(right, width)
	}

	return fit(left, room) + right
}

// wrap returns text in lines of at most width cells. It breaks a word that is
// longer.
func wrap(text string, width int) []string {
	return strings.Split(lipgloss.Wrap(text, max(1, width), ""), "\n")
}

// clock returns the local time of day.
func clock(at time.Time) string {
	//nolint:gosmopolitan // the user reads the time of their own clock
	return at.Local().Format(time.TimeOnly)
}

// howLong returns a duration in at most six cells for less than 100 minutes.
func howLong(took time.Duration) string {
	const tenth = 100 * time.Millisecond

	if took < time.Minute {
		return strconv.FormatFloat(took.Round(tenth).Seconds(), 'f', 1, 64) + "s"
	}

	return took.Round(time.Second).String()
}

// plural returns a number with its noun.
func plural(number int, one, more string) string {
	if number == 1 {
		return "1 " + one
	}

	return strconv.Itoa(number) + space + more
}
