// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/evcorehq/octane/pkg/runner"
)

// filterCfg returns a config for a directory with cache_prereq and
// cache_dependent, which depends on it.
func filterCfg(t *testing.T, filter runner.Filter) runner.Config {
	t.Helper()

	storyDir := t.TempDir()
	writeFile(t, filepath.Join(storyDir, "cache_prereq.story"), storyPrereq)
	writeFile(t, filepath.Join(storyDir, "cache_dependent.story"), storyDependent)

	cfg := cachedCfg(storyDir, t.TempDir())
	cfg.Filter = filter

	return cfg
}

func Test_runner_RunFilterKeepsPrerequisites(t *testing.T) {
	t.Parallel()

	cfg := filterCfg(t, runner.Filter{IDs: []string{"cache_dependent"}})

	selected, err := runner.Select(cfg)
	if err != nil || len(selected) != 1 || selected[0].Meta.ID != "cache_dependent" {
		t.Fatalf("Select = %v, %v, want cache_dependent only", selected, err)
	}

	if selected[0].OCPPVersion != "1.6" {
		t.Errorf("version %q, want 1.6", selected[0].OCPPVersion)
	}

	stories := runCached(t, cfg)
	if _, ok := stories["cache_prereq"]; !ok || len(stories) != 2 {
		t.Errorf("ran %v, want the story and its prerequisite", stories)
	}
}

func Test_runner_RunFilterLeavesOutOthers(t *testing.T) {
	t.Parallel()

	stories := runCached(t, filterCfg(t, runner.Filter{Words: []string{"prereq", "story"}}))
	if _, ok := stories["cache_prereq"]; !ok || len(stories) != 1 {
		t.Errorf("ran %v, want cache_prereq only", stories)
	}
}

func Test_runner_FilterWithoutMatch(t *testing.T) {
	t.Parallel()

	cfg := filterCfg(t, runner.Filter{Tags: []string{"typo"}})

	_, err := runner.Run(t.Context(), cfg)
	if !errors.Is(err, runner.ErrNoStorySelected) {
		t.Errorf("Run: %v, want ErrNoStorySelected", err)
	}

	// The same without a filter: a run that tests nothing must not look like a pass.
	if _, err := runner.Run(t.Context(), noopCfg(t.TempDir())); !errors.Is(err, runner.ErrNoStorySelected) {
		t.Errorf("empty folder: %v, want ErrNoStorySelected", err)
	}

	selected, err := runner.Select(cfg)
	if err != nil || len(selected) != 0 {
		t.Errorf("Select = %v, %v, want nothing", selected, err)
	}
}

func Test_runner_FilterWithBrokenPattern(t *testing.T) {
	t.Parallel()

	cfg := filterCfg(t, runner.Filter{IDs: []string{"["}})

	_, err := runner.Select(cfg)
	if !errors.Is(err, path.ErrBadPattern) {
		t.Errorf("Select: %v, want ErrBadPattern", err)
	}
}

// A path can be a link to a folder. The stories keep the path that the user gave.
func Test_runner_LinkToFolder(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dependentStory(t, dir, "one", "wait 0s", 1)

	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}

	stories, err := runner.Select(runner.Config{StoryPaths: []string{link}})
	if err != nil || len(stories) != 1 || stories[0].Path != filepath.Join(link, "one.story") {
		t.Errorf("Select = %+v, %v, want one.story in the link", stories, err)
	}
}
