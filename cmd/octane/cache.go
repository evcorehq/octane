// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/cache"
)

// dirMode is the permission bits for directories created by cache commands.
const dirMode = 0o750

// defaultMaxAge is the default value for the --max-age flag used by
// "octane cache prune". Entries older than this are removed by default.
const defaultMaxAge = 24 * time.Hour

// placeholderSHA is the placeholder hash used by "octane cache key"
// when the real inputs are not available at the CLI layer.
const placeholderSHA = "00000000"

// cacheDirName is the directory name component used in XDG cache paths.
const cacheDirName = "cache"

// newCacheCmd constructs and returns the "octane cache" subcommand group.
// globalFlags is the parent global-flags struct used to resolve the
// cache directory.
func newCacheCmd(globalFlags *globalFlagsT) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cache",
		Short: "Manage the content-addressed result cache",
	}

	cmd.AddCommand(newCacheInfoCmd(globalFlags))
	cmd.AddCommand(newCachePruneCmd(globalFlags))
	cmd.AddCommand(newCacheClearCmd(globalFlags))
	cmd.AddCommand(newCacheKeyCmd())

	return cmd
}

// newCacheInfoCmd constructs the "octane cache info" subcommand.
func newCacheInfoCmd(globalFlags *globalFlagsT) *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Print the cache directory location",
		Run: func(*cobra.Command, []string) {
			_, _ = fmt.Fprintf(os.Stdout, "cache dir: %s\n", mustCacheDir(globalFlags))
		},
	}
}

// newCachePruneCmd constructs the "octane cache prune" subcommand.
func newCachePruneCmd(globalFlags *globalFlagsT) *cobra.Command {
	var maxAge time.Duration

	cmd := &cobra.Command{
		Use:   "prune",
		Short: "Remove cache entries older than --max-age",
		Long: `prune removes entries whose WrittenAt plus max-age is before now,
and entries whose TTL has expired.

Empty fanout directories are removed after pruning.`,
		Run: func(*cobra.Command, []string) {
			pruneCache(mustCacheDir(globalFlags), maxAge)
		},
	}

	cmd.Flags().DurationVar(
		&maxAge,
		"max-age",
		defaultMaxAge,
		"maximum age of cache entries to keep (e.g. 24h, 7d)",
	)

	return cmd
}

// newCacheClearCmd constructs the "octane cache clear" subcommand.
func newCacheClearCmd(globalFlags *globalFlagsT) *cobra.Command {
	return &cobra.Command{
		Use:   "clear",
		Short: "Remove all entries from the result cache",
		Long: `clear removes the contents of the results/ subdirectory in the
cache directory, effectively invalidating all cached test results.

The cache directory structure itself (version.json, locks/) is
preserved; only result entries are removed.`,
		Run: func(*cobra.Command, []string) {
			clearCache(mustCacheDir(globalFlags))
		},
	}
}

// newCacheKeyCmd constructs the "octane cache key" subcommand.
func newCacheKeyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "key <story-id>",
		Short: "Print the cache key hash for a story ID",
		Long: `key prints the SHA-256 hex digest octane uses as the cache key
for the given story ID with placeholder values for the remaining
key components (CSMS endpoint, story content, parameters).

The key of a stored result covers the real values, so this hash does
not name a stored result.`,
		Args: cobra.ExactArgs(1),
		Run: func(_ *cobra.Command, args []string) {
			printCacheKey(args[0])
		},
	}
}

// resolveCacheDirForCLI returns the effective cache directory using
// the --cache-dir global flag, then $OCTANE_CACHE_DIR,
// then $XDG_CACHE_HOME/octane/cache/, then $HOME/.cache/octane/cache/
// as fallbacks.
func resolveCacheDirForCLI(globalFlags *globalFlagsT) (string, error) {
	if globalFlags.cacheDir != "" {
		return globalFlags.cacheDir, nil
	}

	if envDir := os.Getenv("OCTANE_CACHE_DIR"); envDir != "" {
		return envDir, nil
	}

	if xdgHome := os.Getenv("XDG_CACHE_HOME"); xdgHome != "" {
		return filepath.Join(xdgHome, "octane", cacheDirName), nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}

	return filepath.Join(homeDir, ".cache", "octane", cacheDirName), nil
}

// mustCacheDir is resolveCacheDirForCLI, but it exits with a tool error.
func mustCacheDir(globalFlags *globalFlagsT) string {
	cacheDir, err := resolveCacheDirForCLI(globalFlags)
	if err != nil {
		dieErrf(exitcode.ToolError, "octane: %v\n", err)
	}

	return cacheDir
}

// pruneCache removes the entries older than maxAge from the cache in cacheDir.
func pruneCache(cacheDir string, maxAge time.Duration) {
	cacheStore, err := cache.Open(cacheDir)
	if err != nil {
		dieErrf(exitcode.ToolError, "octane: open cache: %v\n", err)
	}

	err = cacheStore.Prune(context.Background(), maxAge)
	if err != nil {
		dieErrf(exitcode.ToolError, "octane: prune cache: %v\n", err)
	}

	_, _ = fmt.Fprintln(os.Stdout, "pruned cache")
}

// clearCache removes all results from the cache in cacheDir.
func clearCache(cacheDir string) {
	resultsDir := filepath.Join(cacheDir, "results")

	err := os.RemoveAll(resultsDir)
	if err != nil {
		dieErrf(exitcode.ToolError, "octane: remove results dir: %v\n", err)
	}

	err = os.MkdirAll(resultsDir, dirMode)
	if err != nil {
		dieErrf(exitcode.ToolError, "octane: recreate results dir: %v\n", err)
	}

	_, _ = fmt.Fprintln(os.Stdout, "cache cleared")
}

// printCacheKey prints the hash for a story id. The real values of the other
// parts come from the settings of a run, which this command does not have (see
// buildCacheKey in pkg/runner).
func printCacheKey(storyID string) {
	key := cache.Key{
		TestID:          storyID,
		CSMSEndpointSHA: placeholderSHA,
		OctaneVersion:   "dev",
		OCPPVersion:     "unknown",
		StoryContentSHA: placeholderSHA,
		ParameterSHA:    placeholderSHA,
	}

	_, _ = fmt.Fprintln(os.Stdout, key.Hash())
}
