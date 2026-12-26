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
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/score"
)

// percent turns a share into a percentage.
const percent = 100

// scoreColumn is the name of the column with a score.
const scoreColumn = "SCORE"

var (
	errScopeForm = errors.New(`want <version>:<area>, such as "1.6:Reservation"`)
	errSameRun   = errors.New("two reports are of the same run")
	errOldReport = errors.New("the report names no Spec-Ref: run the stories again with this version of octane")
	errNoCases   = errors.New("the file lists no certificate")
)

// scoreFlagsT holds the flags of "octane score".
type scoreFlagsT struct {
	outOfScope   []string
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
		Long: `score gives a CSMS one score from 0 to 1000 for each OCPP version, and a
grade from A to E. Each argument is an octane.json report, or a report
directory. A directory with the reports of more runs gives its last run.
Give every run of the CSMS: a published score needs three.

The score goes from the stories to their use cases, from there to the areas
of the specification, and from there to the version. A weak area costs more
than in a plain mean, and the essential use cases count double.

A story that was skipped, or that failed because the test setup is wrong,
proves nothing and adds 0. "Could reach" is the score when all of them pass.
A story that a person decided to skip ("octane skip") counts as failed.
An area whose stories were all skipped is out of scope and does not count.

The range says where 95% of the scores are when the weights change by up to
50%. ADR 0034 has the formula.

The score is no certification.

Exit codes: 0 when there is a score, whatever it is; 64 for a wrong report,
file or flag.`,
		Example: `  octane score reports/run-1 reports/run-2 reports/run-3
  octane score reports --out-of-scope 1.6:Reservation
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

	cmd.Flags().StringArrayVar(&flags.outOfScope, "out-of-scope", nil,
		"area that the CSMS leaves out on purpose, as <version>:<area>; may be repeated")
	cmd.Flags().StringVar(&flags.certificates, "certificates", emptyFlagValue,
		"JSON file with the cases of each certificate and the stories that prove them")
	cmd.Flags().StringArrayVar(&flags.against, "against", nil,
		"report of another CSMS to compare with; may be repeated, once for each run")
	cmd.Flags().StringVar(&flags.format, "format", formatText,
		`output format: "text" or "json"`)

	return cmd
}

// runScore writes the score of the reports at paths to out.
func runScore(out io.Writer, paths []string, flags *scoreFlagsT) error {
	if flags.format != formatText && flags.format != formatJSON {
		return fmt.Errorf("--format: got %q, want %q or %q", flags.format, formatText, formatJSON)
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

	runs, err := loadRuns(paths)
	if err != nil {
		return result, err
	}

	result.Report, err = score.Calculate(runs, options)
	if err != nil || len(flags.against) == zeroIntDefault {
		return result, err //nolint:wrapcheck // the caller names the command
	}

	others, err := loadRuns(flags.against)
	if err != nil {
		return result, fmt.Errorf("--against: %w", err)
	}

	result.Rankings, err = score.Rank(runs, others, options.OutOfScope)
	if err != nil {
		return result, fmt.Errorf("--against: %w", err)
	}

	return result, nil
}

// scoreOptions returns the options that the flags ask for.
func scoreOptions(flags *scoreFlagsT) (score.Options, error) {
	var options score.Options

	for _, value := range flags.outOfScope {
		version, area, found := strings.Cut(value, ":")
		if !found {
			return options, fmt.Errorf("--out-of-scope %q: %w", value, errScopeForm)
		}

		options.OutOfScope = append(options.OutOfScope, score.Area{
			OCPPVersion: version, Name: strings.TrimSpace(area),
		})
	}

	if flags.certificates == emptyFlagValue {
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

	if len(file.Certificates) == zeroIntDefault {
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
	return slices.ContainsFunc(stories, func(s reportedStory) bool { return s.SpecRef != emptyFlagValue })
}

// scored returns the story as a score reads it.
func (s reportedStory) scored() score.Result {
	result := score.Result{
		ID:          s.TestID,
		OCPPVersion: s.OCPPVersion,
		SpecRef:     s.SpecRef,
		Outcome:     score.NotProven,
		Cached:      s.CacheStatus == runner.CacheHitPass.String() || s.CacheStatus == runner.CacheHitSkip.String(),
		Skipped:     s.Skip != nil,
	}

	switch {
	case s.Status == runner.StatusPassed.String():
		result.Outcome = score.Passed
	case s.Status == runner.StatusSkipped.String() && s.Failure == emptyFlagValue:
		result.Outcome = score.Absent
	case s.Status == runner.StatusFailed.String() && s.Failure != string(runner.FailureSetup):
		result.Outcome = score.Failed
	default:
	}

	return result
}

// printScore writes the result as text to out.
func printScore(out io.Writer, result scoreResult) error {
	for _, version := range result.Versions {
		err := printVersion(out, version)
		if err != nil {
			return err
		}
	}

	if result.Rankings != nil {
		printRankings(out, result.Rankings)
	}

	_, _ = fmt.Fprintf(out, "Formula version %d. The score is no certification.\n", result.FormulaVersion)

	return nil
}

// printVersion writes the score of one OCPP version to out.
func printVersion(out io.Writer, version score.VersionScore) error {
	scope, left := zeroIntDefault, []string{}

	rows := make([][]string, zeroIntDefault, len(version.Areas))
	for _, area := range version.Areas {
		if !area.InScope {
			left = append(left, area.Name)

			continue
		}

		scope++

		rows = append(rows, []string{
			"  " + area.Name, strconv.Itoa(area.Score), strconv.Itoa(area.CouldReach), strconv.Itoa(area.Stories),
		})
	}

	_, _ = fmt.Fprintf(out, "OCPP %s   %d   grade %s   could reach %d   scope %d of %d areas\n\n",
		version.OCPPVersion, version.Score, version.Grade, version.CouldReach, scope, len(version.Areas))

	err := printTable(out, []string{"  AREA", scoreColumn, "COULD REACH", "STORIES"}, rows)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(out)

	err = printCertificates(out, version.Certificates)
	if err != nil {
		return err
	}

	printNotes(out, version, left)

	return nil
}

// printCertificates writes a line for each certificate to out.
func printCertificates(out io.Writer, certificates []score.CertificateScore) error {
	if len(certificates) == zeroIntDefault {
		return nil
	}

	rows := make([][]string, len(certificates))
	for index, one := range certificates {
		value, ready := "-", "no"
		if one.Score != nil {
			value = strconv.Itoa(*one.Score)
		}

		if one.Ready {
			ready = "yes"
		}

		rows[index] = []string{"  " + one.Name, value, fmt.Sprintf("%d of %d", one.Passed, one.Mandatory), ready}
	}

	err := printTable(out, []string{"  CERTIFICATE", scoreColumn, "MANDATORY CASES", "READY"}, rows)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(out)

	return nil
}

// printNotes writes what the score of a version depends on to out.
func printNotes(out io.Writer, version score.VersionScore, left []string) {
	if len(left) > zeroIntDefault {
		_, _ = fmt.Fprintf(out, "  Out of scope: %s\n", strings.Join(left, ", "))
	}

	if len(version.EssentialNotPassed) > zeroIntDefault {
		_, _ = fmt.Fprintf(out, "  Essential stories that did not pass: %s\n",
			strings.Join(version.EssentialNotPassed, ", "))
	}

	if len(version.NotProven) > zeroIntDefault {
		_, _ = fmt.Fprintf(out, "  Not proven: %s\n", strings.Join(version.NotProven, ", "))
	}

	if len(version.Skipped) > zeroIntDefault {
		_, _ = fmt.Fprintf(out, "  Skipped on purpose, which counts as failed: %s\n",
			strings.Join(version.Skipped, ", "))
	}

	_, _ = fmt.Fprintf(out, "  From %d to %d when the weights change\n", version.Low, version.High)
	_, _ = fmt.Fprintf(out, "  Runs: %d. Stories: %d, set %s\n", version.Runs, version.Stories, version.StorySet)

	if version.Runs < score.PublishedRuns {
		_, _ = fmt.Fprintf(out, "  A score that you publish needs %d runs without the cache\n", score.PublishedRuns)
	}

	_, _ = fmt.Fprintln(out)
}

// printRankings writes which CSMS ranks higher to out.
func printRankings(out io.Writer, rankings []score.Ranking) {
	if len(rankings) == zeroIntDefault {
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

		_, _ = fmt.Fprintf(out, "Against the other CSMS, OCPP %s: %d and %d, %s\n",
			one.OCPPVersion, one.First, one.Second, verdict)
		_, _ = fmt.Fprintf(out, "  This one wins %.0f%% of the calculations and the other one %.0f%%\n",
			percent*one.FirstWins, percent*one.SecondWins)
		_, _ = fmt.Fprintf(out, "  Over the %d stories that both have in: %s\n\n",
			one.Stories, strings.Join(one.Areas, ", "))
	}
}
