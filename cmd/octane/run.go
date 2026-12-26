// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/config"
	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/fleet"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/report"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// Errors of parseShard.
var (
	errShardBadFormat  = errors.New("expected format N/M (e.g. \"1/4\")")
	errShardTotalRange = errors.New("shard total must be >= 1")
	errShardIndexRange = errors.New("shard index out of range")
)

// runFlagsT holds the parsed values of the flags specific to the
// "octane run" subcommand.
type runFlagsT struct {
	// filter holds the flags that select stories (ADR 0033).
	filter filterFlagsT

	maxParallel        int
	shard              string
	ocppVersion        string
	lockTimeout        time.Duration
	noWait             bool
	insecureSkipVerify bool
	failOn             string
	reportDir          string
	reportFormats      []string
	progress           string
	noTraceOnPass      bool
	csmsEndpoint       string
	controlEndpoint    string
	fleetEndpoint      string
	fleetCSMSEndpoint  string

	// Settings for security profiles (ADR 0027).
	csmsBasicAuthEndpoint string
	csmsTLSEndpoint       string
	csmsCAFile            string

	// Settings for security profile 3 (ADR 0028).
	csmsClientCertificateEndpoint string

	csmsTLSECDSAEndpoint               string
	csmsClientCertificateECDSAEndpoint string
	stationCertFile                    string
	stationKeyFile                     string
	stationExpiredCertFile             string
	stationOtherCertFile               string

	// connection names the connection profile (ADR 0035). The profile can name
	// the environment variables of the two secrets.
	connection         string
	controlTokenEnv    string
	stationPasswordEnv string

	// valuesFile holds the values of the run (ADR 0031).
	valuesFile string

	// skipsFile holds the recorded skips (ADR 0038), and ignoreSkips runs
	// those stories too.
	skipsFile   string
	ignoreSkips bool

	params []string

	// changed tells that a flag is on the command line. It is nil for a command
	// without the flags of a run.
	changed func(name string) bool
}

// isGiven tells that the flag is on the command line.
func (f *runFlagsT) isGiven(name string) bool {
	return f.changed != nil && f.changed(name)
}

// Flags whose zero value also replaces the one of octane.yml.
const (
	flagMaxParallel        = "max-parallel"
	flagLockTimeout        = "lock-timeout"
	flagInsecureSkipVerify = "insecure-skip-verify"
)

const (
	// allVersions is the OCPP version that stands for every version. It
	// overrides the one of octane.yml.
	allVersions = "all"

	// defaultReportDir is the default value for the --report-dir flag.
	defaultReportDir = "reports/"

	// controlTokenEnv names the environment variable that holds the
	// bearer token for the control adapter (ADR 0021).
	controlTokenEnv = "OCTANE_CONTROL_TOKEN"
)

// newRunCmd constructs and returns the "octane run" subcommand.
// globalFlags is the parent global-flags struct populated by cobra before
// RunE executes.
func newRunCmd(globalFlags *globalFlagsT) *cobra.Command {
	flags := &runFlagsT{}

	cmd := &cobra.Command{
		Use:   "run [story-paths...]",
		Short: "Run .story conformance test suites",
		Long: `Run discovers and executes .story files against a CSMS endpoint.

Story paths may be files or directories. When no paths are given,
octane searches the stories_dir configured in octane.yml (default:
"scenarios").

The filter flags --story, --tag, --spec, --match and --failed-from select
stories. A story must match all of them. The prerequisites of a selected
story run too. Use "octane list" with the same flags to see the selection.
A filter that selects no story ends with exit code 64.

A story that "octane skip" marked does not run, and counts as failed. Give
--ignore-skips to run it.

Sharding splits the story set across CI workers:
  --shard 1/4   run the first quarter of stories
  --shard 2/4   run the second quarter, etc.`,
		Example: `  octane run scenarios/v16 --csms-endpoint ws://localhost:9210
  octane run --tag reservation --csms-endpoint ws://localhost:9210
  octane run --connection citrineos --tag reservation
  octane run --failed-from reports/ --csms-endpoint ws://localhost:9210`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runStories(cmd, args, globalFlags, flags)
		},
	}

	registerRunFlags(cmd, flags)

	return cmd
}

