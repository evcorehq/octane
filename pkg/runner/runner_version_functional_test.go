// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"fmt"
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

Scenario: Log
    When  Log "hello"
`, id, tag)
}

// TestRun_OCPPVersion checks which stories a run has for an OCPP version, and
// the version that each story runs in.
func TestRun_OCPPVersion(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, storyDir+"/v16.story", storyWithTag("v16", "ocpp1.6"))
	writeFile(t, storyDir+"/v201.story", storyWithTag("v201", "ocpp2.0.1"))
	writeFile(t, storyDir+"/plain.story", storyWithTag("plain", "log"))

	for version, want := range map[string]map[string]string{
		"":      {"v16": "1.6", "v201": "2.0.1", "plain": "1.6"},
		"1.6":   {"v16": "1.6", "plain": "1.6"},
		"2.0.1": {"v201": "2.0.1", "plain": "2.0.1"},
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
