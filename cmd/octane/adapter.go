// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/adaptercheck"
	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

// newAdapterCmd constructs and returns the "octane adapter" subcommand group.
func newAdapterCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "adapter",
		Short: "Work with control adapters",
	}

	cmd.AddCommand(newAdapterCheckCmd())

	return cmd
}

// newAdapterCheckCmd constructs the "octane adapter check" subcommand.
func newAdapterCheckCmd() *cobra.Command {
	flags := &runFlagsT{}
	format := formatText

	cmd := &cobra.Command{
		Use:   "check [address]",
		Short: "Test whether a control adapter keeps the contract",
		Long: `check sends each operation of the control contract to an adapter, and requests
that the contract forbids (ADR 0035). For each one it prints "works", "not
supported" or "breaks the contract". An adapter may leave operations out, so
"not supported" is no error.

It uses its own station and id tokens, whose names start with OCTANE. The CSMS
keeps them after the check.

With --csms-endpoint, or a connection profile, it also connects the station over
OCPP 1.6, and checks that a command arrives.

The check says nothing about the conformance of the CSMS. The bearer token
comes from ` + controlTokenEnv + `.

Exit codes: 0; 1 when an answer breaks the contract; 2 when the check cannot
run; 64 for a wrong flag or address.`,
		Example: `  octane adapter check http://localhost:8100
  octane adapter check http://localhost:8100 --csms-endpoint ws://localhost:9000
  octane adapter check --connection my-csms --format json`,
		Args: cobra.MaximumNArgs(exactlyOneArg),
		RunE: func(cmd *cobra.Command, args []string) error {
			mustConnection(cmd, flags)

			if len(args) == exactlyOneArg {
				flags.controlEndpoint = args[firstArgIndex]
			}

			return checkAdapter(cmd.Context(), cmd.OutOrStdout(), flags, format)
		},
	}

	registerRunConnectionFlag(cmd, flags)
	cmd.Flags().StringVar(&flags.csmsEndpoint, flagCSMSEndpoint, emptyFlagValue,
		"base WebSocket URL of the CSMS, to check that a command arrives at a station")
	cmd.Flags().StringVar(&format, "format", formatText, `output format: "text" or "json"`)

	return cmd
}

// checkAdapter is the RunE function of "octane adapter check".
func checkAdapter(ctx context.Context, out io.Writer, flags *runFlagsT, format string) error {
	if format != formatText && format != formatJSON {
		dieErrf(exitcode.ConfigError, "octane: --format: got %q, want %q or %q\n", format, formatText, formatJSON)
	}

	if flags.controlEndpoint == emptyFlagValue {
		dieErrf(exitcode.ConfigError, "octane: adapter check needs an address, or --%s with a controlEndpoint\n",
			flagConnection)
	}

	controller := newControlClient(flags)

	results, err := adaptercheck.Run(ctx, flags.controlEndpoint, secret(flags.controlTokenEnv, controlTokenEnv))
	if err != nil {
		return fmt.Errorf("adapter check: %w", err)
	}

	if flags.csmsEndpoint != emptyFlagValue {
		results = append(results, adaptercheck.RunCommand(ctx, flags.csmsEndpoint, controller))
	}

	if err := printChecks(out, results, format); err != nil {
		return err
	}

	for _, result := range results {
		if result.Status == adaptercheck.Breaks {
			dieErrf(exitcode.TestFailed, "octane: the adapter breaks the control contract\n")
		}
	}

	return nil
}

// printChecks writes the results in the format.
func printChecks(out io.Writer, results []adaptercheck.Result, format string) error {
	if format == formatJSON {
		return printJSON(out, results)
	}

	rows := make([][]string, 0, len(results))
	for _, result := range results {
		rows = append(rows, []string{result.Name, string(result.Status), result.Detail})
	}

	return printTable(out, []string{"Check", "Result", "Detail"}, rows)
}