// registerRunFlags adds all "octane run" subcommand flags to cmd and
// binds their values into flags.
func registerRunFlags(cmd *cobra.Command, flags *runFlagsT) {
	registerStoryRunFlags(cmd, flags)
	registerIgnoreSkipsFlag(cmd, flags)
	registerRunOutputFlags(cmd, flags)
}

// registerStoryRunFlags adds the flags that "octane run" and "octane tui"
// share.
func registerStoryRunFlags(cmd *cobra.Command, flags *runFlagsT) {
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
}

// registerRunExecutionFlags registers the execution-control flags for
// "octane run": parallelism, sharding, OCPP version, lock timeout, and
// TLS settings.
func registerRunExecutionFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()
	flags.changed = cmdFlags.Changed

	cmdFlags.IntVar(
		&flags.maxParallel,
		flagMaxParallel,
		0,
		"maximum number of stories to run concurrently",
	)

	cmdFlags.StringVar(
		&flags.shard,
		"shard",
		"",
		`shard index in "N/M" format (e.g. "1/4" for the first of four shards)`,
	)

	cmdFlags.StringVar(
		&flags.ocppVersion,
		"ocpp-version",
		"",
		`restrict run to stories declaring this OCPP version: "1.6", "2.0.1", "2.1", or "all"`,
	)

	cmdFlags.DurationVar(
		&flags.lockTimeout,
		flagLockTimeout,
		0,
		"maximum wait time to acquire a cache lock (default: 60s)",
	)

	cmdFlags.BoolVar(
		&flags.noWait,
		"no-wait",
		false,
		"fail immediately when a cache lock is busy instead of waiting",
	)

	cmdFlags.BoolVar(
		&flags.insecureSkipVerify,
		flagInsecureSkipVerify,
		false,
		"disable TLS certificate verification (WARNING: insecure)",
	)

	cmdFlags.StringVar(
		&flags.csmsEndpoint,
		flagCSMSEndpoint,
		"",
		`base WebSocket URL of the CSMS under test (e.g. "ws://localhost:9210")`,
	)

	cmdFlags.StringVar(
		&flags.controlEndpoint,
		flagControlEndpoint,
		"",
		`base URL of the control adapter for operator steps (ADR 0021); `+
			`bearer token from `+controlTokenEnv,
	)

	cmdFlags.StringArrayVar(
		&flags.params,
		"param",
		nil,
		`story parameter override in name=value form; may be repeated`,
	)
}

// registerRunFleetFlags registers the flags of a fleet of virtual stations
// (ADR 0032).
func registerRunFleetFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.fleetEndpoint,
		"fleet-endpoint",
		"",
		`host and port of a "vevse serve --backend docker" that runs fleets of stations (ADR 0032); `+
			`turns the cache off`,
	)

	cmdFlags.StringVar(
		&flags.fleetCSMSEndpoint,
		"fleet-csms-endpoint",
		"",
		`base WebSocket URL of the CSMS as the stations of a fleet see it, `+
			`e.g. "ws://host.docker.internal:9210/" (default: --csms-endpoint)`,
	)
}

// registerRunOutputFlags registers the output and reporting flags for
// "octane run": fail-on threshold and progress.
func registerRunOutputFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.failOn,
		"fail-on",
		"",
		`exit with failure when reached: "any" (default) or "major"`,
	)

	cmdFlags.StringVar(
		&flags.progress,
		"progress",
		"",
		`watch the run on stdout: "text" for a line when a story ends, `+
			`"json" for one JSON object for each event, step and OCPP message`,
	)
}

// registerRunReportFlags registers the flags of the reports: their directory
// and the trace settings.
func registerRunReportFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.reportDir,
		"report-dir",
		defaultReportDir,
		"directory in which per-run report subdirectories are written",
	)

	cmdFlags.StringSliceVar(
		&flags.reportFormats,
		"report-format",
		report.DefaultFormats(),
		"reports to write, separated by commas: "+formatNames()+`, or "all"; octane.json is always written (ADR 0043)`,
	)

	cmdFlags.BoolVar(
		&flags.noTraceOnPass,
		"no-trace-on-pass",
		false,
		"omit wire-trace data from reports for stories that passed",
	)
}

