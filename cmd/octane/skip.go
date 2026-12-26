// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/user"
	"reflect"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/cmd/octane/internal/skips"
	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/story/ast"
)

const (
	// flagSkips and flagIgnoreSkips are the flags for recorded skips.
	flagSkips       = "skips"
	flagIgnoreSkips = "ignore-skips"
)

// errNoFilter is returned by "octane skip add" and "octane skip remove" when
// nothing says which stories they mean.
var errNoFilter = errors.New(`name the stories with --story, --tag, --spec, --match or --failed-from`)

// skipFlagsT holds the flags of the "octane skip" commands.
type skipFlagsT struct {
	filter      filterFlagsT
	ocppVersion string
	connection  string
	file        string
	reason      string
	by          string
	format      string
}

// listedSkip is one recorded skip in the JSON output of "octane skip list".
type listedSkip struct {
	Story  string     `json:"story"`
	Reason string     `json:"reason,omitempty"`
	By     string     `json:"by,omitempty"`
	At     *time.Time `json:"at,omitempty"`
}

// newSkipCmd constructs and returns the "octane skip" subcommand group.
func newSkipCmd(globalFlags *globalFlagsT) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skip",
		Short: "Record which stories not to run",
		Long: `skip records the decision not to run a story, for example because the CSMS
is known to fail it. "octane run" and "octane tui" then do not run the story,
and it counts as failed: a skip never makes a result better.

The decisions are in a YAML file, with a reason, a name and a date. With
--connection the file stands beside the connection profile, so each CSMS has
its own: connections/citrineos.skips.yaml for connections/citrineos.yaml.
Without it the file is octane-skips.yaml. Keep it in version control.`,
	}

	cmd.AddCommand(newSkipAddCmd(globalFlags))
	cmd.AddCommand(newSkipRemoveCmd(globalFlags))
	cmd.AddCommand(newSkipListCmd())

	return cmd
}

