// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/story"
)

// newValidateCmd constructs and returns the "octane validate" subcommand
// group, including the "octane validate stories" subcommand.
func newValidateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate story files",
	}

	cmd.AddCommand(newValidateStoriesCmd())

	return cmd
}

// newValidateStoriesCmd constructs and returns the "octane validate stories"
// subcommand.
func newValidateStoriesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stories [paths...]",
		Short: "Validate .story files for syntax and structural correctness",
		Long: `validate stories parses each .story file found at the given paths
and reports any syntax or structural errors.

Paths may be individual .story files or directories. Directories are
searched recursively for .story files.

Output:
  OK: <path>      — file is valid
  ERROR: <path>: <message> — file has a parse error

The command exits 0 when all files are valid, or 64 (config error)
when any file fails to parse.`,
		Run: func(_ *cobra.Command, storyPaths []string) {
			validateStories(storyPaths)
		},
	}
}

// validateStories parses the stories at storyPaths and reports each result.
func validateStories(storyPaths []string) {
	if len(storyPaths) == 0 {
		storyPaths = []string{"."}
	}

	var files []string

	for _, root := range storyPaths {
		found, err := collectStoryFiles(root)
		if err != nil {
			dieErrf(exitcode.ToolError, "octane: walk: walk %q: %v\n", root, err)
		}

		files = append(files, found...)
	}

	if len(files) == 0 {
		dieErrf(exitcode.ConfigError, "octane: no .story file in %s\n", strings.Join(storyPaths, " "))
	}

	anyFailed := false

	for _, path := range files {
		err := validateStory(path)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "ERROR: %s: %v\n", path, err)
			anyFailed = true

			continue
		}

		_, _ = fmt.Fprintf(os.Stdout, "OK: %s\n", path)
	}

	if anyFailed {
		dieErrf(exitcode.ConfigError, "")
	}
}

// validateStory parses the story file at path.
func validateStory(path string) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("validate: read story file: %w", err)
	}

	_, err = story.Parse(path, data)

	return err //nolint:wrapcheck // it names the file and the line
}

// collectStoryFiles returns root when it is a file, whatever its extension, or
// else the .story files in the directory root and below.
func collectStoryFiles(root string) ([]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("stat %q: %w", root, err)
	}

	if !info.IsDir() {
		return []string{root}, nil
	}

	var files []string

	err = filepath.WalkDir(
		root+string(filepath.Separator), // follows a link to a folder
		func(path string, dirEntry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}

			if !dirEntry.IsDir() && filepath.Ext(path) == ".story" {
				files = append(files, path)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("validate: walk stories: %w", err)
	}

	return files, nil
}
