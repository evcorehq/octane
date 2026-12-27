// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/runner"
)

// failedFromFlag and storyFlag name the two flags that both give story ids.
const (
	failedFromFlag = "failed-from"
	storyFlag      = "story"
)

// reportSchema is the only version of octane.json.
const reportSchema = 1

var (
	// errNothingFailed is returned for a report in which no story failed.
	errNothingFailed = errors.New("no failed story in the report")

	// errNotReport is returned for a JSON file that is not a report.
	errNotReport = errors.New("not an octane.json with schemaVersion 1")
)

// filterFlagsT holds the flags that select stories (ADR 0033).
type filterFlagsT struct {
	stories    []string
	tags       []string
	specs      []string
	match      []string
	failedFrom string
}

// registerFilterFlags registers the flags that select stories.
func registerFilterFlags(cmd *cobra.Command, flags *filterFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringArrayVar(&flags.stories, storyFlag, nil,
		`only the story with this id; "*" stands for any text; may be repeated, for more stories`)
	cmdFlags.StringArrayVar(&flags.tags, "tag", nil,
		"only stories with this tag; may be repeated, a story must have all of them")
	cmdFlags.StringArrayVar(&flags.specs, "spec", nil,
		`only stories whose Spec-Ref names this section or use case, such as "5.13", "K01" or "K"; `+
			`may be repeated, for more sections`)
	cmdFlags.StringArrayVar(&flags.match, "match", nil,
		"only stories with these words in the name, id, tags, Spec-Ref or path")
	cmdFlags.StringVar(&flags.failedFrom, failedFromFlag, "",
		"only the stories that failed in this report, and those skipped because of them; "+
			"an octane.json, or a report directory, which gives its last run")
	cmd.MarkFlagsMutuallyExclusive(failedFromFlag, storyFlag)
}

// filter returns the filter that the flags describe. It returns
// [errNothingFailed] when --failed-from names a report without a failure.
func (f *filterFlagsT) filter() (runner.Filter, error) {
	filter := runner.Filter{
		IDs:   f.stories,
		Tags:  f.tags,
		Specs: f.specs,
		Words: strings.Fields(strings.Join(f.match, " ")),
	}

	if f.failedFrom == "" {
		return filter, nil
	}

	failed, err := failedStories(f.failedFrom)
	if err != nil {
		return runner.Filter{}, err
	}

	filter.IDs = failed

	return filter, nil
}

// mustFilter returns the filter of the flags. It exits with a configuration
// error for a report that it cannot read, and with success, after a message,
// when no story failed in the report.
func mustFilter(flags *filterFlagsT) runner.Filter {
	filter, err := flags.filter()
	if errors.Is(err, errNothingFailed) {
		dieErrf(exitcode.OK, "octane: %v\n", err)
	}

	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: --%s: %v\n", failedFromFlag, err)
	}

	return filter
}

// failedStories returns the ids of the stories that failed in the report at
// path, and of those that did not run because a prerequisite did not pass.
func failedStories(path string) ([]string, error) {
	report, err := parseReport(path)
	if err != nil {
		return nil, err
	}

	if report.Schema != reportSchema {
		return nil, fmt.Errorf("%w: %s", errNotReport, path)
	}

	var failed []string

	for _, story := range report.Stories {
		if story.Status == runner.StatusFailed.String() || story.Cause != "" {
			failed = append(failed, story.TestID)
		}
	}

	if len(failed) == 0 {
		return nil, fmt.Errorf("%w %s", errNothingFailed, path)
	}

	slices.Sort(failed)

	return slices.Compact(failed), nil
}

// reportFile returns the octane.json that path stands for: path itself, the
// one in the directory path, or the one of the last run below it.
func reportFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("read report: %w", err)
	}

	if !info.IsDir() {
		return path, nil
	}

	direct := filepath.Join(path, reportFileName)

	_, err = os.Stat(direct)
	if err == nil {
		return direct, nil
	}

	runs, err := reportsBelow(path)
	if err != nil {
		return "", err
	}

	if len(runs) == 0 {
		return direct, nil
	}

	return lastRun(runs), nil
}

// lastRun returns the report of the run that started last. A person can give the
// directory of a run another name, so the names do not tell. A file that is no
// report comes first.
func lastRun(files []string) string {
	started := make(map[string]time.Time, len(files))

	for _, file := range files {
		var report struct {
			StartedAt time.Time `json:"startedAt"`
		}

		data, err := os.ReadFile(filepath.Clean(file))
		if err == nil && json.Unmarshal(data, &report) == nil {
			started[file] = report.StartedAt
		}
	}

	return slices.MaxFunc(files, func(a, b string) int {
		return cmp.Or(started[a].Compare(started[b]), cmp.Compare(a, b))
	})
}

// reportsBelow returns the octane.json of each run in the directory dir.
func reportsBelow(dir string) ([]string, error) {
	// The pattern is below dir, since a name can have the characters of one.
	files, err := fs.Glob(os.DirFS(dir), "*/"+reportFileName)
	if err != nil {
		return nil, fmt.Errorf("find reports: %w", err)
	}

	for index, file := range files {
		files[index] = filepath.Join(dir, filepath.FromSlash(file))
	}

	return files, nil
}