// newSkipAddCmd constructs the "octane skip add" subcommand.
func newSkipAddCmd(globalFlags *globalFlagsT) *cobra.Command {
	flags := &skipFlagsT{}

	cmd := &cobra.Command{
		Use:   "add [story-paths...]",
		Short: "Do not run these stories, and count them as failed",
		Long: `add records a skip for each story that the filter selects. The paths and
filters are those of "octane list". A story that has a skip gets the new
reason, name and date.

Exit codes: 0 when the skips are recorded; 64 when no story matches, or for a
wrong flag or file.`,
		Example: `  octane skip add --story reserve_now_accepted --reason "not built yet"
  octane skip add --tag reservation --connection citrineos --reason "no reservations"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := addSkips(cmd.OutOrStdout(), args, globalFlags, flags)
			if err != nil {
				dieErrf(exitcode.ConfigError, "octane: skip add: %v\n", err)
			}

			return nil
		},
	}

	registerSkipFilterFlags(cmd, flags)
	cmd.Flags().StringVar(&flags.reason, "reason", emptyFlagValue, "why the stories do not run")
	cmd.Flags().
		StringVar(&flags.by, "by", emptyFlagValue, "who decided (default: the name of the user of this computer)")

	return cmd
}

// newSkipRemoveCmd constructs the "octane skip remove" subcommand.
func newSkipRemoveCmd(globalFlags *globalFlagsT) *cobra.Command {
	flags := &skipFlagsT{}

	cmd := &cobra.Command{
		Use:   "remove [story-paths...]",
		Short: "Run these stories again",
		Long: `remove takes away the skips of the stories that the filter selects, so they
run again. --story also finds a skip whose story no longer exists.

Exit codes: 0, also when no skip matches; 64 for a wrong flag or file.`,
		Example: `  octane skip remove --story reserve_now_accepted
  octane skip remove --story '*' --connection citrineos`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := removeSkips(cmd.OutOrStdout(), args, globalFlags, flags)
			if err != nil {
				dieErrf(exitcode.ConfigError, "octane: skip remove: %v\n", err)
			}

			return nil
		},
	}

	registerSkipFilterFlags(cmd, flags)

	return cmd
}

// newSkipListCmd constructs the "octane skip list" subcommand.
func newSkipListCmd() *cobra.Command {
	flags := &skipFlagsT{}

	cmd := &cobra.Command{
		Use:   "list",
		Short: "Print the recorded skips",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			err := listSkips(cmd.OutOrStdout(), flags)
			if err != nil {
				dieErrf(exitcode.ConfigError, "octane: skip list: %v\n", err)
			}

			return nil
		},
	}

	registerSkipFileFlags(cmd, flags)
	cmd.Flags().StringVar(&flags.format, "format", formatText, `output format: "text" or "json"`)

	return cmd
}

// registerSkipFileFlags registers the flags that name the file.
func registerSkipFileFlags(cmd *cobra.Command, flags *skipFlagsT) {
	cmd.Flags().StringVar(&flags.connection, flagConnection, emptyFlagValue,
		`connection profile of the CSMS, by path or by name in "connections/"; the skips stand beside it`)
	cmd.Flags().StringVar(&flags.file, flagSkips, emptyFlagValue,
		"file with the skips, in place of the one that --connection gives")
}

// registerSkipFilterFlags registers the flags that name the file and select
// stories.
func registerSkipFilterFlags(cmd *cobra.Command, flags *skipFlagsT) {
	registerFilterFlags(cmd, &flags.filter)
	registerSkipFileFlags(cmd, flags)
	cmd.Flags().StringVar(&flags.ocppVersion, "ocpp-version", emptyFlagValue,
		`only stories for this OCPP version: "1.6", "2.0.1", "2.1", or "all"`)
}

// registerRunSkipFlags registers the flags of "octane run" for recorded skips.
func registerRunSkipFlags(cmd *cobra.Command, flags *runFlagsT) {
	registerSkipsFlag(cmd, flags)
	cmd.Flags().BoolVar(&flags.ignoreSkips, flagIgnoreSkips, false,
		"run the stories with a recorded skip too")
	cmd.MarkFlagsMutuallyExclusive(flagSkips, flagIgnoreSkips)
}

// registerSkipsFlag registers the flag for the file with the recorded skips.
func registerSkipsFlag(cmd *cobra.Command, flags *runFlagsT) {
	cmd.Flags().StringVar(&flags.skipsFile, flagSkips, emptyFlagValue,
		`file with the recorded skips of "octane skip" (default: beside the connection profile, or `+
			skips.DefaultFile+`)`)
}

// skipsPath returns the path of the file with the skips: file when it is set,
// or else the one for the connection profile.
func skipsPath(file, connection string) (string, error) {
	if file != emptyFlagValue || connection == emptyFlagValue {
		return orDefault(file), nil
	}

	profile, err := findConnection(connection)
	if err != nil {
		return emptyFlagValue, fmt.Errorf("--%s: %w", flagConnection, err)
	}

	return skips.PathFor(profile), nil
}

// orDefault returns file, or the default one when it is empty.
func orDefault(file string) string {
	if file == emptyFlagValue {
		return skips.DefaultFile
	}

	return file
}

// mustSkips returns the recorded skips for a run, and tells on stderr that
// there are any. It exits with a configuration error for a file that it cannot
// read, and when --skips names a file that does not exist.
func mustSkips(flags *runFlagsT) skips.Set {
	if flags.ignoreSkips {
		return nil
	}

	path, err := skipsPath(flags.skipsFile, flags.connection)
	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: %v\n", err)
	}

	load := skips.LoadOrEmpty
	if flags.skipsFile != emptyFlagValue {
		load = skips.Load
	}

	set, err := load(path)
	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: %v\n", err)
	}

	if len(set) > zeroIntDefault {
		_, _ = fmt.Fprintf(os.Stderr, "octane: %s holds %s; a skip counts as failed\n",
			path, countStories(len(set), "skipped story", "skipped stories"))
	}

	return set
}

// countStories returns a number with its noun.
func countStories(number int, one, more string) string {
	if number == exactlyOneArg {
		return "1 " + one
	}

	return fmt.Sprintf("%d %s", number, more)
}

// addSkips is the RunE function of "octane skip add".
func addSkips(out io.Writer, storyPaths []string, globalFlags *globalFlagsT, flags *skipFlagsT) error {
	filter, err := skipFilter(flags)
	if err != nil {
		return err
	}

	stories, version, storyPaths, err := skipStories(storyPaths, globalFlags, flags)
	if err != nil {
		return err
	}

	path, set, err := openSkips(flags)
	if err != nil {
		return err
	}

	skip := runner.Skip{Reason: flags.reason, By: auditor(flags.by), At: time.Now()}
	added := zeroIntDefault

	for _, story := range stories {
		if filter.Match(story.Story) {
			set[story.Meta.ID] = skip
			added++
		}
	}

	if added == zeroIntDefault {
		return errors.New(noStoryMessage(storyPaths, version)) //nolint:err113 // the text of the run command
	}

	err = set.Save(path)
	if err != nil {
		return err //nolint:wrapcheck // it names the file
	}

	_, _ = fmt.Fprintf(out, "%s in %s\n", countStories(added, "story skipped", "stories skipped"), path)

	if more := countBlocked(stories, set); more > zeroIntDefault {
		_, _ = fmt.Fprintf(out, "%s on a skipped story, and will not run\n",
			countStories(more, "more story depends", "more stories depend"))
	}

	return nil
}

// removeSkips is the RunE function of "octane skip remove".
func removeSkips(out io.Writer, storyPaths []string, globalFlags *globalFlagsT, flags *skipFlagsT) error {
	filter, err := skipFilter(flags)
	if err != nil {
		return err
	}

	path, set, err := openSkips(flags)
	if err != nil {
		return err
	}

	found, err := storiesToRemove(set, filter, storyPaths, globalFlags, flags)
	if err != nil {
		return err
	}

	before := len(set)

	maps.DeleteFunc(set, func(id string, _ runner.Skip) bool {
		return found[id] != nil && filter.Match(found[id])
	})

	removed := before - len(set)
	if removed > zeroIntDefault {
		err = set.Save(path)
		if err != nil {
			return err //nolint:wrapcheck // it names the file
		}
	}

	_, _ = fmt.Fprintf(out, "%s again, %d still skipped in %s\n",
		countStories(removed, "story runs", "stories run"), len(set), path)

	return nil
}

// storiesToRemove returns the stories that "octane skip remove" looks at, by id.
// Ids need no story files, so --story alone also finds a skip whose story is
// gone, or is not in the directory of the configuration.
func storiesToRemove(
	set skips.Set,
	filter runner.Filter,
	storyPaths []string,
	globalFlags *globalFlagsT,
	flags *skipFlagsT,
) (map[string]*ast.Story, error) {
	found := map[string]*ast.Story{}
	hasOnlyIDs := reflect.DeepEqual(filter, runner.Filter{IDs: filter.IDs})

	if hasOnlyIDs && len(storyPaths) == zeroIntDefault && flags.ocppVersion == emptyFlagValue {
		for id := range set {
			found[id] = &ast.Story{Meta: ast.Meta{ID: id}}
		}

		return found, nil
	}

	stories, _, _, err := skipStories(storyPaths, globalFlags, flags)
	if err != nil {
		return nil, err
	}

	for _, story := range stories {
		found[story.Meta.ID] = story.Story
	}

	return found, nil
}

// listSkips is the RunE function of "octane skip list".
func listSkips(out io.Writer, flags *skipFlagsT) error {
	if flags.format != formatText && flags.format != formatJSON {
		return fmt.Errorf("--format: got %q, want %q or %q", flags.format, formatText, formatJSON)
	}

	path, set, err := openSkips(flags)
	if err != nil {
		return err
	}

	listed := make([]listedSkip, zeroIntDefault, len(set))
	rows := make([][]string, zeroIntDefault, len(set))

	for _, id := range slices.Sorted(maps.Keys(set)) {
		skip := set[id]
		one := listedSkip{Story: id, Reason: skip.Reason, By: skip.By}
		date := emptyFlagValue

		if !skip.At.IsZero() {
			one.At = &skip.At
			date = skip.At.UTC().Format(time.DateOnly)
		}

		listed = append(listed, one)
		rows = append(rows, []string{id, date, skip.By, skip.Reason})
	}

	if flags.format == formatJSON {
		return printJSON(out, listed)
	}

	if len(set) == zeroIntDefault {
		_, _ = fmt.Fprintf(os.Stderr, "octane: no skip in %s\n", path)
	}

	return printTable(out, []string{"STORY", "DATE", "BY", "REASON"}, rows)
}

// skipFilter returns the filter of the flags. Without one it returns
// [errNoFilter], so that a short command never takes every story.
func skipFilter(flags *skipFlagsT) (runner.Filter, error) {
	filter, err := flags.filter.filter()
	if err != nil {
		return filter, fmt.Errorf("--%s: %w", failedFromFlag, err)
	}

	if filter.IsZero() {
		return filter, errNoFilter
	}

	return filter, nil
}

// skipStories returns every story below the paths, with the OCPP version and
// the paths that the configuration gives when the command line has none.
func skipStories(
	storyPaths []string,
	globalFlags *globalFlagsT,
	flags *skipFlagsT,
) (stories []runner.SelectedStory, version string, paths []string, err error) {
	cfg, _ := loadRunConfig(globalFlags, &runFlagsT{ocppVersion: flags.ocppVersion})
	if len(storyPaths) == zeroIntDefault {
		storyPaths = []string{cfg.StoriesDir}
	}

	stories, err = runner.Select(runner.Config{StoryPaths: storyPaths, OCPPVersion: cfg.OCPPVersion})
	if err != nil {
		return nil, emptyFlagValue, nil, fmt.Errorf("read the stories: %w", err)
	}

	return stories, cfg.OCPPVersion, storyPaths, nil
}

// openSkips returns the file that the flags name, and its skips.
func openSkips(flags *skipFlagsT) (string, skips.Set, error) {
	path, err := skipsPath(flags.file, flags.connection)
	if err != nil {
		return emptyFlagValue, nil, err
	}

	set, err := skips.LoadOrEmpty(path)

	return path, set, err //nolint:wrapcheck // it names the file
}

// auditor returns name, or the name of the user of this computer.
func auditor(name string) string {
	if name != emptyFlagValue {
		return name
	}

	current, err := user.Current()
	if err != nil {
		return emptyFlagValue
	}

	if current.Name != emptyFlagValue {
		return current.Name
	}

	return current.Username
}

// countBlocked returns how many stories have no skip and need one that has.
func countBlocked(stories []runner.SelectedStory, set skips.Set) int {
	depends := map[string][]ast.Dependency{}
	for _, story := range stories {
		depends[story.Meta.ID] = story.Meta.Depends
	}

	var needsSkipped func(id string, seen map[string]bool) bool

	needsSkipped = func(id string, seen map[string]bool) bool {
		if seen[id] {
			return false
		}

		seen[id] = true

		return slices.ContainsFunc(depends[id], func(one ast.Dependency) bool {
			_, skipped := set[one.ID]

			return skipped || needsSkipped(one.ID, seen)
		})
	}

	blocked := zeroIntDefault

	for id := range depends {
		if _, skipped := set[id]; !skipped && needsSkipped(id, map[string]bool{}) {
			blocked++
		}
	}

	return blocked
}
