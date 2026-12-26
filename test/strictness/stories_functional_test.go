// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package strictness_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/evcorehq/octane/pkg/runner"
)

const (
	repositoryRoot = "../.."
	storySuffix    = ".story"
	directoryMode  = 0o700

	// parallelStories lets the stories that wait for the CSMS wait together. A
	// slow machine still answers each operator step in time.
	parallelStories = 48

	// leastFailedShare is the part of the stories, in percent, that must run
	// and fail. The others need a certificate or another part of a lab.
	leastFailedShare = 90
	percent          = 100
)

var (
	// dependsBlock is the list of prerequisites in the Meta section.
	dependsBlock = regexp.MustCompile(`(?m)^    Depends:\n(?:      .*\n)+`)

	// stationName is the start of the name of a station, such as "CP01".
	stationName = regexp.MustCompile(`"CP`)

	// longWait is a step that only lets time pass.
	longWait = regexp.MustCompile(`wait \d+ seconds`)
)

// connectionStories only open connections, choose a subprotocol and boot. The
// CSMS of the test does that right, so these stories pass.
func connectionStories() []string {
	return []string{
		"chargingstation_connection_established",
		"chargingstation_connection_established@2.1",
		"chargingstation_subprotocol_negotiated",
		"chargingstation_subprotocol_negotiated_ocpp21",
		"station_connection_established",
		"station_subprotocol_negotiated",
	}
}

// TestNoStoryPassesWithAWrongCSMS runs every story of the library against a CSMS
// that boots stations and then never does what a story asks for. A story that
// passes proves nothing about a CSMS.
func TestNoStoryPassesWithAWrongCSMS(t *testing.T) {
	t.Parallel()

	stories := isolatedStories(t)
	parameters := defaultParameters(t)

	for name, answer := range map[string]answers{
		// The payload has no field, also when a field is required.
		"empty payloads": func(got call) []message { return result(got, `{}`) },
		"CALLERROR": func(got call) []message {
			return text(`[4,` + got.uniqueID + `,"InternalError","",{}]`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			endpoint, operator := startCSMS(t, func(got call) []message {
				if answer := boots(got); answer != nil {
					return answer
				}

				return answer(got)
			})

			got, err := runner.Run(t.Context(), runner.Config{
				StoryPaths: []string{stories}, NoCache: true, CSMSEndpoint: endpoint, Control: operator,
				MaxParallel: parallelStories, Parameters: parameters,
			})
			if err != nil {
				t.Fatalf("run: %v", err)
			}

			checkAllFailed(t, got)
		})
	}
}

// checkAllFailed checks that the connection stories passed and no other, and that
// nearly all the others ran and failed because of the wire.
func checkAllFailed(t *testing.T, got *runner.RunResult) {
	t.Helper()

	var failed int

	for _, story := range got.Stories {
		if slices.Contains(connectionStories(), story.TestID) {
			if story.Status != runner.StatusPassed {
				t.Errorf("%s: status %v, want passed: %v", story.TestID, story.Status, story.Findings)
			}

			continue
		}

		switch story.Status {
		case runner.StatusPassed:
			t.Errorf("%s passed with a CSMS that does nothing right", story.TestID)
		case runner.StatusFailed:
			failed++

			if story.Failure != runner.FailureWire {
				t.Errorf("%s: failure %q, want %q: %v", story.TestID, story.Failure, runner.FailureWire, story.Findings)
			}
		case runner.StatusSkipped:
			// The story needs a certificate or another part of a lab.
		default:
			t.Errorf("%s: unknown status %v", story.TestID, story.Status)
		}
	}

	if failed*percent < len(got.Stories)*leastFailedShare {
		t.Errorf("only %d of %d stories ran and failed, want %d%%", failed, len(got.Stories), leastFailedShare)
	}
}

// isolatedStories copies the story library to a directory, each story without
// its prerequisites and with stations of its own, so that no story changes the
// result of another one. It returns the directory.
func isolatedStories(t *testing.T) string {
	t.Helper()

	library := os.DirFS(filepath.Join(repositoryRoot, "scenarios"))
	target := t.TempDir()
	number := 0

	err := fs.WalkDir(library, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(target, path), directoryMode)
		}

		if !strings.HasSuffix(path, storySuffix) {
			return nil
		}

		content, err := fs.ReadFile(library, path)
		if err != nil {
			return err
		}

		content = dependsBlock.ReplaceAll(content, nil)
		content = longWait.ReplaceAll(content, []byte("wait 1 seconds"))

		number++
		content = stationName.ReplaceAll(content, fmt.Appendf(nil, `"S%dCP`, number))

		return os.WriteFile(filepath.Join(target, path), content, storyMode)
	})
	if err != nil {
		t.Fatalf("copy the stories: %v", err)
	}

	return target
}

// defaultParameters returns the story parameters of octane.yml.
func defaultParameters(t *testing.T) map[string]string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(repositoryRoot, "octane.yml"))
	if err != nil {
		t.Fatalf("read octane.yml: %v", err)
	}

	var config struct {
		Parameters map[string]string `yaml:"parameters"`
	}

	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatalf("read octane.yml: %v", err)
	}

	// The stories that let a station wait for its driver need not wait long.
	config.Parameters["connectionTimeOut"] = "1s"

	return config.Parameters
}
