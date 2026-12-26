// SPDX-License-Identifier: MIT

package tui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/viewport"
)

const (
	enter  = "enter"
	escape = "esc"
	// interrupt ends the program, also while a field has the focus.
	interrupt = "ctrl+c"
)

// keyMap holds the keys. Those that move work as in vim and with the arrows.
type keyMap struct {
	up, down, pageUp, pageDown, halfUp, halfDown key.Binding
	first, last                                  key.Binding
	// left, right and numbers go to another pane.
	left, right, numbers key.Binding
	open, back           key.Binding
	// move and panel stand for those keys in the help.
	move, panel                  key.Binding
	mark, markAll, words, filter key.Binding
	skip                         key.Binding
	run, runAll, runFailed, stop key.Binding
	cache, copy, report, score   key.Binding
	trend                        key.Binding
	zoom, clear                  key.Binding
	menu, quit, yes, no          key.Binding
}

func newKeyMap() keyMap {
	bind := func(shown, does string, keys ...string) key.Binding {
		return key.NewBinding(key.WithKeys(keys...), key.WithHelp(shown, does))
	}

	return keyMap{
		up:        bind("k", "up", "up", "k"),
		down:      bind("j", "down", "down", "j"),
		pageUp:    bind("pgup", "page up", "pgup", "ctrl+b"),
		pageDown:  bind("pgdn", "page down", "pgdown", "ctrl+f"),
		halfUp:    bind("ctrl+u", "half a page up", "ctrl+u"),
		halfDown:  bind("ctrl+d", "half a page down", "ctrl+d"),
		first:     bind("g", "first", "home", "g"),
		last:      bind("G", "last", "end", "G"),
		left:      bind("h", "pane before", "left", "h", "shift+tab"),
		right:     bind("l", "next pane", "right", "l", "tab"),
		numbers:   bind("0-4", "pane", "0", "1", "2", "3", "4"),
		move:      bind("↑↓ jk", "move", "up"),
		panel:     bind("←→ hl", "pane", "left"),
		open:      bind(enter, "open", enter),
		back:      bind(escape, "back", escape),
		mark:      bind("space", "mark the story", "space"),
		markAll:   bind("a", "mark all stories of the list, or none", "a"),
		skip:      bind("x", "skip the story, or the marked ones, or execute them again", "x"),
		words:     bind("/", "search", "/"),
		filter:    bind("f", "filter by tag, section and version", "f"),
		clear:     bind("c", "clear the filter", "c"),
		run:       bind("r", "run", "r"),
		runAll:    bind("R", "run all stories of the list", "R"),
		runFailed: bind("F", "run the failed ones again", "F"),
		stop:      bind("s", "stop the run", "s"),
		cache:     bind("C", "cache on or off", "C"),
		copy:      bind("y", "copy the command", "y"),
		report:    bind("o", "open an earlier report", "o"),
		score:     bind("S", "show the score of the CSMS", "S"),
		trend:     bind("t", "show how the results change from run to run", "t"),
		zoom:      bind("z", "zoom the pane", "z"),
		menu:      bind("?", "all keys", "?"),
		quit:      bind("q", "quit", "q", interrupt),
		yes:       bind("y", "yes", "y"),
		no:        bind("n", "no", "n"),
	}
}

// table returns the keys that move the cursor of a table.
func (k *keyMap) table() table.KeyMap {
	return table.KeyMap{
		LineUp: k.up, LineDown: k.down,
		PageUp: k.pageUp, PageDown: k.pageDown,
		HalfPageUp: k.halfUp, HalfPageDown: k.halfDown,
		GotoTop: k.first, GotoBottom: k.last,
	}
}

// view returns the keys that scroll a text.
func (k *keyMap) view() viewport.KeyMap {
	return viewport.KeyMap{
		Up: k.up, Down: k.down,
		PageUp: k.pageUp, PageDown: k.pageDown,
		HalfPageUp: k.halfUp, HalfPageDown: k.halfDown,
		Left: key.NewBinding(), Right: key.NewBinding(),
	}
}

// newHelp returns the drawer of the keys in the footer.
func newHelp(colors *theme) help.Model {
	made := help.New()
	made.ShortSeparator = "   "
	made.Styles = help.Styles{
		Ellipsis: colors.faint,
		ShortKey: colors.key, ShortDesc: colors.faint, ShortSeparator: colors.faint,
		FullKey: colors.key, FullDesc: colors.plain, FullSeparator: colors.faint,
	}

	return made
}
