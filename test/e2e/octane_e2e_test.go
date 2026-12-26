// SPDX-License-Identifier: MIT

//go:build e2e

// Package e2e_test runs the octane program against the pinned CitrineOS (see
// test/reference). It checks OCTANE with a real CSMS, not the CSMS: that is the
// work of ocpp-conformance.
package e2e_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	repositoryRoot = "../.."
	connection     = "connections/citrineos.yaml"

	statusPassed = "passed"
	statusFailed = "failed"
	failureWire  = "wire"

	exitPassed = 0
	exitFailed = 1

	storyMode = 0o600
)

// wrongStories want something that CitrineOS does not do, in each OCPP version.
// CitrineOS accepts every station on its endpoint without security.
func wrongStories() map[string]string {
	return map[string]string{
		"wrong_boot16": `Meta
    Name:      Boot refused in OCPP 1.6
    Id:        wrong_boot16
    Tags:      helper, wire-only
    Stations:  1
    Timeout:   30s

Scenario: The CSMS must refuse the station
    When  station "E2E16" connects to the CSMS
    And   station "E2E16" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Rejected" within 10 seconds
`,
		"wrong_boot201": `Meta
    Name:      Boot refused in OCPP 2.0.1
    Id:        wrong_boot201
    Tags:      ocpp2.0.1, helper, wire-only
    Stations:  1
    Timeout:   30s

Scenario: The CSMS must refuse the station
    When  station "E2E201" connects to the CSMS
    And   station "E2E201" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Rejected"} within 10 seconds
`,
	}
}

// storyResult is the part of a story in octane.json that the tests read.
type storyResult struct {
	TestID   string `json:"testId"`
	Status   string `json:"status"`
	Failure  string `json:"failure"`
	Findings any    `json:"findings"`
	Trace    trace  `json:"trace"`
}

// trace holds the OCPP messages of a story.
type trace struct {
	Frames []json.RawMessage `json:"frames"`
}

// TestShippedStoriesPass runs a story of the library that a correct CSMS passes,
// with its prerequisites, in each OCPP version.
func TestShippedStoriesPass(t *testing.T) {
	octane := build(t)

	for version, want := range map[string]string{
		"1.6":   "connector_status_available",
		"2.0.1": "customdata_received_accepted",
		"2.1":   "chargingstation_boot_accepted",
	} {
		// One version at a time: the stations of the stories have the same name.
		t.Run(version, func(t *testing.T) {
			// The id ends with "@2.1" when the story also runs in 2.0.1.
			got := run(t, octane, exitPassed, "--ocpp-version", version, "scenarios", "--story", want+"*")

			if !slices.ContainsFunc(got, func(one storyResult) bool {
				return strings.HasPrefix(one.TestID, want) && len(one.Trace.Frames) > 0
			}) {
				t.Errorf("%s has no result with OCPP messages", want)
			}

			for _, one := range got {
				if one.Status != statusPassed {
					t.Errorf("%s: %s, want %s: %v", one.TestID, one.Status, statusPassed, one.Findings)
				}
			}
		})
	}
}

// TestExampleStoryPasses runs the example that has only wire-level steps.
func TestExampleStoryPasses(t *testing.T) {
	got := run(t, build(t), exitPassed, "examples/stories/primitives_only.story")
	if len(got) != 1 || got[0].Status != statusPassed {
		t.Errorf("result = %+v, want one story that passed", got)
	}
}

// TestWrongStoriesFail checks the other half: a run fails when the CSMS does not
// do what a story says.
func TestWrongStoriesFail(t *testing.T) {
	dir := t.TempDir()

	for id, text := range wrongStories() {
		if err := os.WriteFile(filepath.Join(dir, id+".story"), []byte(text), storyMode); err != nil {
			t.Fatal(err)
		}
	}

	got := run(t, build(t), exitFailed, "--ocpp-version", "all", dir)
	if len(got) != len(wrongStories()) {
		t.Fatalf("%d results, want %d", len(got), len(wrongStories()))
	}

	for _, one := range got {
		if one.Status != statusFailed || one.Failure != failureWire {
			t.Errorf("%s: %s, failure %q: %v", one.TestID, one.Status, one.Failure, one.Findings)
		}
	}
}

// build returns the path of a new octane program with the race detector.
func build(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "octane")

	command := exec.CommandContext(t.Context(), "go", "build", "-race", "-o", path, "./cmd/octane")
	command.Dir = repositoryRoot

	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build octane: %v\n%s", err, output)
	}

	return path
}

// run runs "octane run" from the root of the repository, checks its exit code and
// that it writes every report format, and returns the stories of octane.json.
func run(t *testing.T, octane string, wantExit int, args ...string) []storyResult {
	t.Helper()

	// CitrineOS accepts a station that nobody registered, so the operator steps
	// have nothing to do.
	operator := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer operator.Close()

	reports := t.TempDir()
	args = append([]string{
		"run", "--connection", connection, "--control-endpoint", operator.URL,
		"--no-cache", "--report-dir", reports, "--report-format", "all",
	}, args...)

	command := exec.CommandContext(t.Context(), octane, args...)
	command.Dir = repositoryRoot

	output, err := command.CombinedOutput()

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("run octane: %v", err)
	}

	if got := command.ProcessState.ExitCode(); got != wantExit {
		t.Fatalf("exit code %d, want %d\n%s", got, wantExit, output)
	}

	for _, file := range []string{"junit.xml", "output.xml", "report.html", "report.md", "report.csv"} {
		if found, err := filepath.Glob(filepath.Join(reports, "*", file)); err != nil || len(found) != 1 {
			t.Errorf("%s: found %v, %v; want one file", file, found, err)
		}
	}

	found, err := filepath.Glob(filepath.Join(reports, "*", "octane.json"))
	if err != nil || len(found) != 1 {
		t.Fatalf("octane.json: found %v, %v; want one file\n%s", found, err, output)
	}

	text, err := os.ReadFile(found[0])
	if err != nil {
		t.Fatal(err)
	}

	var report struct {
		Stories []storyResult `json:"stories"`
	}

	if err := json.Unmarshal(text, &report); err != nil {
		t.Fatalf("read octane.json: %v", err)
	}

	return report.Stories
}
