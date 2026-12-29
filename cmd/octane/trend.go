// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/cmd/octane/internal/trend"
	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/score"
)

const (
	// defaultTrendRuns is the number of runs that "octane trend" shows.
	defaultTrendRuns = 20

	// defaultTrendWidth is the width of the chart when out is no terminal.
	defaultTrendWidth = 100
)

var (
	errNoReport        = errors.New("no octane.json report in it")
	errManyConnections = errors.New("the reports are of more than one CSMS")
	errNegativeLast    = errors.New("--last: want 0 or more")
)

// trendFlagsT holds the flags of "octane trend".
type trendFlagsT struct {
	connection string
	last       int
	format     string
	// width is the width of the chart. 0 means that of the terminal.
	width int
}

// trendResult is the JSON output of "octane trend".
type trendResult struct {
	FormulaVersion int             `json:"formulaVersion"`
	Versions       []trend.Version `json:"versions"`
	// LeftOut holds the reports that name no Spec-Ref. An old version of octane
	// wrote them, or all their stories are helpers.
	LeftOut []string `json:"leftOut,omitempty"`
}

// newTrendCmd constructs and returns the "octane trend" subcommand.
func newTrendCmd() *cobra.Command {
	flags := &trendFlagsT{}

	cmd := &cobra.Command{
		Use:   "trend [report]...",
		Short: "Show how the results of a CSMS change from run to run",
		Long: `trend draws one bar for each run, for each OCPP version, with the oldest run at
the top. Each argument is an octane.json report, or a report directory, which
gives all its runs. Without an argument it reads "` + defaultReportDir + `".

A bar shows the last result of every story up to that run. So a run of a few
stories changes only these stories, and is no drop. "TODO" is the number of
stories that only a later run has.

  ` + trend.Legend + `

"SKIP" is a story that a person decided not to run ("octane skip"). It counts as
failed. "BLOCK" is a story that gave no answer: it cannot run
against this CSMS, a prerequisite failed, or the test setup is wrong.

"AREAS" is how many areas of the OCPP version passed, as "octane score" counts
them, for the results that the bar shows.

The reports must be of one CSMS. A report names the connection profile of its
run, and --connection takes the runs of one profile.

Exit codes: 0 when there is a chart; 64 for a wrong report or flag.`,
		Example: `  octane trend
  octane trend reports --last 0
  octane trend reports --connection csms-a --format json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				args = []string{defaultReportDir}
			}

			err := runTrend(cmd.OutOrStdout(), args, flags)
			if err != nil {
				dieErrf(exitcode.ConfigError, "octane: trend: %v\n", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&flags.connection, flagConnection, "",
		"only the runs with this connection profile, by path or by name")
	cmd.Flags().IntVar(&flags.last, "last", defaultTrendRuns,
		"how many runs to show for each OCPP version, the last ones; 0 shows all")
	cmd.Flags().StringVar(&flags.format, "format", formatText,
		`output format: "text" or "json"`)

	return cmd
}

// runTrend writes the trend of the reports at paths to out.
func runTrend(out io.Writer, paths []string, flags *trendFlagsT) error {
	if err := checkFormat(flags.format); err != nil {
		return err
	}

	if flags.last < 0 {
		return errNegativeLast
	}

	runs, leftOut, err := trendRuns(paths, flags.connection)
	if err != nil {
		return err
	}

	catalog, err := runner.Catalog()
	if err != nil {
		return err //nolint:wrapcheck // the caller names the command
	}

	versions, err := trend.Calculate(runs, catalog, flags.last)
	if err != nil {
		return err //nolint:wrapcheck // the caller names the command
	}

	if flags.format == formatJSON {
		return printJSON(out, trendResult{FormulaVersion: score.FormulaVersion, Versions: versions, LeftOut: leftOut})
	}

	return printTrend(out, versions, leftOut, cmp.Or(flags.width, terminalWidth(out), defaultTrendWidth))
}

// trendText returns the trend of the runs in a report directory as text.
func trendText(dir, connection string, width int) (string, error) {
	var text strings.Builder

	err := runTrend(&text, []string{dir}, &trendFlagsT{
		connection: connection, last: defaultTrendRuns, format: formatText, width: width,
	})

	return text.String(), err
}

// trendRuns reads the runs of the reports at paths, and returns the paths of
// the reports without a Spec-Ref. A run counts once, also when two paths give it.
func trendRuns(paths []string, connection string) ([]trend.Run, []string, error) {
	files, err := trendFiles(paths)
	if err != nil {
		return nil, nil, err
	}

	var (
		runs    []trend.Run
		leftOut []string
		names   []string
	)

	seen, want := map[string]bool{}, connectionName(connection)

	for _, file := range files {
		report, err := parseReport(file)
		if err != nil {
			return nil, nil, err
		}

		if seen[report.RunID] || (want != "" && report.Connection != want) {
			continue
		}

		seen[report.RunID] = true

		if !hasSpecRef(report.Stories) {
			leftOut = append(leftOut, file)

			continue
		}

		if report.Connection != "" && !slices.Contains(names, report.Connection) {
			names = append(names, report.Connection)
		}

		runs = append(runs, report.trendRun())
	}

	return runs, leftOut, oneConnection(names)
}

// oneConnection returns an error for the names of more than one connection
// profile.
func oneConnection(names []string) error {
	if len(names) <= 1 {
		return nil
	}

	slices.Sort(names)

	return fmt.Errorf("%w: choose one with --%s: %s",
		errManyConnections, flagConnection, strings.Join(names, ", "))
}

// trendRun returns the report as a trend reads it.
func (r *reportT) trendRun() trend.Run {
	run := trend.Run{ID: r.RunID, StartedAt: r.StartedAt, Results: make([]score.Result, len(r.Stories))}
	for index, story := range r.Stories {
		run.Results[index] = story.scored()
	}

	return run
}

// trendFiles returns the reports that paths stand for. A directory stands for
// all its runs.
func trendFiles(paths []string) ([]string, error) {
	var files []string

	for _, path := range paths {
		file, err := reportFile(path)
		if err != nil {
			return nil, err
		}

		// The report is path itself, or directly in it.
		if file == filepath.Clean(path) || file == path || filepath.Dir(file) == filepath.Clean(path) {
			_, err = os.Stat(file)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, errNoReport)
			}

			files = append(files, file)

			continue
		}

		runs, err := runDirs(path)
		if err != nil {
			return nil, err
		}

		files = append(files, runs...)
	}

	return files, nil
}

// connectionName returns the name of a connection profile, which the command
// line names by path or by name.
func connectionName(connection string) string {
	if connection == "" {
		return ""
	}

	return strings.TrimSuffix(filepath.Base(connection), connectionExt)
}

// printTrend writes the charts to out, at most width cells wide.
func printTrend(out io.Writer, versions []trend.Version, leftOut []string, width int) error {
	_, err := lipgloss.Fprint(out, trend.Paint(trend.Legend, paintSign), "\n\n")
	if err != nil {
		return fmt.Errorf("write trend: %w", err)
	}

	for _, version := range versions {
		err = printVersionTrend(out, version, width)
		if err != nil {
			return err
		}
	}

	if len(leftOut) > 0 {
		_, _ = fmt.Fprintf(out, "Reports without a Spec-Ref, left out: %d\n", len(leftOut))
	}

	return nil
}

// printVersionTrend writes the chart of one OCPP version to out.
func printVersionTrend(out io.Writer, version trend.Version, width int) error {
	const (
		day     = "2006-01-02"
		moment  = "01-02 15:04"
		numbers = 50 // the width of all columns without the bar
		minBar  = 10
		maxBar  = 40
	)

	first, last := version.Points[0], version.Points[len(version.Points)-1]
	bar := min(max(width-numbers-columnGap, minBar), maxBar)

	rows := make([][]string, len(version.Points))
	for index, point := range version.Points {
		rows[index] = []string{
			point.StartedAt.Format(moment),
			trend.Paint(point.Bar(bar), paintSign),
			strconv.Itoa(point.Passed), strconv.Itoa(point.Failed), strconv.Itoa(point.Skipped),
			strconv.Itoa(point.CannotRun), strconv.Itoa(point.NotRun),
			fmt.Sprintf("%d of %d", point.AreasPassed, point.Areas),
		}
	}

	_, _ = fmt.Fprintf(out, "OCPP %s   stories %d   runs %d of %d   %s to %s\n\n", version.OCPPVersion,
		version.Stories, len(version.Points), version.Runs, first.StartedAt.Format(day), last.StartedAt.Format(day))

	err := printTable(out, []string{"RUN", "", "PASS", "FAIL", "SKIP", "BLOCK", "TODO", areasColumn}, rows)
	if err != nil {
		return err
	}

	if len(version.Points) > 1 {
		_, _ = fmt.Fprintf(
			out,
			"\nFirst to last: passed %+d, failed %+d, skipped %+d, areas %+d\n",
			last.Passed-first.Passed,
			last.Failed-first.Failed,
			last.Skipped-first.Skipped,
			last.AreasPassed-first.AreasPassed,
		)
	}

	_, _ = fmt.Fprintln(out)

	return nil
}

// paintSign gives a part of a bar its color.
func paintSign(sign rune, row string) string {
	ink := lipgloss.NewStyle()

	switch sign {
	case trend.Passed:
		ink = ink.Foreground(lipgloss.Green)
	case trend.Failed:
		ink = ink.Foreground(lipgloss.Red)
	case trend.Skipped:
		ink = ink.Foreground(lipgloss.Yellow)
	default:
		ink = ink.Faint(true)
	}

	return ink.Render(row)
}
