// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package report_test contains black-box tests for the report emitter layer.
package report_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/evcorehq/octane/pkg/report"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// Test_report_WriteFiles_ConcurrentDistinctRunIDs asserts that runs that write
// their reports below the same directory at the same time do not disturb each
// other.
func Test_report_WriteFiles_ConcurrentDistinctRunIDs(t *testing.T) {
	t.Parallel()

	sharedDir := t.TempDir()

	var workGroup sync.WaitGroup

	for index := range 10 {
		workGroup.Go(func() {
			runID := fmt.Sprintf("run-%02d", index)
			outDir := filepath.Join(sharedDir, runID)

			rep := model.FromRunner(&runner.RunResult{RunID: runID}, model.Options{})
			if err := report.WriteFiles(outDir, rep, report.Formats()); err != nil {
				t.Errorf("%s: %v", runID, err)
			}
		})
	}

	workGroup.Wait()

	files, err := filepath.Glob(filepath.Join(sharedDir, "*", "octane.json"))
	if err != nil || len(files) != 10 {
		t.Fatalf("reports = %v, %v; want 10", files, err)
	}

	for _, file := range files {
		data, err := os.ReadFile(filepath.Clean(file))
		if err != nil {
			t.Fatal(err)
		}

		var got struct {
			RunID string `json:"runId"`
		}

		if err := json.Unmarshal(data, &got); err != nil || got.RunID != filepath.Base(filepath.Dir(file)) {
			t.Errorf("%s: runId %q, %v", file, got.RunID, err)
		}
	}
}
