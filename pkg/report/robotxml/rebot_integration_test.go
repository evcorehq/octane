// SPDX-License-Identifier: MIT

//go:build !unit && !functional

// Integration test (docs/testing.md section 1): it starts a container that
// runs Robot Framework's rebot on the Robot XML that OCTANE writes.
//
// Task: T-007-33.
package robotxml_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/report"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// rebotImage is the Docker image used to run rebot for Robot Framework XML
// validation. Robot Framework publishes no official image with rebot 7, so
// the test uses ppodgorsek/robot-framework, pinned by digest (rebot 7.3.2).
const rebotImage = "ppodgorsek/robot-framework:7.3.1@sha256:" +
	"5c41efcd08dffc4b3e354ab2614c433791fd969e3d01578d105f342d12c167b0"

// requireDockerEnv makes the test fail, instead of skip, when Docker is
// missing. make test-integration, make test-coverage and CI set it.
const requireDockerEnv = "TESTDB_REQUIRE_DOCKER"

// dockerProbeTimeout bounds the docker info call that checks the daemon.
const dockerProbeTimeout = 30 * time.Second

// requireDocker skips the test when no Docker daemon answers, or fails it
// when requireDockerEnv is set to 1.
func requireDocker(t *testing.T) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), dockerProbeTimeout)
	defer cancel()

	err := exec.CommandContext(ctx, "docker", "info").Run()
	if err == nil {
		return
	}

	if os.Getenv(requireDockerEnv) == "1" {
		t.Fatalf("docker is required (%s=1): %v", requireDockerEnv, err)
	}

	t.Skipf("docker is not available, skipping: %v", err)
}

// fixedRebotTime returns a deterministic time for the rebot test fixture.
func fixedRebotTime(offsetSeconds int) time.Time {
	base := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	return base.Add(time.Duration(offsetSeconds) * time.Second)
}

// buildRebotResult constructs a minimal runner.RunResult suitable for rebot
// validation: one passed story, one failed story.
func buildRebotResult() *runner.RunResult {
	return &runner.RunResult{
		RunID:      "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		StartedAt:  fixedRebotTime(0),
		FinishedAt: fixedRebotTime(30),
		Summary: runner.Summary{
			Total:     2,
			Passed:    1,
			Failed:    1,
			Skipped:   0,
			CacheHits: 0,
		},
		Stories: []runner.StoryResult{
			{
				Order:       0,
				TestID:      "tc_boot_notification",
				ScopeKey:    "CP01",
				OCPPVersion: "1.6",
				Status:      runner.StatusPassed,
				CacheStatus: runner.CacheMiss,
				StartedAt:   fixedRebotTime(0),
				FinishedAt:  fixedRebotTime(10),
				Findings:    nil,
				Trace:       nil,
				Cause:       "",
				CauseChain:  nil,
			},
			{
				Order:       1,
				TestID:      "tc_heartbeat",
				ScopeKey:    "CP01",
				OCPPVersion: "1.6",
				Status:      runner.StatusFailed,
				CacheStatus: runner.CacheMiss,
				StartedAt:   fixedRebotTime(10),
				FinishedAt:  fixedRebotTime(20),
				Findings: []runner.Finding{
					{
						Message:  "heartbeat interval mismatch: got 600, want 300",
						Severity: "error",
					},
				},
				Trace:      nil,
				Cause:      "",
				CauseChain: nil,
			},
		},
	}
}

// TestRebot_RobotXML pipes the Robot XML output through Docker rebot and
// asserts that rebot reads it: rebot exits cleanly and counts one passed and
// one failed test (ADR 0024).
//
// It skips when no Docker daemon answers, unless TESTDB_REQUIRE_DOCKER=1.
func TestRebot_RobotXML(t *testing.T) {
	t.Parallel()

	requireDocker(t)

	inDir := t.TempDir()
	outDir := t.TempDir()

	result := buildRebotResult()

	formats, err := report.Select([]string{"robot"})
	if err != nil {
		t.Fatalf("Select: %v", err)
	}

	writeErr := report.WriteFiles(inDir, model.FromRunner(result, model.Options{}), formats)
	if writeErr != nil {
		t.Fatalf("WriteFiles: %v", writeErr)
	}

	xmlPath := filepath.Join(inDir, "output.xml")

	_, statErr := os.Stat(xmlPath)
	if statErr != nil {
		t.Fatalf("output.xml not created: %v", statErr)
	}

	// Run: docker run --rm --user <uid>:<gid> --entrypoint rebot \
	//   -v <inDir>:/in:ro \
	//   -v <outDir>:/out \
	//   <image> --nostatusrc --outputdir /out --output rebot.xml \
	//   /in/output.xml
	// The container runs as the test's user, so it can write to outDir.
	// Without --nostatusrc the exit code of rebot is the number of failed
	// tests; with it, a code other than zero means rebot could not read the
	// file.
	user := strconv.Itoa(os.Getuid()) + ":" + strconv.Itoa(os.Getgid())

	cmd := exec.CommandContext(
		t.Context(),
		"docker", "run", "--rm",
		"--user", user,
		"--entrypoint", "rebot",
		"-v", inDir+":/in:ro",
		"-v", outDir+":/out",
		rebotImage,
		"--nostatusrc", "--outputdir", "/out", "--output", "rebot.xml",
		"/in/output.xml",
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf(
			"rebot exited with error: %v\noutput:\n%s",
			err, string(out),
		)
	}

	// rebot reports a file it cannot read, or reads only in part, with an
	// [ ERROR ] or [ WARN ] line.
	combined := string(out)
	if strings.Contains(combined, "ERROR") ||
		strings.Contains(combined, "WARN") {
		t.Errorf("rebot output contained error indicators:\n%s", combined)
	}

	// rebot writes what it read to rebot.xml, with its own statistics: one
	// passed story, one failed story, and the finding as the failure message.
	rebotXML, readErr := os.ReadFile(filepath.Join(outDir, "rebot.xml"))
	if readErr != nil {
		t.Fatalf("reading the output of rebot: %v", readErr)
	}

	for _, want := range []string{
		`<stat pass="1" fail="1" skip="0">All Tests</stat>`,
		"heartbeat interval mismatch: got 600, want 300</status>",
	} {
		if !strings.Contains(string(rebotXML), want) {
			t.Errorf("the output of rebot lacks %q:\n%s", want, rebotXML)
		}
	}
}
