// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/runner"
)

// failedFromFlag and storyFlag name the two flags that both give story ids.
const (
	failedFromFlag = "failed-from"
	storyFlag      = "story"
)

// errNothingFailed is returned for a report in which no story failed.
var errNothingFailed = errors.New("no failed story in the report")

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
	cmdFlags.StringVar(&flags.failedFrom, failedFromFlag, emptyFlagValue,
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

	if f.failedFrom == emptyFlagValue {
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

// reportedStories is the part of an octane.json that --failed-from reads.
type reportedStories struct {
	Stories []reportedStory `json:"stories"`
}

// reportedStory is one story of a report.
type reportedStory struct {
	TestID string `json:"testId"`
	Status string `json:"status"`
	Cause  string `json:"cause"`
}

// failedStories returns the ids of the stories that failed in the report at
// path, and of those that did not run because a prerequisite did not pass.
func failedStories(path string) ([]string, error) {
	data, err := readReport(path)
	if err != nil {
		return nil, err
	}

	var report reportedStories

	err = json.Unmarshal(data, &report)
	if err != nil {
		return nil, fmt.Errorf("read report %s: %w", path, err)
	}

	var failed []string

	for _, story := range report.Stories {
		if story.Status == runner.StatusFailed.String() || story.Cause != emptyFlagValue {
			failed = append(failed, story.TestID)
		}
	}

	if len(failed) == zeroIntDefault {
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
		return emptyFlagValue, fmt.Errorf("read report: %w", err)
	}

	if !info.IsDir() {
		return path, nil
	}

	direct := filepath.Join(path, reportFileName)

	_, err = os.Stat(direct)
	if err == nil {
		return direct, nil
	}

	// A run id starts with the time of the run, so the last name is the last
	// run.
	runs, err := filepath.Glob(filepath.Join(path, "*", reportFileName))
	if err != nil {
		return emptyFlagValue, fmt.Errorf("read report: %w", err)
	}

	if len(runs) == zeroIntDefault {
		return direct, nil
	}

	return slices.Max(runs), nil
}
