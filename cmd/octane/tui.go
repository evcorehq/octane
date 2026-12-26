// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/evcorehq/octane/cmd/octane/internal/config"
	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/cmd/octane/internal/skips"
	"github.com/evcorehq/octane/cmd/octane/internal/tui"
	"github.com/evcorehq/octane/pkg/runner"
)

// newTUICmd constructs and returns the "octane tui" subcommand.
func newTUICmd(globalFlags *globalFlagsT) *cobra.Command {
	flags := &runFlagsT{}
	report := emptyFlagValue

	cmd := &cobra.Command{
		Use:   "tui [story-paths...]",
		Short: "Choose, run and watch stories on a full screen",
		Long: `tui opens a full screen that lists the stories. It filters them by words,
tags, section and OCPP version, runs them, and shows their steps and OCPP
messages while they run. It also opens the report of an earlier run.

The key x records the skip of a story, or of the marked ones, as "octane skip"
does: the story does not run, and counts as failed. x again takes it away.

It runs the stories as "octane run" does, and writes the same reports. The
key y copies the "octane run" command that does the same. Scripts, CI jobs and
agents use that command: tui needs a terminal.

The filter flags set the filter at the start. Without --csms-endpoint the
screen shows the stories and reports, and runs nothing.

Press ? for all keys. The keys of vim, the arrows and the mouse work.`,
		Example: `  octane tui scenarios --csms-endpoint ws://localhost:9210
  octane tui --tag reservation --csms-endpoint ws://localhost:9210
  octane tui --report reports/`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return openTUI(cmd, args, globalFlags, flags, report)
		},
	}

	registerFilterFlags(cmd, &flags.filter)
	registerRunExecutionFlags(cmd, flags)
	registerSkipsFlag(cmd, flags)
	registerRunConnectionFlag(cmd, flags)
	registerRunSecurityFlags(cmd, flags)
	registerRunValuesFlag(cmd, flags)
	registerRunCertificateFlags(cmd, flags)
	registerRunECDSAFlags(cmd, flags)
	registerRunFleetFlags(cmd, flags)
	registerRunReportFlags(cmd, flags)
	cmd.Flags().StringVar(&report, "report", emptyFlagValue,
		"show this report at the start: an octane.json, or a report directory, which gives its last run")

	return cmd
}

// openTUI is the RunE function of "octane tui".
func openTUI(
	cmd *cobra.Command,
	storyPaths []string,
	globalFlags *globalFlagsT,
	flags *runFlagsT,
	report string,
) error {
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		dieErrf(exitcode.ConfigError, "octane: tui needs a terminal; use \"octane run\" in a script\n")
	}

	mustConnection(cmd, flags)
	mustReportFormats(flags)

	cfg, shard := loadRunConfig(globalFlags, flags)
	if len(storyPaths) == zeroIntDefault {
		storyPaths = []string{cfg.StoriesDir}
	}

	base := newRunnerConfig(cfg, shard, storyPaths, globalFlags, flags)
	start := tui.Request{Filter: base.Filter, OCPPVersion: base.OCPPVersion, NoCache: base.NoCache}

	// The first selection only checks the filter and the version.
	_, err := runner.Select(base)
	base.Filter, base.OCPPVersion = runner.Filter{}, emptyFlagValue

	stories, allErr := runner.Select(base)

	err = cmp.Or(err, allErr)
	if err != nil {
		return fmt.Errorf("tui: %w", err)
	}

	// A log line would break the screen.
	slog.SetDefault(slog.New(slog.DiscardHandler))

	//nolint:wrapcheck // the error says that it is of the terminal interface
	return tui.Run(cmd.Context(), tui.Config{
		Stories: stories,
		Start:   start,
		Skips:   base.Skips,
		Skip: func(ids []string, reason string) (map[string]runner.Skip, error) {
			skip := runner.Skip{Reason: reason, By: auditor(emptyFlagValue), At: time.Now()}

			return changeSkips(flags, func(set skips.Set) {
				for _, id := range ids {
					set[id] = skip
				}
			})
		},
		Execute: func(ids []string) (map[string]runner.Skip, error) {
			return changeSkips(flags, func(set skips.Set) {
				for _, id := range ids {
					delete(set, id)
				}
			})
		},
		Endpoint: withoutPassword(base.CSMSEndpoint),
		Run:      tuiRunner(base, flags),
		Command: func(request tui.Request) string {
			return runCommand(cmd, storyPaths, cfg, request)
		},
		Reports: func() ([]string, error) { return reportFiles(flags.reportDir) },
		Open:    loadReport,
		Score:   scoreText,
		Trend: func(width int) (string, error) {
			return trendText(flags.reportDir, flags.connection, width)
		},
		Report: report,
	}, os.Stdin, os.Stdout)
}

