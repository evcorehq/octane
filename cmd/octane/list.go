// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/runner"
)

const (
	// formatText and formatJSON are the values of --format.
	formatText = "text"
	formatJSON = "json"

	// columnGap is the space between two columns of a table.
	columnGap = 2
)

// listFlagsT holds the flags of "octane list".
type listFlagsT struct {
	filter      filterFlagsT
	ocppVersion string
	format      string
	tags        bool
}

// listedStory is one story in the JSON output of "octane list".
type listedStory struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	OCPPVersion string   `json:"ocppVersion"`
	SpecRef     string   `json:"specRef,omitempty"`
	Tags        []string `json:"tags"`
	Stations    int      `json:"stations"`
	Parameters  []string `json:"parameters,omitempty"`
	Depends     []string `json:"depends,omitempty"`
	Path        string   `json:"path"`
}

// listedTag is one tag in the JSON output of "octane list --tags".
type listedTag struct {
	Tag     string `json:"tag"`
	Stories int    `json:"stories"`
}

// newListCmd constructs and returns the "octane list" subcommand.
func newListCmd(globalFlags *globalFlagsT) *cobra.Command {
	flags := &listFlagsT{}

	cmd := &cobra.Command{
		Use:   "list [story-paths...]",
		Short: "List the stories that a filter selects",
		Long: `list prints the stories that "octane run" runs with the same paths and
filters. It runs nothing, and needs no CSMS.

A run also runs the prerequisites of these stories. The list leaves them
out, unless the filter selects them too.

Exit codes: 0, also when no story matches; 2 when a story cannot be read;
64 for a wrong flag or configuration.`,
		Example: `  octane list --tag reservation
  octane list scenarios --spec K01 --ocpp-version 2.1
  octane list --match "firmware update" --format json
  octane list --tags`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return listStories(cmd.OutOrStdout(), args, globalFlags, flags)
		},
	}

	registerFilterFlags(cmd, &flags.filter)
	cmd.Flags().StringVar(&flags.ocppVersion, "ocpp-version", "",
		`only stories for this OCPP version: "1.6", "2.0.1", "2.1", or "all"`)
	cmd.Flags().StringVar(&flags.format, "format", formatText,
		`output format: "text" or "json"`)
	cmd.Flags().BoolVar(&flags.tags, "tags", false,
		"print the tags of the stories, and how many stories have each one")

	return cmd
}

// checkFormat returns an error for an unknown value of --format.
func checkFormat(format string) error {
	if format != formatText && format != formatJSON {
		return fmt.Errorf("--format: got %q, want %q or %q", format, formatText, formatJSON)
	}

	return nil
}

// listStories is the RunE function of "octane list".
func listStories(
	out io.Writer,
	storyPaths []string,
	globalFlags *globalFlagsT,
	flags *listFlagsT,
) error {
	if err := checkFormat(flags.format); err != nil {
		dieErrf(exitcode.ConfigError, "octane: %v\n", err)
	}

	cfg, _ := loadRunConfig(globalFlags, &runFlagsT{ocppVersion: flags.ocppVersion})
	if len(storyPaths) == 0 {
		storyPaths = []string{cfg.StoriesDir}
	}

	stories, err := runner.Select(runner.Config{
		StoryPaths:  storyPaths,
		OCPPVersion: cfg.OCPPVersion,
		Filter:      mustFilter(&flags.filter),
	})
	if err != nil {
		return fmt.Errorf("list: %w", err)
	}

	if len(stories) == 0 {
		_, _ = fmt.Fprintf(os.Stderr, "octane: %s\n", noStoryMessage(storyPaths, cfg.OCPPVersion))
	}

	return printList(out, stories, flags)
}

// printList writes the stories, or their tags, in the format of the flags.
func printList(out io.Writer, stories []runner.SelectedStory, flags *listFlagsT) error {
	switch {
	case flags.tags && flags.format == formatJSON:
		return printJSON(out, countTags(stories))
	case flags.tags:
		return printTags(out, countTags(stories))
	case flags.format == formatJSON:
		return printJSON(out, describeStories(stories))
	default:
		return printStories(out, stories)
	}
}

