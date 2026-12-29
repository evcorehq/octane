// SPDX-License-Identifier: MIT

// Package markdown writes report.md, a short report for the summary of a CI job
// or a comment on a pull request (ADR 0043). It lists the stories that did not
// pass. The other reports have the rest.
//
// A message can hold text of the CSMS. So each text that does not come from OCTANE
// is in a code span, where it can make no link, no image and no mention.
package markdown

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"

	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/score"
)

// The limits keep the report under the 65,536 characters of a GitHub comment.
const (
	maxStories = 25
	maxText    = 300
)

// Write writes rep to out as GitHub Flavored Markdown.
func Write(out io.Writer, rep *model.Report) error {
	var text bytes.Buffer

	writeHead(&text, rep)
	writeCounts(&text, rep)
	writeStories(&text, rep, "Failed", model.StatusFailed)
	writeStories(&text, rep, "Setup errors", model.OutcomeError)
	writeStories(&text, rep, "Skipped", model.StatusSkipped)
	writeRun(&text, rep)

	_, err := text.WriteTo(out)
	if err != nil {
		return fmt.Errorf("report: write Markdown: %w", err)
	}

	return nil
}

// writeHead writes the title, the result and the scores.
func writeHead(text *bytes.Buffer, rep *model.Report) {
	sum := rep.Summary

	fmt.Fprintf(text, "# OCTANE conformance report\n\n**%d of %d stories passed (%.1f%%).** ",
		sum.Passed, sum.Total, sum.PassRate)
	fmt.Fprintf(text, "Failed: %d. Setup errors: %d. Skipped: %d.\n", sum.Failures(), sum.Errors, sum.Skipped)

	if len(rep.Scores) == 0 {
		return
	}

	fmt.Fprintf(text, "\nOCTANE score of this run: **%d of 1000**, grade %s. "+
		"It is the mean of all areas of OCPP 1.6, 2.0.1 and 2.1. The score is no certification.\n\n", rep.Score, rep.Grade)

	for _, one := range rep.Scores {
		fmt.Fprintf(text, "- OCPP %s: %s, complete areas: %d of %d, stories: %d of %d\n",
			one.OCPPVersion, score.Percent(one.Score), one.AreasPassed, len(one.Areas), one.StoriesPassed, one.Stories)
	}
}

// writeCounts writes the table with the counts of each category.
func writeCounts(text *bytes.Buffer, rep *model.Report) {
	groups := rep.Groups()
	if len(groups) == 0 {
		return
	}

	text.WriteString("\n## Results\n\n")
	text.WriteString("| OCPP | Category | Passed | Failed | Setup errors | Skipped | Total |\n")
	text.WriteString("| --- | --- | ---: | ---: | ---: | ---: | ---: |\n")

	for _, group := range groups {
		sum := group.Summary
		fmt.Fprintf(text, "| %s | %s | %d | %d | %d | %d | %d |\n", group.OCPPVersion, group.Category,
			sum.Passed, sum.Failures(), sum.Errors, sum.Skipped, sum.Total)
	}
}

// writeStories writes the list of the stories with this outcome.
func writeStories(text *bytes.Buffer, rep *model.Report, title, outcome string) {
	var count int

	for _, story := range rep.Stories {
		if story.Outcome() != outcome {
			continue
		}

		if count == 0 {
			fmt.Fprintf(text, "\n## %s\n\n", title)
		}

		count++
		if count <= maxStories {
			writeStory(text, story)
		}
	}

	if count > maxStories {
		fmt.Fprintf(text, "\nNot shown: %d. The other reports have all stories.\n", count-maxStories)
	}
}

// writeStory writes one story of a list.
func writeStory(text *bytes.Buffer, story model.StoryReport) {
	fmt.Fprintf(text, "- %s, OCPP %s", code(story.Label()), story.OCPPVersion)

	if story.SpecRef != "" {
		fmt.Fprintf(text, ", %s", code(story.SpecRef))
	}

	if broken := story.Requirements(); len(broken) > 0 {
		fmt.Fprintf(text, ", broke %s", strings.Join(broken, ", "))
	}

	if reason := story.Reason(); reason != "" {
		fmt.Fprintf(text, "\\\n  %s", code(reason))
	}

	text.WriteByte('\n')
}

// writeRun writes the facts about the run.
func writeRun(text *bytes.Buffer, rep *model.Report) {
	text.WriteString("\n## Run\n\n")

	for _, fact := range []struct{ name, value string }{
		{"CSMS", rep.Target},
		{"Test suite", rep.Suite},
		{"Shard", rep.Shard},
		{"OCTANE", rep.OctaneVersion},
		{"Run id", rep.RunID},
		{"Started", rep.StartedAt.UTC().Format(time.RFC3339)},
		{"Finished", rep.FinishedAt.UTC().Format(time.RFC3339)},
		{"Duration", rep.Duration().String()},
	} {
		if fact.value != "" {
			fmt.Fprintf(text, "- %s: %s\n", fact.name, code(fact.value))
		}
	}

	fmt.Fprintf(text, "- Cache: hits %d, misses %d\n", rep.Summary.CacheHits, rep.Summary.CacheMisses)
}

// code returns text as a code span on one line. A text that is too long loses its
// end.
func code(text string) string {
	text = strings.Join(strings.FieldsFunc(text, func(char rune) bool {
		return unicode.IsSpace(char) || unicode.IsControl(char)
	}), " ")

	if runes := []rune(text); len(runes) > maxText {
		text = string(runes[:maxText]) + "…"
	}

	fence := "`"
	for strings.Contains(text, fence) {
		fence += "`"
	}

	if fence == "`" {
		return fence + text + fence
	}

	return fence + " " + text + " " + fence
}
