// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"charm.land/fang/v2"
	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/ocpp16"
	"github.com/evcorehq/octane/pkg/keywords/ocpp201"
	"github.com/evcorehq/octane/pkg/keywords/ocpp21"
	"github.com/evcorehq/octane/pkg/keywords/primitive"
)

// version, commit, and date are injected at build time by goreleaser via
// -X main.version={{.Version}}, -X main.commit={{.Commit}}, and
// -X main.date={{.CommitDate}}. They fall back to safe defaults for local builds.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// globalFlagsT holds the parsed values of the persistent global flags
// declared on the root command. They are set by cobra's flag binding
// before any RunE function executes.
type globalFlagsT struct {
	configPath string
	verbose    bool
	noCache    bool
	cacheDir   string
}

// exitPanic is the sentinel value used by dieErrf to signal a controlled
// process exit through main's recover handler. Using panic/recover keeps
// os.Exit confined to func main() only, satisfying the revive deep-exit rule.
type exitPanic struct {
	code int
}

// newRootCmd constructs and returns the root cobra command with all
// persistent flags and subcommands wired up. Every invocation returns
// an independent command tree; there are no package-level command
// globals.
func newRootCmd() *cobra.Command {
	flags := &globalFlagsT{}

	cmd := &cobra.Command{
		Use:   "octane",
		Short: "OCTANE — OCPP conformance test runner",
		Long: `octane runs .story suites against a CSMS endpoint, validates
story files, and manages the content-addressed result cache.

Global flags apply to all subcommands. Use "octane help <command>"
for subcommand-specific documentation.`,
	}

	cmd.Version = fmt.Sprintf(
		"%s (commit %.7s, built %s)",
		version,
		commit,
		date,
	)

	persistentFlags := cmd.PersistentFlags()

	persistentFlags.StringVar(
		&flags.configPath,
		"config",
		"octane.yml",
		"path to octane.yml configuration file",
	)

	persistentFlags.BoolVarP(
		&flags.verbose,
		"verbose",
		"v",
		false,
		"enable verbose output",
	)

	persistentFlags.BoolVar(
		&flags.noCache,
		"no-cache",
		false,
		"bypass the result cache entirely",
	)

	persistentFlags.StringVar(
		&flags.cacheDir,
		"cache-dir",
		"",
		"override the cache directory (default: $XDG_CACHE_HOME/octane/cache)",
	)

	cmd.AddCommand(newRunCmd(flags))
	cmd.AddCommand(newListCmd(flags))
	cmd.AddCommand(newSkipCmd(flags))
	cmd.AddCommand(newAdapterCmd())
	cmd.AddCommand(newTUICmd(flags))
	cmd.AddCommand(newValidateCmd())
	cmd.AddCommand(newCompareCmd())
	cmd.AddCommand(newScoreCmd())
	cmd.AddCommand(newTrendCmd())
	cmd.AddCommand(newCacheCmd(flags))
	cmd.AddCommand(newCompletionCmd(cmd))
	cmd.AddCommand(newKeywordsCmd())
	cmd.AddCommand(newGenManPagesCmd(cmd))

	return cmd
}

// Execute runs the root cobra command. On error it panics with an
// exitPanic so that main's recover handler can call os.Exit with the
// correct exit code. It is the public entry point called from main.
func Execute() {
	registerKeywords()

	root := newRootCmd()

	code := exitCode(root, func() error {
		return fang.Execute(
			context.Background(),
			root,
			fang.WithoutVersion(),
			fang.WithoutCompletions(),
			fang.WithoutManpage(),
			fang.WithErrorHandler(printError),
		)
	})
	if code != exitcode.OK {
		dieErrf(code, "")
	}
}

// exitCode returns the exit code of execute, which runs root. An error before a
// command starts is a mistake on the command line.
func exitCode(root *cobra.Command, execute func() error) int {
	checkCommandNames(root)

	hasRun := false
	markRuns(root, &hasRun)

	switch err := execute(); {
	case err == nil:
		return exitcode.OK
	case hasRun:
		return exitcode.ToolError
	default:
		return exitcode.ConfigError
	}
}

// checkCommandNames makes each command that only holds others refuse a name
// that it does not know. Cobra prints its help instead, as a success.
func checkCommandNames(parent *cobra.Command) {
	for _, cmd := range parent.Commands() {
		checkCommandNames(cmd)

		if cmd.HasSubCommands() && !cmd.Runnable() {
			cmd.Args = cobra.NoArgs
			cmd.DisableFlagsInUseLine = true
			cmd.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
		}
	}
}

// markRuns makes each command below parent set hasRun when it starts, after
// cobra has checked the names, the flags and the arguments.
func markRuns(parent *cobra.Command, hasRun *bool) {
	for _, cmd := range parent.Commands() {
		markRuns(cmd, hasRun)

		if runE := cmd.RunE; runE != nil {
			cmd.RunE = func(cmd *cobra.Command, args []string) error {
				*hasRun = true

				return runE(cmd, args)
			}
		}
	}
}

// registerKeywords registers every keyword that a story can use.
func registerKeywords() {
	primitive.Register()
	lifecycle.Register()
	ocpp16.Register()
	ocpp201.Register()
	ocpp21.Register()
}

// printError writes an error on one line, so that a program can read it.
func printError(out io.Writer, styles fang.Styles, err error) {
	_, _ = fmt.Fprintln(out, styles.Program.Name.UnsetPadding().Render("octane:"), err)
}

// dieErrf prints a formatted error message to stderr and exits the
// process with the given exit code. It is the canonical way for
// RunE functions to report fatal errors without returning them
// through cobra (which would print an additional usage hint).
//
// Internally it panics with an exitPanic that main's recover handler
// catches, keeping os.Exit confined to func main() only
// (revive deep-exit rule).
func dieErrf(code int, format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stderr, format, args...)

	panic(exitPanic{code: code})
}
