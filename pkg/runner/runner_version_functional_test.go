// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/runner"
)

// storyWithTag returns a story with one tag and no protocol step.
func storyWithTag(id, tag string) string {
	return fmt.Sprintf(`Meta
    Name:      Version of a story
    Id:        %s
    Tags:      helper, %s
    Stations:  1
    Timeout:   10s

Scenario: Wait
    When  wait 0s
`, id, tag)
}

// TestRun_OCPPVersion checks which stories a run has for an OCPP version, and
// the version that each story runs in.
func TestRun_OCPPVersion(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, storyDir+"/v16.story", storyWithTag("v16", "ocpp1.6"))
	writeFile(t, storyDir+"/v201.story", storyWithTag("v201", "ocpp2.0.1"))
	writeFile(t, storyDir+"/v2.story", storyWithTag("v2", "ocpp2.0.1, ocpp2.1"))
	writeFile(t, storyDir+"/plain.story", storyWithTag("plain", "log"))

	for version, want := range map[string]map[string]string{
		"":      {"v16": "1.6", "v201": "2.0.1", "v2": "2.0.1", "v2@2.1": "2.1", "plain": "1.6"},
		"1.6":   {"v16": "1.6", "plain": "1.6"},
		"2.0.1": {"v201": "2.0.1", "v2": "2.0.1", "plain": "2.0.1"},
		"2.1":   {"v2@2.1": "2.1", "plain": "2.1"},
	} {
		cfg := noopCfg(storyDir)
		cfg.OCPPVersion = version

		result, err := runner.Run(context.Background(), cfg)
		if err != nil {
			t.Fatalf("version %q: %v", version, err)
		}

		if len(result.Stories) != len(want) {
			t.Errorf("version %q: %d stories, want %d", version, len(result.Stories), len(want))
		}

		for _, story := range result.Stories {
			if story.OCPPVersion != want[story.TestID] {
				t.Errorf("version %q: story %s ran in %q, want %q",
					version, story.TestID, story.OCPPVersion, want[story.TestID])
			}
		}
	}
}

// TestRun_UnknownOCPPVersion checks that a run for a version that OCTANE does
// not have fails, instead of a run with no stories that looks good.
func TestRun_UnknownOCPPVersion(t *testing.T) {
	t.Parallel()

	cfg := noopCfg(t.TempDir())
	cfg.OCPPVersion = "2.0"

	if _, err := runner.Run(context.Background(), cfg); err == nil {
		t.Error("no error for OCPP version 2.0")
	}
}

// TestRun_duplicateStoryID checks that a run fails when two files declare one
// id, and that a file that the paths name twice is no duplicate.
func TestRun_duplicateStoryID(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	first := storyDir + "/first.story"
	writeFile(t, first, storyWithTag("same", "ocpp1.6"))

	cfg := noopCfg(storyDir)
	cfg.StoryPaths = append(cfg.StoryPaths, first)

	if _, err := runner.Run(context.Background(), cfg); err != nil {
		t.Errorf("one file named twice: %v", err)
	}

	writeFile(t, storyDir+"/second.story", storyWithTag("same", "ocpp2.0.1"))

	_, err := runner.Run(context.Background(), noopCfg(storyDir))
	if !errors.Is(err, runner.ErrDuplicateStory) {
		t.Errorf("two files with one id: got %v, want %v", err, runner.ErrDuplicateStory)
	}
}

// TestRun_prerequisiteOfTheSameVersion checks that a story for two OCPP versions
// runs after its prerequisite for the same version.
func TestRun_prerequisiteOfTheSameVersion(t *testing.T) {
	t.Parallel()

	depends := func(id string) string {
		return "    Depends:\n      - id:    " + id + "\n        scope: per-station\n\nScenario"
	}
	storyDir := t.TempDir()
	writeFile(t, storyDir+"/boot.story", storyWithTag("boot", "ocpp2.0.1, ocpp2.1"))
	writeFile(t, storyDir+"/charge.story", strings.Replace(
		storyWithTag("charge", "ocpp2.0.1, ocpp2.1"), "\nScenario", depends("boot"), 1))
	writeFile(t, storyDir+"/tariff.story", strings.Replace(
		storyWithTag("tariff", "ocpp2.1"), "\nScenario", depends("charge"), 1))
	writeFile(t, storyDir+"/untagged.story", strings.Replace(
		storyWithTag("untagged", "helper"), "\nScenario", depends("boot"), 1))

	for version, want := range map[string][]string{
		"2.0.1": {"boot", "charge", "untagged"},
		"2.1":   {"boot@2.1", "charge@2.1", "tariff", "untagged"},
	} {
		cfg := noopCfg(storyDir)
		cfg.OCPPVersion = version

		result, err := runner.Run(context.Background(), cfg)
		if err != nil {
			t.Fatalf("version %s: %v", version, err)
		}

		got := make([]string, 0, len(result.Stories))

		for _, story := range result.Stories {
			got = append(got, story.TestID)

			if story.Status != runner.StatusPassed || story.OCPPVersion != version {
				t.Errorf("version %s: %s is %v in %s", version, story.TestID, story.Status, story.OCPPVersion)
			}
		}

		if slices.Sort(got); !slices.Equal(got, want) {
			t.Errorf("version %s: ran %v, want %v", version, got, want)
		}
	}
}