// changeSkips changes the recorded skips in their file. It reads the file first,
// since "octane skip" may have changed it.
func changeSkips(flags *runFlagsT, change func(skips.Set)) (skips.Set, error) {
	path, err := skipsPath(flags.skipsFile, flags.connection)
	if err != nil {
		return nil, err
	}

	set, err := skips.LoadOrEmpty(path)
	if err != nil {
		return nil, err //nolint:wrapcheck // it names the file
	}

	change(set)

	return set, set.Save(path) //nolint:wrapcheck // it names the file
}

// tuiRunner returns the function that runs the stories of a request with the
// settings of base, as "octane run" does.
func tuiRunner(
	base runner.Config,
	flags *runFlagsT,
) func(context.Context, tui.Request, func(runner.Event)) (string, error) {
	return func(ctx context.Context, request tui.Request, observe func(runner.Event)) (string, error) {
		cfg := base
		cfg.Filter = request.Filter
		cfg.OCPPVersion = request.OCPPVersion
		cfg.NoCache = request.NoCache
		cfg.Skips = request.Skips
		cfg.Observe = observe

		result, err := runner.Run(ctx, cfg)
		if err != nil {
			return emptyFlagValue, fmt.Errorf("run: %w", err)
		}

		return writeReports(result, flags)
	}
}

// replacedFlags are the flags that a request of the TUI sets itself, and those
// that "octane run" does not have.
var replacedFlags = []string{
	storyFlag, "tag", "spec", "match", failedFromFlag, "ocpp-version", "no-cache", "report",
}

// runCommand returns the "octane run" command for a request.
func runCommand(cmd *cobra.Command, storyPaths []string, cfg config.Config, request tui.Request) string {
	words := []string{"octane", "run"}
	for _, path := range storyPaths {
		words = append(words, quote(path))
	}

	cmd.Flags().Visit(func(flag *pflag.Flag) {
		if !slices.Contains(replacedFlags, flag.Name) {
			words = append(words, flagWords(flag)...)
		}
	})

	filter := request.Filter
	words = append(words, repeated(storyFlag, filter.IDs)...)
	words = append(words, repeated("tag", filter.Tags)...)
	words = append(words, repeated("spec", filter.Specs)...)

	if len(filter.Words) > zeroIntDefault {
		words = append(words, "--match", quote(strings.Join(filter.Words, " ")))
	}

	if request.OCPPVersion != emptyFlagValue {
		words = append(words, "--ocpp-version", request.OCPPVersion)
	} else if cfg.OCPPVersion != emptyFlagValue {
		words = append(words, "--ocpp-version", allVersions)
	}

	if request.NoCache {
		words = append(words, "--no-cache")
	}

	return strings.Join(words, " ")
}

// flagWords returns a flag with its value, as words of a shell.
func flagWords(flag *pflag.Flag) []string {
	if values, isList := flag.Value.(pflag.SliceValue); isList {
		return repeated(flag.Name, values.GetSlice())
	}

	if flag.Value.Type() == "bool" {
		return []string{"--" + flag.Name + "=" + flag.Value.String()}
	}

	return repeated(flag.Name, []string{flag.Value.String()})
}

// repeated returns a flag once for each value.
func repeated(name string, values []string) []string {
	const wordsOfFlag = 2

	words := make([]string, zeroIntDefault, wordsOfFlag*len(values))
	for _, value := range values {
		words = append(words, "--"+name, quote(value))
	}

	return words
}

// quote returns text as one word of a shell.
func quote(text string) string {
	const plain = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./:=,@%+"

	if text != emptyFlagValue && strings.Trim(text, plain) == emptyFlagValue {
		return text
	}

	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// reportFiles returns the octane.json files below a report directory, the
// last run first.
func reportFiles(dir string) ([]string, error) {
	if dir == emptyFlagValue {
		return nil, nil
	}

	files, err := filepath.Glob(filepath.Join(dir, "*", reportFileName))
	if err != nil {
		return nil, fmt.Errorf("find reports: %w", err)
	}

	runs := make([]string, len(files))
	for index, file := range files {
		runs[index] = filepath.Dir(file)
	}

	// A run id starts with the time of the run.
	slices.Sort(runs)
	slices.Reverse(runs)

	return runs, nil
}

// withoutPassword returns the address of the CSMS without its password.
func withoutPassword(endpoint string) string {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "a CSMS"
	}

	return parsed.Redacted()
}
