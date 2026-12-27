// SPDX-License-Identifier: MIT

package tui

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/evcorehq/octane/pkg/runner"
)

// allVersions is the choice for every OCPP version.
const allVersions = ""

// form asks for the parts of a filter.
type form struct {
	*huh.Form

	words, specs, version string
	tags                  []string
}

// matches reports whether the filter selects a story.
func (m *Model) matches(story *runner.SelectedStory) bool {
	version := m.request.OCPPVersion

	return (version == allVersions || story.AnyVersion || version == story.OCPPVersion) &&
		m.request.Filter.Match(story.Story)
}

// refilter brings the list up to date. The cursor stays on its story, or goes
// to the first one. Without a story in the list, none is selected.
func (m *Model) refilter() {
	m.visible = m.visible[:none]

	for index := range m.cfg.Stories {
		if m.matches(&m.cfg.Stories[index]) {
			m.visible = append(m.visible, m.cfg.Stories[index].Meta.ID)
		}
	}

	if len(m.visible) == none {
		m.selected = ""
	} else if !slices.Contains(m.visible, m.selected) {
		m.selected = m.visible[none]
	}

	m.pointAtSelected()
}

// pointAtSelected puts the cursor of the list on the selected story. The table
// keeps its cursor in the rows that it has, so it first needs as many rows as
// the list.
func (m *Model) pointAtSelected() {
	m.list.SetRows(make([]table.Row, len(m.visible)))
	m.list.SetCursor(max(none, slices.Index(m.visible, m.selected)))
}

// filterText returns the filter in words, or nothing without one.
func (m *Model) filterText() string {
	filter := m.request.Filter
	parts := []string{strings.Join(filter.Words, space)}

	for _, tag := range filter.Tags {
		parts = append(parts, "#"+tag)
	}

	for _, spec := range filter.Specs {
		parts = append(parts, "§"+spec)
	}

	if len(filter.IDs) > none {
		parts = append(parts, plural(len(filter.IDs), "id", "ids"))
	}

	if m.request.OCPPVersion != allVersions {
		parts = append(parts, m.request.OCPPVersion)
	}

	return strings.TrimSpace(strings.Join(parts, space))
}

// clearFilter shows every story again.
func (m *Model) clearFilter() tea.Cmd {
	m.request.Filter = runner.Filter{}
	m.request.OCPPVersion = allVersions
	m.search.Reset()
	m.refilter()

	return nil
}

// openSearch opens the field for words.
func (m *Model) openSearch() tea.Cmd {
	m.goTo(storiesPane)
	m.search.SetValue(strings.Join(m.request.Filter.Words, space))
	m.search.CursorEnd()

	return m.search.Focus()
}

// pressSearch takes a key of the field for words. The list follows it.
func (m *Model) pressSearch(msg tea.KeyPressMsg) tea.Cmd {
	var cmd tea.Cmd

	switch msg.String() {
	case escape:
		m.search.Reset()
		m.search.Blur()
	case enter:
		m.search.Blur()
	default:
		m.search, cmd = m.search.Update(msg)
	}

	m.request.Filter.Words = strings.Fields(m.search.Value())
	m.refilter()

	return cmd
}

// openForm opens the window with every part of the filter.
func (m *Model) openForm() tea.Cmd {
	const tagLines, formLines = 9, 24

	filter := m.request.Filter
	made := &form{
		words:   strings.Join(filter.Words, space),
		specs:   strings.Join(filter.Specs, space),
		version: m.request.OCPPVersion,
		tags:    slices.Clone(filter.Tags),
	}

	made.Form = huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Words").
			Description("In the name, the id, the tags, the section or the path.").
			Value(&made.words),
		huh.NewInput().Title("Section or use case").
			Description("Such as 5.13, K01, or K for the whole block.").
			Value(&made.specs),
		huh.NewSelect[string]().Title("OCPP version").Inline(true).
			Options(m.versionOptions()...).Value(&made.version),
		huh.NewMultiSelect[string]().Title("Tags").
			Description("A story must have all of them. / searches, space marks.").
			Options(m.tagOptions()...).Height(tagLines).Value(&made.tags),
	)).
		WithShowHelp(false).
		WithWidth(windowWidth - frameWidth).
		WithHeight(min(formLines, m.height-frameHeight)).
		WithTheme(huh.ThemeFunc(func(bool) *huh.Styles { return formStyles(&m.colors) }))
	m.form = made

	return made.Init()
}

// versionOptions returns the OCPP versions of the stories.
func (m *Model) versionOptions() []huh.Option[string] {
	counts := map[string]int{}
	for index := range m.cfg.Stories {
		counts[m.cfg.Stories[index].OCPPVersion]++
	}

	options := make([]huh.Option[string], none, len(counts)+1)
	options = append(options, huh.NewOption("all", allVersions))

	for _, version := range slices.Sorted(maps.Keys(counts)) {
		options = append(options, huh.NewOption(version, version))
	}

	return options
}

// tagOptions returns the tags of the stories, the most used one first.
func (m *Model) tagOptions() []huh.Option[string] {
	counts := map[string]int{}

	for index := range m.cfg.Stories {
		for _, tag := range m.cfg.Stories[index].Meta.Tags {
			counts[tag]++
		}
	}

	tags := slices.SortedFunc(maps.Keys(counts), func(one, other string) int {
		return cmp.Or(cmp.Compare(counts[other], counts[one]), cmp.Compare(one, other))
	})

	options := make([]huh.Option[string], len(tags))
	for index, tag := range tags {
		options[index] = huh.NewOption(fmt.Sprintf("%s (%d)", tag, counts[tag]), tag)
	}

	return options
}

// formStyles returns the look of the form.
func formStyles(colors *theme) *huh.Styles {
	styles := huh.ThemeCharm(colors.isDark)

	for _, fields := range []*huh.FieldStyles{&styles.Focused, &styles.Blurred} {
		fields.Title = colors.strong
		fields.Description = colors.faint
		fields.TextInput.Text = colors.plain
		fields.TextInput.Prompt = colors.faint
		fields.Option = colors.plain
		fields.UnselectedOption = colors.plain
		fields.SelectedOption = colors.title
		fields.SelectedPrefix = colors.title.SetString("■ ")
		fields.UnselectedPrefix = colors.faint.SetString("□ ")
	}

	styles.Focused.Base = styles.Focused.Base.BorderForeground(colors.accent)
	styles.Focused.Title = colors.title
	styles.Focused.MultiSelectSelector = colors.title.SetString(cursorMark + space)
	styles.Blurred.MultiSelectSelector = colors.title.SetString(gap)

	return styles
}

// passForm gives a message to the form, and takes its answer when the user
// ended it.
func (m *Model) passForm(msg tea.Msg) tea.Cmd {
	_, cmd := m.form.Update(msg) // the form changes in place

	if m.form.State != huh.StateCompleted {
		return cmd
	}

	m.request.Filter.Words = strings.Fields(m.form.words)
	m.request.Filter.Specs = strings.Fields(m.form.specs)
	m.request.Filter.Tags = m.form.tags
	m.request.OCPPVersion = m.form.version
	m.form = nil
	m.goTo(storiesPane)
	m.refilter()

	return nil
}

// panel draws the form.
func (f *form) panel(colors *theme) panel {
	return panel{
		title: "Filter", note: "enter goes on, esc closes",
		border: colors.accent,
		lines:  strings.Split(strings.TrimRight(f.View(), "\n"), "\n"),
	}
}