// runStories is the RunE function for "octane run". It loads
// configuration, resolves flags over the config, builds a
// runner.Config, and delegates to runner.Run.
func runStories(
	cmd *cobra.Command,
	storyPaths []string,
	globalFlags *globalFlagsT,
	flags *runFlagsT,
) error {
	mustConnection(cmd, flags)
	mustReportFormats(flags)

	cfg, shard := loadRunConfig(globalFlags, flags)

	if len(storyPaths) == 0 {
		storyPaths = []string{cfg.StoriesDir}
	}

	runnerCfg := newRunnerConfig(cfg, shard, storyPaths, globalFlags, flags)
	runnerCfg.Observe = newProgress(os.Stdout, flags.progress)

	// The first Ctrl-C stops the run in order: the story that runs ends its
	// Teardown, and the report is written. The second one kills the program.
	ctx, restore := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer restore()

	context.AfterFunc(ctx, restore)

	result, runErr := runner.Run(ctx, runnerCfg)
	if errors.Is(runErr, runner.ErrNoStorySelected) {
		dieErrf(exitcode.ConfigError, "octane: %s\n", noStoryMessage(storyPaths, cfg.OCPPVersion))
	}

	if runErr != nil {
		dieErrf(exitcode.ToolError, "octane: run error: %v\n", runErr)
	}

	reportDir, err := writeReports(result, flags)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "octane: %v\n", err)
	}

	printRunEnd(result, reportDir, flags.progress)

	if ctx.Err() != nil {
		dieErrf(exitcode.ToolError, "octane: the run was stopped before all stories ran\n")
	}

	if result.Summary.Failed > 0 {
		dieErrf(exitcode.TestFailed, "")
	}

	if err != nil {
		dieErrf(exitcode.ToolError, "")
	}

	return nil
}

// newRunnerConfig returns the configuration of a run for the flags, without an
// observer. It exits with a configuration error for a wrong flag.
func newRunnerConfig(
	cfg config.Config,
	shard shardSpec,
	storyPaths []string,
	globalFlags *globalFlagsT,
	flags *runFlagsT,
) runner.Config {
	return runner.Config{
		StoryPaths:         storyPaths,
		MaxParallel:        cfg.MaxParallel,
		LockTimeout:        cfg.LockTimeout,
		NoWait:             flags.noWait || cfg.LockTimeout == 0,
		Filter:             mustFilter(&flags.filter),
		ShardIndex:         shard.index,
		ShardTotal:         shard.total,
		CacheDir:           cfg.CacheDir,
		NoCache:            globalFlags.noCache,
		OctaneVersion:      version + " " + commit,
		NoTraceOnPass:      flags.noTraceOnPass,
		OCPPVersion:        cfg.OCPPVersion,
		InsecureSkipVerify: cfg.InsecureSkipVerify,
		CSMSEndpoint:       flags.csmsEndpoint,
		Control:            newControlClient(flags),
		Fleet:              newFleetClient(flags),
		Security:           mustSecurity(flags),
		Values:             mustValues(flags.valuesFile),
		Skips:              mustSkips(flags),
		Parameters:         cfg.Parameters,
	}
}