// describeStories returns the stories as "octane list" prints them in JSON.
func describeStories(stories []runner.SelectedStory) []listedStory {
	listed := make([]listedStory, len(stories))

	for index, story := range stories {
		depends := make([]string, len(story.Meta.Depends))
		for position, dependency := range story.Meta.Depends {
			depends[position] = dependency.ID
		}

		listed[index] = listedStory{
			ID:          story.Meta.ID,
			Name:        story.Meta.Name,
			OCPPVersion: story.OCPPVersion,
			SpecRef:     specRef(story),
			Tags:        story.Meta.Tags,
			Stations:    story.Meta.Stations,
			Parameters:  story.Meta.Parameters,
			Depends:     depends,
			Path:        story.Path,
		}
	}

	return listed
}

// specRef returns the Spec-Ref of a story, or nothing for a helper.
func specRef(story runner.SelectedStory) string {
	if story.Meta.SpecRef == nil {
		return ""
	}

	return *story.Meta.SpecRef
}

// countTags returns the tags of the stories, the most used one first.
func countTags(stories []runner.SelectedStory) []listedTag {
	counts := map[string]int{}

	for _, story := range stories {
		for _, tag := range story.Meta.Tags {
			counts[tag]++
		}
	}

	tags := make([]listedTag, 0, len(counts))
	for _, tag := range slices.Sorted(maps.Keys(counts)) {
		tags = append(tags, listedTag{Tag: tag, Stories: counts[tag]})
	}

	slices.SortStableFunc(tags, func(a, b listedTag) int {
		return cmp.Compare(b.Stories, a.Stories)
	})

	return tags
}

// printJSON writes value to out as indented JSON.
func printJSON(out io.Writer, value any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(value)
	if err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}

	return nil
}

// printStories writes one line for each story to out.
func printStories(out io.Writer, stories []runner.SelectedStory) error {
	rows := make([][]string, len(stories))
	for index, story := range stories {
		rows[index] = []string{
			story.Meta.ID,
			story.OCPPVersion,
			strings.Join(story.Meta.Tags, ","),
			story.Meta.Name,
		}
	}

	return printTable(out, []string{"ID", "OCPP", "TAGS", "NAME"}, rows)
}

// printTags writes one line for each tag to out.
func printTags(out io.Writer, tags []listedTag) error {
	rows := make([][]string, len(tags))
	for index, tag := range tags {
		rows[index] = []string{tag.Tag, strconv.Itoa(tag.Stories)}
	}

	return printTable(out, []string{"TAG", "STORIES"}, rows)
}

// terminalWidth returns the width of the terminal that out writes to, or 0
// when it is no terminal.
func terminalWidth(out io.Writer) int {
	file, ok := out.(term.File)
	if !ok || !term.IsTerminal(file.Fd()) {
		return 0
	}

	width, _, err := term.GetSize(file.Fd())
	if err != nil {
		return 0
	}

	return width
}

// printTable writes a table without borders to out. On a terminal it has
// colours, and cuts the lines at its width. Without rows it writes nothing.
func printTable(out io.Writer, headers []string, rows [][]string) error {
	if len(rows) == 0 {
		return nil
	}

	header := lipgloss.NewStyle().Bold(true).PaddingRight(columnGap)
	cell := lipgloss.NewStyle().PaddingRight(columnGap)
	first := cell.Foreground(lipgloss.Cyan)

	text := table.New().
		Border(lipgloss.HiddenBorder()).
		BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).
		BorderHeader(false).BorderColumn(false).
		Wrap(false).
		StyleFunc(func(row, column int) lipgloss.Style {
			switch {
			case row == table.HeaderRow:
				return header
			case column == 0:
				return first
			default:
				return cell
			}
		}).
		Headers(headers...).
		Rows(rows...).
		String()

	lines := strings.Split(text, "\n")
	for index, line := range lines {
		lines[index] = strings.TrimRight(line, " ")
	}

	text = strings.Join(lines, "\n")
	if width := terminalWidth(out); width > 0 {
		text = lipgloss.NewStyle().MaxWidth(width).Render(text)
	}

	_, err := lipgloss.Fprintln(out, text)
	if err != nil {
		return fmt.Errorf("write table: %w", err)
	}

	return nil
}
