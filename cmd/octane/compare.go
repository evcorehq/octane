// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/report/compare"
)

// reportFileName is the JSON report file inside a report directory.
const reportFileName = "octane.json"

// compareArgs is the number of positional arguments of "octane compare".
const compareArgs = 2

// newCompareCmd constructs and returns the "octane compare" subcommand.
func newCompareCmd() *cobra.Command {
	var ignoreFields []string

	cmd := &cobra.Command{
		Use:   "compare <base-report> <other-report>",
		Short: "Compare two run reports on the wire",
		Long: `compare checks that two runs of the same stories behave the same on
the wire. Each argument is an octane.json report, or a report directory.
A directory with the reports of more runs gives its last run.

For every story the two reports must have the same status, the same
message sequence (message type and action at each position, each
CALLRESULT answering the same CALL, each CALLERROR with the same error
code), and equal payloads once free values are removed.

Free values are ignored: RFC 3339 timestamps, the field interval, the
description and details of a CALLERROR, and every field named with
--ignore-field. Message ids and transaction ids are compared by their
order of first use in the trace, so a response must answer the same CALL
and a later message must carry the same transaction id.

Run both reports without --no-trace-on-pass: with no trace, compare only
checks the story status.

Output: one line per difference, or "reports match".

Exit codes: 0 when the reports match, 1 when they differ, 64 when a
report cannot be read or is not an octane.json report.`,
		Args: cobra.ExactArgs(compareArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			code, err := runCompare(
				cmd.OutOrStdout(),
				args[0],
				args[1],
				compare.Options{IgnoreFields: ignoreFields},
			)
			if err != nil {
				dieErrf(code, "octane: compare: %v\n", err)
			}

			if code != exitcode.OK {
				dieErrf(code, emptyFlagValue)
			}

			return nil
		},
	}

	cmd.Flags().StringArrayVar(
		&ignoreFields,
		"ignore-field",
		nil,
		"payload field whose value is free, at any depth; may be repeated",
	)

	return cmd
}

// runCompare compares the reports at basePath and otherPath, writes the
// differences to out, and returns the exit code.
func runCompare(
	out io.Writer,
	basePath, otherPath string,
	opts compare.Options,
) (int, error) {
	base, err := readReport(basePath)
	if err != nil {
		return exitcode.ConfigError, err
	}

	other, err := readReport(otherPath)
	if err != nil {
		return exitcode.ConfigError, err
	}

	diffs, err := compare.Compare(base, other, opts)
	if err != nil {
		return exitcode.ConfigError, err
	}

	if len(diffs) == 0 {
		_, _ = fmt.Fprintln(out, "reports match")

		return exitcode.OK, nil
	}

	for _, diff := range diffs {
		_, _ = fmt.Fprintln(out, diff)
	}

	return exitcode.TestFailed, nil
}

// readReport reads an octane.json report. path is the file, a report
// directory that holds octane.json, or a directory of such directories, which
// gives its last run.
func readReport(path string) ([]byte, error) {
	file, err := reportFile(path)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return nil, fmt.Errorf("read report: %w", err)
	}

	return data, nil
}