// loadRunConfig loads, applies env vars, and overrides the config, then
// parses the shard flag. On any error it calls dieErrf (which panics) so
// the caller never receives invalid values. It returns the effective config
// and a zero shardSpec when sharding is disabled.
func loadRunConfig(
	globalFlags *globalFlagsT,
	flags *runFlagsT,
) (config.Config, shardSpec) {
	cfg := applyRunFlagOverrides(mustConfig(globalFlags), globalFlags, flags)

	if cfg.InsecureSkipVerify {
		_, _ = fmt.Fprintln(
			os.Stderr,
			"WARNING: --insecure-skip-verify is set;"+
				" TLS certificate verification is disabled",
		)
	}

	if _, isKnown := api.ParseOCPPVersion(cfg.OCPPVersion); !isKnown && cfg.OCPPVersion != "" {
		dieErrf(
			exitcode.ConfigError,
			"octane: unknown OCPP version %q, want 1.6, 2.0.1, 2.1 or %s\n",
			cfg.OCPPVersion, allVersions,
		)
	}

	shard, shardErr := parseShard(flags.shard)
	if shardErr != nil {
		dieErrf(
			exitcode.ConfigError,
			"octane: invalid --shard value: %v\n",
			shardErr,
		)
	}

	return cfg, shard
}

// mustConfig returns the config of octane.yml and the environment. It exits
// with a configuration error for a wrong file.
func mustConfig(globalFlags *globalFlagsT) config.Config {
	cfg, err := config.Load(globalFlags.configPath)
	if err != nil {
		dieErrf(
			exitcode.ConfigError,
			"octane: %q: config error: %v\n",
			globalFlags.configPath,
			err,
		)
	}

	return config.ApplyEnv(cfg)
}

// printRunSummary writes the one-line result summary to stdout.
func printRunSummary(summary runner.Summary) {
	_, _ = fmt.Fprintf(
		os.Stdout,
		"passed=%d failed=%d skipped=%d cache-hits=%d\n",
		summary.Passed,
		summary.Failed,
		summary.Skipped,
		summary.CacheHits,
	)
}

// printRunEnd writes the counts of the run and the directory of its reports
// to stdout: as text, or as a last event for --progress json.
func printRunEnd(result *runner.RunResult, reportDir, progress string) {
	if progress != formatJSON {
		printRunSummary(result.Summary)

		if reportDir != "" {
			_, _ = fmt.Fprintf(os.Stdout, "report-dir=%s\n", reportDir)
		}

		return
	}

	if reportDir != "" {
		writeProgressEvent(os.Stdout, progressEvent{
			Event:     "report-written",
			Time:      result.FinishedAt,
			RunID:     result.RunID,
			ReportDir: reportDir,
		})
	}
}

// writeReports writes the reports of a run when a report dir is configured, and
// returns the directory of this run.
func writeReports(result *runner.RunResult, flags *runFlagsT) (string, error) {
	if flags.reportDir == "" {
		return "", nil
	}

	formats, err := report.Select(flags.reportFormats)
	if err != nil {
		return "", fmt.Errorf("--report-format: %w", err)
	}

	rep := model.FromRunner(result, model.Options{
		OctaneVersion: version,
		Connection:    connectionName(flags.connection),
		Endpoint:      flags.csmsEndpoint,
		Shard:         flags.shard,
		NoTraceOnPass: flags.noTraceOnPass,
	})
	reportPath := filepath.Join(flags.reportDir, result.RunID)

	err = report.WriteFiles(reportPath, rep, formats)
	if err != nil {
		return "", fmt.Errorf("write reports: %w", err)
	}

	return reportPath, nil
}

// formatNames returns the names of the report formats, for a help text.
func formatNames() string {
	formats := report.Formats()
	names := make([]string, len(formats))

	for index, format := range formats {
		names[index] = format.Name
	}

	return strings.Join(names, ", ")
}

// mustReportFormats exits with a configuration error for an unknown report
// format, so that a run does not end without the report that the user wants.
func mustReportFormats(flags *runFlagsT) {
	_, err := report.Select(flags.reportFormats)
	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: --report-format: %v\n", err)
	}
}

