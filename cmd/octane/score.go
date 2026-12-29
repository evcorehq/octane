// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/score"
)

// scoreColumn is the name of the column with a score.
const scoreColumn = "SCORE"

// perPercent is how many points of a score one percent has.
const perPercent = 10.0

var (
	errSameRun   = errors.New("two reports are of the same run")
	errOldReport = errors.New("the report names no Spec-Ref: run the stories again with this version of octane")
	errNoCases   = errors.New("the file lists no certificate")
)

// scoreFlagsT holds the flags of "octane score".
type scoreFlagsT struct {
	certificates string
	against      []string
	format       string
}

// scoreResult is the JSON output of "octane score".
type scoreResult struct {
	score.Report

	Rankings []score.Ranking `json:"rankings,omitempty"`
}

// newScoreCmd constructs and returns the "octane score" subcommand.
func newScoreCmd() *cobra.Command {
	flags := &scoreFlagsT{}

	cmd := &cobra.Command{
		Use:   "score <report>...",
		Short: "Rate a CSMS from its run reports",
		Long: `score gives a CSMS one score from 0 to 1000, and a grade from A to E:

  area  = (stories that passed / all stories of the area) / (other stories + 1)
  score = 1000 x the mean of all areas of OCPP 1.6, 2.0.1 and 2.1

A story counts as passed when it passed in every run. One that was skipped, or that
no report has, is one of the other stories. So only a CSMS that
passes every story of every version gets 1000.

Each argument is an octane.json report, or a report directory. A directory with
the reports of more runs gives its last run. Give the runs of all OCPP versions.
A published score needs three runs of each story.

A story that could not run, or that failed because the test setup is wrong, is
"not proven". "Could be" is the number of complete areas when they pass. A story that a person
decided to skip ("octane skip") counts as failed.

The score is no certification.

Exit codes: 0 when there is a score, whatever it is; 64 for a wrong report,
file or flag.`,
		Example: `  octane score reports/run-1 reports/run-2 reports/run-3
  octane score reports/csms-a --against reports/csms-b
  octane score reports --certificates certificates.json --format json`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			err := runScore(cmd.OutOrStdout(), args, flags)
			if err != nil {
				dieErrf(exitcode.ConfigError, "octane: score: %v\n", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&flags.certificates, "certificates", "",
		"JSON file with the cases of each certificate and the stories that prove them")
	cmd.Flags().StringArrayVar(&flags.against, "against", nil,
		"report of another CSMS to compare with; may be repeated, once for each run")
	cmd.Flags().StringVar(&flags.format, "format", formatText,
		`output format: "text" or "json"`)

	return cmd
}

// runScore writes the score of the reports at paths to out.
func runScore(out io.Writer, paths []string, flags *scoreFlagsT) error {
	if err := checkFormat(flags.format); err != nil {
		return err
	}

	result, err := calculateScore(paths, flags)
	if err != nil {
		return err
	}

	if flags.format == formatJSON {
		return printJSON(out, result)
	}

	return printScore(out, result)
}

// scoreText returns the score of the report at path as text.
func scoreText(path string) (string, error) {
	var text strings.Builder

	err := runScore(&text, []string{path}, &scoreFlagsT{format: formatText})

	return text.String(), err
}

// calculateScore returns the score of the reports at paths, and compares it
// with the CSMS that the flags name.
func calculateScore(paths []string, flags *scoreFlagsT) (scoreResult, error) {
	var result scoreResult

	options, err := scoreOptions(flags)
	if err != nil {
		return result, err
	}

	options.Catalog, err = runner.Catalog()
	if err != nil {
		return result, err //nolint:wrapcheck // the caller names the command
	}

	runs, err := loadRuns(paths)
	if err != nil {
		return result, err
	}

	result.Report, err = score.Calculate(runs, options)
	if err != nil || len(flags.against) == 0 {
		return result, err //nolint:wrapcheck // the caller names the command
	}

	others, err := loadRuns(flags.against)
	if err != nil {
		return result, fmt.Errorf("--against: %w", err)
	}

	result.Rankings, err = score.Rank(runs, others)
	if err != nil {
		return result, fmt.Errorf("--against: %w", err)
	}

	return result, nil
}

// scoreOptions returns the options that the flags ask for.
func scoreOptions(flags *scoreFlagsT) (score.Options, error) {
	var options score.Options

	if flags.certificates == "" {
		return options, nil
	}

	data, err := os.ReadFile(filepath.Clean(flags.certificates))
	if err != nil {
		return options, fmt.Errorf("--certificates: %w", err)
	}

	var file struct {
		Certificates []score.Certificate `json:"certificates"`
	}

	err = json.Unmarshal(data, &file)
	if err != nil {
		return options, fmt.Errorf("--certificates %s: %w", flags.certificates, err)
	}

	if len(file.Certificates) == 0 {
		return options, fmt.Errorf("--certificates %s: %w", flags.certificates, errNoCases)
	}

	options.Certificates = file.Certificates

	return options, nil
}

// loadRuns reads one run from each report.
func loadRuns(paths []string) ([]score.Run, error) {
	runs := make([]score.Run, len(paths))
	seen := map[string]bool{}

	for index, path := range paths {
		report, err := parseReport(path)
		if err != nil {
			return nil, err
		}

		if seen[report.RunID] {
			return nil, fmt.Errorf("%s: %w: %s", path, errSameRun, report.RunID)
		}

		seen[report.RunID] = true

		if !hasSpecRef(report.Stories) {
			return nil, fmt.Errorf("%s: %w", path, errOldReport)
		}

		for _, story := range report.Stories {
			runs[index] = append(runs[index], story.scored())
		}
	}

	return runs, nil
}

// hasSpecRef tells whether a story names its section of the specification.
func hasSpecRef(stories []reportedStory) bool {
	return slices.ContainsFunc(stories, func(s reportedStory) bool { return s.SpecRef != "" })
}

// scored returns the story as a score reads it.
func (s reportedStory) scored() score.Result {
	return score.Result{
		ID:          s.TestID,
		OCPPVersion: s.OCPPVersion,
		SpecRef:     s.SpecRef,
		Outcome:     score.OutcomeOf(s.Status, s.Failure),
		Cached:      s.CacheStatus == runner.CacheHitPass.String(),
		Skipped:     s.Skip != nil,
	}
}

// notRatedText introduces the stories that a score leaves out.
const notRatedText = "Not rated, because the Spec-Ref names no known section"

// printScore writes the result as text to out.
func printScore(out io.Writer, result scoreResult) error {
	_, _ = fmt.Fprintf(out, "OCTANE score %d of 1000   grade %s   areas complete %d of %d\n\n",
		result.Score, result.Grade, result.AreasPassed, result.Areas)

	for _, version := range result.Versions {
		err := printVersion(out, version)
		if err != nil {
			return err
		}
	}

	if len(result.NoResults) > 0 {
		_, _ = fmt.Fprintf(out, "No results, counted as 0: OCPP %s\n\n", strings.Join(result.NoResults, ", OCPP "))
	}

	if len(result.NotRated) > 0 {
		_, _ = fmt.Fprintf(out, "%s: %s\n\n", notRatedText, strings.Join(result.NotRated, ", "))
	}

	if result.Rankings != nil {
		printRankings(out, result.Rankings)
	}

	_, _ = fmt.Fprintf(out, "Formula version %d. The score is no certification.\n", result.FormulaVersion)

	return nil
}

// printVersion writes the areas of one OCPP version to out.
func printVersion(out io.Writer, version score.VersionScore) error {
	rows := make([][]string, len(version.Areas))
	for index, area := range version.Areas {
		rows[index] = []string{
			"  " + area.Name,
			score.Percent(area.Score),
			fmt.Sprintf("%d of %d", area.StoriesPassed, area.Stories),
		}
	}

	_, _ = fmt.Fprintf(
		out,
		"OCPP %s   %s   grade %s   areas complete %d of %d, could be %d   stories passed %d of %d\n\n",
		version.OCPPVersion,
		score.Percent(version.Score),
		version.Grade,
		version.AreasPassed,
		len(version.Areas),
		version.AreasCouldPass,
		version.StoriesPassed,
		version.Stories,
	)

	err := printTable(out, []string{"  AREA", scoreColumn, "STORIES PASSED"}, rows)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(out)

	err = printCertificates(out, version.Certificates)
	if err != nil {
		return err
	}

	printNotes(out, version)

	return nil
}

// yesNo returns the words of a table for true and false.
func yesNo() map[bool]string {
	return map[bool]string{true: "yes", false: "no"}
}

// printCertificates writes a line for each certificate to out.
func printCertificates(out io.Writer, certificates []score.CertificateScore) error {
	if len(certificates) == 0 {
		return nil
	}

	rows := make([][]string, len(certificates))
	for index, one := range certificates {
		rows[index] = []string{"  " + one.Name, fmt.Sprintf("%d of %d", one.Passed, one.Mandatory), yesNo()[one.Ready]}
	}

	err := printTable(out, []string{"  CERTIFICATE", "MANDATORY CASES", "READY"}, rows)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(out)

	return nil
}

// printNotes writes what the score of a version depends on to out.
func printNotes(out io.Writer, version score.VersionScore) {
	if len(version.NotRun) > 0 {
		_, _ = fmt.Fprintf(out, "  Stories that did not run: %d\n", len(version.NotRun))
	}

	essential := slices.DeleteFunc(slices.Clone(version.EssentialNotPassed), func(id string) bool {
		return slices.Contains(version.NotRun, id)
	})
	if len(essential) > 0 {
		_, _ = fmt.Fprintf(out, "  Essential stories that did not pass: %s\n", strings.Join(essential, ", "))
	}

	if len(version.NotProven) > 0 {
		_, _ = fmt.Fprintf(out, "  Not proven: %s\n", strings.Join(version.NotProven, ", "))
	}

	if len(version.Skipped) > 0 {
		_, _ = fmt.Fprintf(out, "  Skipped on purpose, which counts as failed: %s\n",
			strings.Join(version.Skipped, ", "))
	}

	if len(version.NotRated) > 0 {
		_, _ = fmt.Fprintf(out, "  %s: %s\n", notRatedText,
			strings.Join(version.NotRated, ", "))
	}

	_, _ = fmt.Fprintf(out, "  Runs: %d. Stories: %d, set %s\n", version.Runs, version.Stories, version.StorySet)

	if version.Runs < score.PublishedRuns {
		_, _ = fmt.Fprintf(out, "  A score that you publish needs %d runs without the cache\n", score.PublishedRuns)
	}

	_, _ = fmt.Fprintln(out)
}

// printRankings writes which CSMS ranks higher to out.
func printRankings(out io.Writer, rankings []score.Ranking) {
	if len(rankings) == 0 {
		_, _ = fmt.Fprintln(out, "The two CSMSs share no story, so there is nothing to compare.")
	}

	for _, one := range rankings {
		var verdict string

		switch one.Winner {
		case score.WinnerFirst:
			verdict = "this CSMS ranks higher"
		case score.WinnerSecond:
			verdict = "the other CSMS ranks higher"
		case score.Tie:
			verdict = "a tie"
		default:
		}

		_, _ = fmt.Fprintf(out, "Against the other CSMS, OCPP %s: %s\n", one.OCPPVersion, verdict)
		_, _ = fmt.Fprintf(out, "  Score: %s and %s. Stories passed: %d and %d of %d\n",
			score.Percent(one.First.Score), score.Percent(one.Second.Score),
			one.First.StoriesPassed, one.Second.StoriesPassed, one.Stories)
		_, _ = fmt.Fprintf(out, "  Over the stories that both have in: %s\n\n", strings.Join(one.Areas, ", "))
	}
}
