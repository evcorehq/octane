// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// newKeywordsCmd constructs and returns the "octane keywords" subcommand
// group, including "list" and "resolve" subcommands.
func newKeywordsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "keywords",
		Short: "Inspect registered keywords",
	}

	cmd.AddCommand(newKeywordsListCmd())
	cmd.AddCommand(newKeywordsResolveCmd())

	return cmd
}

// newKeywordsListCmd constructs the "octane keywords list" subcommand.
func newKeywordsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Print all registered keywords",
		Long: `list prints every keyword registered in the keyword registry,
sorted by layer (primitive then domain), OCPP version, and pattern.

Each line is formatted as:
  [<layer>] [<ocpp-version>] <pattern>`,
		Run: func(*cobra.Command, []string) {
			for _, keyword := range registry.All() {
				_, _ = fmt.Fprintf(os.Stdout, "[%s] [%s] %s\n", keyword.Layer, keyword.OCPPVersion, keyword.Pattern)
			}
		},
	}
}

// newKeywordsResolveCmd constructs the "octane keywords resolve" subcommand.
func newKeywordsResolveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "resolve <step-text>",
		Short: "Resolve a step text to a keyword pattern",
		Long: `resolve matches <step-text> against the registered keywords of each OCPP
version, and prints the pattern, layer and version of each match.

If no keyword matches, the command prints a "no match" message with
the closest suggestion (if any) and exits 0.`,
		Args: cobra.ExactArgs(1),
		RunE: keywordsResolve,
	}
}

// keywordsResolve is the RunE function for "octane keywords resolve".
// It resolves the given step text for each OCPP version and prints the
// pattern, layer, and OCPP version of every keyword that matches, or a "no
// match" message when none does, with the closest pattern or the value of the
// wrong type.
func keywordsResolve(_ *cobra.Command, args []string) error {
	stepText := args[0]

	var matches, closest []string

	for _, ocppVersion := range []api.OCPPVersion{api.OCPP16, api.OCPP201, api.OCPP21} {
		match, err := registry.Resolve(stepText, ocppVersion)
		if noMatch, ok := errors.AsType[*registry.NoMatchError](err); ok {
			if noMatch.Closest != "" {
				closest = append(closest, fmt.Sprintf("closest: %q\n", noMatch.Closest))
			}

			continue
		}

		if _, ok := errors.AsType[*registry.TypeMismatchError](err); ok {
			closest = append(closest, fmt.Sprintf("wrong value: %v\n", err))

			continue
		}

		if err != nil {
			return fmt.Errorf("resolve: %w", err)
		}

		// A keyword of every version matches three times.
		matches = append(matches, fmt.Sprintf(
			"pattern: %q\nlayer:   %s\nversion: %s\n",
			match.Keyword.Pattern,
			match.Keyword.Layer,
			match.Keyword.OCPPVersion,
		))
	}

	if len(matches) == 0 {
		_, _ = fmt.Fprintf(os.Stdout, "no match for: %q\n%s", stepText, strings.Join(slices.Compact(closest), ""))

		return nil
	}

	_, _ = fmt.Fprint(os.Stdout, strings.Join(slices.Compact(matches), "\n"))

	return nil
}