// applyRunFlagOverrides returns cfg with the values of the flags on the
// command line. An empty text means that the operator did not set the flag.
func applyRunFlagOverrides(
	cfg config.Config,
	globalFlags *globalFlagsT,
	flags *runFlagsT,
) config.Config {
	cfg.OCPPVersion = cmp.Or(flags.ocppVersion, cfg.OCPPVersion)
	cfg.FailOn = cmp.Or(flags.failOn, cfg.FailOn)
	cfg.CacheDir = cmp.Or(globalFlags.cacheDir, cfg.CacheDir)

	if flags.isGiven(flagMaxParallel) {
		cfg.MaxParallel = flags.maxParallel
	}

	if flags.isGiven(flagLockTimeout) {
		cfg.LockTimeout = flags.lockTimeout
	}

	if flags.isGiven(flagInsecureSkipVerify) {
		cfg.InsecureSkipVerify = flags.insecureSkipVerify
	}

	overrides, err := parseParameterOverrides(flags.params)
	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: invalid --param value: %v\n", err)
	}

	if cfg.Parameters == nil {
		cfg.Parameters = overrides
	}

	maps.Copy(cfg.Parameters, overrides)

	if cfg.OCPPVersion == allVersions {
		cfg.OCPPVersion = ""
	}

	return cfg
}

// noStoryMessage says where a filter found no story. The paths and the version
// often come from octane.yml, so a person may not expect them.
func noStoryMessage(storyPaths []string, ocppVersion string) string {
	where := "in " + strings.Join(storyPaths, " ")
	if ocppVersion != "" {
		where += " for OCPP " + ocppVersion + ` (use "--ocpp-version all" for every version)`
	}

	return runner.ErrNoStorySelected.Error() + " " + where
}

func parseParameterOverrides(values []string) (map[string]string, error) {
	params := make(map[string]string, len(values))

	for _, raw := range values {
		name, value, ok := strings.Cut(raw, "=")
		if !ok || name == "" {
			return nil, fmt.Errorf("got %q, expected name=value", raw)
		}

		params[name] = value
	}

	return params, nil
}

// shardSpec holds the parsed shard index (zero-based) and total from
// a "--shard N/M" flag value.
type shardSpec struct {
	// index is the zero-based shard index for runner.Config.ShardIndex.
	index int
	// total is the shard count for runner.Config.ShardTotal.
	total int
}

// parseShard parses the "--shard N/M" flag value. An empty string
// is valid and returns a zero shardSpec (sharding disabled). Returns
// an error when the format is invalid or values are out of range
// (N < 1, N > M, M < 1).
func parseShard(value string) (shardSpec, error) {
	if value == "" {
		return shardSpec{}, nil
	}

	before, after, found := strings.Cut(value, "/")
	if !found {
		return shardSpec{}, fmt.Errorf("got %q: %w", value, errShardBadFormat)
	}

	number, err := strconv.Atoi(before)
	if err != nil {
		return shardSpec{}, fmt.Errorf("shard index %q: %w", before, err)
	}

	total, err := strconv.Atoi(after)
	if err != nil {
		return shardSpec{}, fmt.Errorf("shard total %q: %w", after, err)
	}

	if total < 1 {
		return shardSpec{}, fmt.Errorf("got %d: %w", total, errShardTotalRange)
	}

	if number < 1 || number > total {
		return shardSpec{}, fmt.Errorf("index %d not in [1, %d]: %w", number, total, errShardIndexRange)
	}

	// runner.Config uses zero-based ShardIndex.
	return shardSpec{index: number - 1, total: total}, nil
}

// newFleetClient returns the client of the fleet server, or nil without
// --fleet-endpoint (ADR 0032). It exits with a configuration error when an
// endpoint is not valid.
func newFleetClient(flags *runFlagsT) api.FleetServer {
	if flags.fleetEndpoint == "" {
		return nil
	}

	client, err := fleet.New(flags.fleetEndpoint, cmp.Or(flags.fleetCSMSEndpoint, flags.csmsEndpoint))
	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: --fleet-endpoint: %v\n", err)
	}

	return client
}

// newControlClient returns the control contract client for the control
// endpoint, or nil when there is none (ADR 0021). It exits with a
// configuration error when the endpoint is not a valid URL.
func newControlClient(flags *runFlagsT) api.Controller {
	if flags.controlEndpoint == "" {
		return nil
	}

	client, err := control.New(flags.controlEndpoint, secret(flags.controlTokenEnv, controlTokenEnv), nil)
	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: --control-endpoint: %v\n", err)
	}

	return client
}
