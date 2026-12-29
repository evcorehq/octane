// SPDX-License-Identifier: MIT

// Package reportcsv writes report.csv, one row for each story, for a spreadsheet
// or another program (ADR 0043). Each row has the facts about its run, so the
// files of several runs and shards can be put together.
//
// The first row has the names of the columns. A cell that a spreadsheet could
// read as a formula is made plain text.
package reportcsv

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/report/model"
)

// separator is between the values of a list in one cell.
const separator = "; "

// column is one column of the file.
type column struct {
	name  string
	value func(rep *model.Report, story model.StoryReport) string
}

// columns returns the columns in their order. The names are those of octane.json,
// with "run" in front where a story has a field with the same name. A new column
// goes to the end, so that the position of the others does not change.
func columns() []column {
	return []column{
		{
			"schemaVersion",
			func(rep *model.Report, _ model.StoryReport) string { return strconv.Itoa(rep.SchemaVersion) },
		},
		{"octaneVersion", func(rep *model.Report, _ model.StoryReport) string { return rep.OctaneVersion }},
		{"runId", func(rep *model.Report, _ model.StoryReport) string { return rep.RunID }},
		{"suite", func(rep *model.Report, _ model.StoryReport) string { return rep.Suite }},
		{"target", func(rep *model.Report, _ model.StoryReport) string { return rep.Target }},
		{"shard", func(rep *model.Report, _ model.StoryReport) string { return rep.Shard }},
		{"runStartedAt", func(rep *model.Report, _ model.StoryReport) string { return timestamp(rep.StartedAt) }},
		{"runFinishedAt", func(rep *model.Report, _ model.StoryReport) string { return timestamp(rep.FinishedAt) }},
		{"runDurationMs", func(rep *model.Report, _ model.StoryReport) string { return millis(rep.Duration()) }},
		{"ocppVersion", func(_ *model.Report, story model.StoryReport) string { return story.OCPPVersion }},
		{"category", func(_ *model.Report, story model.StoryReport) string { return story.Category }},
		{"testId", func(_ *model.Report, story model.StoryReport) string { return story.TestID }},
		{"scope", func(_ *model.Report, story model.StoryReport) string { return story.Scope }},
		{"name", func(_ *model.Report, story model.StoryReport) string { return story.Name }},
		{"specRef", func(_ *model.Report, story model.StoryReport) string { return story.SpecRef }},
		{"tags", func(_ *model.Report, story model.StoryReport) string { return strings.Join(story.Tags, separator) }},
		{"status", func(_ *model.Report, story model.StoryReport) string { return story.Status }},
		{"failure", func(_ *model.Report, story model.StoryReport) string { return story.Failure }},
		{"reason", func(_ *model.Report, story model.StoryReport) string { return story.Reason() }},
		{"startedAt", func(_ *model.Report, story model.StoryReport) string { return timestamp(story.StartedAt) }},
		{"finishedAt", func(_ *model.Report, story model.StoryReport) string { return timestamp(story.FinishedAt) }},
		{"durationMs", func(_ *model.Report, story model.StoryReport) string { return millis(story.Duration()) }},
		{"cacheStatus", func(_ *model.Report, story model.StoryReport) string { return story.CacheStatus }},
		{"cause", func(_ *model.Report, story model.StoryReport) string { return story.Cause }},
		{"causeChain", func(_ *model.Report, story model.StoryReport) string {
			return strings.Join(story.CauseChain, separator)
		}},
		{"requirements", func(_ *model.Report, story model.StoryReport) string {
			return strings.Join(story.Requirements(), separator)
		}},
		{"findings", func(_ *model.Report, story model.StoryReport) string { return findings(story) }},
	}
}

// Write writes rep to out as CSV (RFC 4180, with a header).
func Write(out io.Writer, rep *model.Report) error {
	all := columns()
	rows := make([][]string, 1, 1+len(rep.Stories))

	for _, one := range all {
		rows[0] = append(rows[0], one.name)
	}

	for _, story := range rep.Stories {
		row := make([]string, len(all))
		for index, one := range all {
			row[index] = cell(one.value(rep, story))
		}

		rows = append(rows, row)
	}

	err := csv.NewWriter(out).WriteAll(rows)
	if err != nil {
		return fmt.Errorf("report: write CSV: %w", err)
	}

	return nil
}

// cell returns text as a spreadsheet shows it. A spreadsheet runs a cell as a
// formula when it starts with one of these characters, and a message can hold text
// of the CSMS. The apostrophe makes it text.
func cell(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		return "'" + text
	}

	return text
}

// findings returns all findings of a story, one on each line.
func findings(story model.StoryReport) string {
	lines := make([]string, len(story.Findings))
	for index, finding := range story.Findings {
		lines[index] = finding.Severity + ": " + finding.Message
	}

	return strings.Join(lines, "\n")
}

// timestamp writes a time in UTC.
func timestamp(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}

// millis writes a duration in milliseconds.
func millis(value time.Duration) string {
	return strconv.FormatInt(value.Milliseconds(), 10)
}
