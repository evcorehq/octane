// SPDX-License-Identifier: MIT

package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// state is what the interface knows about a story.
type state int

// The states of a story.
const (
	stateNew state = iota
	stateWaiting
	stateRunning
	statePassed
	stateFailed
	stateSkipped
)

// theme holds the colors, which are those of the reference CSMS. Every state
// also has a symbol and a name, so color is never the only signal.
type theme struct {
	isDark                                bool
	text, dim, line, accent, bar          color.Color
	chosen                                color.Color
	good, busy, warning, bad, off         color.Color
	strong, plain, faint, title, key      lipgloss.Style
	goodText, badText, warnText, busyText lipgloss.Style
}

// newTheme returns the colors for a dark or a light terminal.
func newTheme(isDark bool) theme {
	pick := lipgloss.LightDark(isDark)
	hex := func(light, dark string) color.Color {
		return pick(lipgloss.Color(light), lipgloss.Color(dark))
	}

	colors := theme{
		isDark:  isDark,
		text:    hex("#1b2333", "#d5dcea"),
		dim:     hex("#5b667c", "#7f8ca6"),
		line:    hex("#b9c2d3", "#33405a"),
		accent:  hex("#00707c", "#5fd7e0"),
		bar:     hex("#e8ecf4", "#141c2b"),
		chosen:  hex("#cfe6ea", "#1c3a48"),
		good:    hex("#0f7a55", "#2fa57c"),
		busy:    hex("#1f63d6", "#4c9dff"),
		warning: hex("#8f5d00", "#c98f2b"),
		bad:     hex("#c02a29", "#e5504f"),
		off:     hex("#77829a", "#66728a"),
	}

	ink := func(one color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(one) }

	colors.plain = ink(colors.text)
	colors.strong = colors.plain.Bold(true)
	colors.faint = ink(colors.dim)
	colors.title = ink(colors.accent).Bold(true)
	colors.key = colors.title
	colors.goodText = ink(colors.good)
	colors.badText = ink(colors.bad)
	colors.warnText = ink(colors.warning)
	colors.busyText = ink(colors.busy)

	return colors
}

// skipSymbol stands for a story with a recorded skip.
const skipSymbol = "⊘"

// looks returns the symbol, the name and the style of a state.
func (t *theme) looks(one state) (symbol, name string, ink lipgloss.Style) {
	switch one {
	case stateWaiting:
		return "·", "waits", t.faint
	case stateRunning:
		return "▶", "running", t.busyText
	case statePassed:
		return "✓", "passed", t.goodText
	case stateFailed:
		return "✗", "failed", t.badText
	case stateSkipped:
		return "○", "skipped", t.warnText
	case stateNew:
		fallthrough
	default:
		return "·", "not run yet", t.faint
	}
}
