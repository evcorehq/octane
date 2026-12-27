// SPDX-License-Identifier: MIT

// hidden gen-manpages subcommand invoked by `make man`.
// It generates Section 1 roff man pages for every cobra subcommand
// via github.com/spf13/cobra/doc.

package main

import (
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
	"github.com/spf13/pflag"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

const (
	// defaultManSection is the default man page section number.
	defaultManSection = 1

	// outDirPerm is the permission mode for the man page output directory.
	// 0o755 is intentional: man pages are public documentation.
	outDirPerm = 0o755
)

// newGenManPagesCmd constructs and returns the hidden "gen-manpages"
// subcommand. root is the root cobra command passed to doc.GenManTree
// so that man pages are generated for the full command tree.
func newGenManPagesCmd(root *cobra.Command) *cobra.Command {
	var section int

	var outDir string

	cmd := &cobra.Command{
		Use:    "gen-manpages",
		Short:  "Generate roff man pages from cobra command tree (hidden)",
		Hidden: true,
		Run: func(*cobra.Command, []string) {
			writeManPages(root, outDir, section)
		},
	}

	flags := cmd.Flags()

	flags.IntVar(
		&section,
		"section",
		defaultManSection,
		"man section number (currently only section 1 is generated from cobra)",
	)

	flags.StringVar(
		&outDir,
		"out",
		"",
		"output directory; created if it does not exist (required)",
	)

	err := cmd.MarkFlagRequired("out")
	if err != nil {
		// MarkFlagRequired only errors when the flag name is unknown,
		// which would be a programming error caught at construction time.
		panic(err)
	}

	return cmd
}

// writeManPages writes the man pages of root and its subcommands to outDir,
// and creates that directory.
func writeManPages(root *cobra.Command, outDir string, section int) {
	err := os.MkdirAll(outDir, outDirPerm)
	if err != nil {
		dieErrf(exitcode.ToolError, "octane: gen-manpages: mkdir %q: %v\n", outDir, err)
	}

	header := &doc.GenManHeader{Title: "OCTANE", Section: strconv.Itoa(section)}

	escapeAngles(root)

	err = doc.GenManTree(root, header, outDir)
	if err != nil {
		dieErrf(exitcode.ToolError, "octane: gen-manpages: %v\n", err)
	}
}

// escapeAngles escapes the angle brackets in the texts of cmd and its subcommands.
// GenManTree reads the texts as Markdown, which leaves out <name> as if it were
// HTML.
func escapeAngles(cmd *cobra.Command) {
	escape := strings.NewReplacer("<", `\<`, ">", `\>`).Replace

	cmd.Use, cmd.Short, cmd.Long = escape(cmd.Use), escape(cmd.Short), escape(cmd.Long)

	cmd.LocalFlags().VisitAll(func(flag *pflag.Flag) { flag.Usage = escape(flag.Usage) })

	for _, child := range cmd.Commands() {
		escapeAngles(child)
	}
}
