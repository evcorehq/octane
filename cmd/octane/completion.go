// SPDX-License-Identifier: MIT

package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

const (
	shellBash = "bash"
	shellZsh  = "zsh"
)

// newCompletionCmd constructs and returns the "octane completion" subcommand.
// root is the root cobra command used to generate the completion scripts;
// it is captured via closure so the completion handler can call the
// appropriate Gen*Completion method.
func newCompletionCmd(root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion scripts",
		Long: `Generate shell completion scripts for octane.

To load completions in the current shell session:

  Bash:
    source <(octane completion bash)

  Zsh:
    source <(octane completion zsh)

  Fish:
    octane completion fish | source

  PowerShell:
    octane completion powershell | Out-String | Invoke-Expression`,
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{shellBash, shellZsh, "fish", "powershell"},
		Run: func(_ *cobra.Command, args []string) {
			generateCompletion(root, args[0])
		},
	}
}

// generateCompletion prints the completion script of root for shell.
func generateCompletion(root *cobra.Command, shell string) {
	var err error

	switch shell {
	case shellBash:
		err = root.GenBashCompletion(os.Stdout)
	case shellZsh:
		err = root.GenZshCompletion(os.Stdout)
	case "fish":
		err = root.GenFishCompletion(os.Stdout, true)
	case "powershell":
		err = root.GenPowerShellCompletionWithDesc(os.Stdout)
	default:
		dieErrf(exitcode.ConfigError,
			"octane: unsupported shell %q; valid values: bash, zsh, fish, powershell\n", shell)
	}

	if err != nil {
		dieErrf(exitcode.ToolError, "octane: generate completion: %v\n", err)
	}
}
