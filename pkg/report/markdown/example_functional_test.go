// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package markdown_test

import (
	"fmt"
	"os"
	"time"

	"github.com/evcorehq/octane/pkg/report/markdown"
	"github.com/evcorehq/octane/pkg/report/model"
)

// Write the summary for a pull request. A program gets the Report from
// model.FromRunner. This one has a story that failed.
func ExampleWrite() {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	report := &model.Report{
		SchemaVersion: 1,
		OctaneVersion: "v0.4.0",
		RunID:         "run-1",
		Suite:         "smoke",
		Target:        "ws://localhost:8080",
		OCPPVersions:  []string{"1.6"},
		StartedAt:     start,
		FinishedAt:    start.Add(time.Second),
		Summary: model.Summary{
			Total: 1, Failed: 1,
		},
		Stories: []model.StoryReport{{
			TestID:      "chargepoint_boot_accepted",
			Name:        "The CSMS accepts a charge point",
			ScopeKey:    "CP01",
			Scope:       "CP01",
			OCPPVersion: "1.6",
			SpecRef:     "OCPP-J 1.6 -4.2 BootNotification",
			Category:    "Provisioning",
			Status:      model.StatusFailed,
			Failure:     "wire",
			CacheStatus: "miss",
			StartedAt:   start,
			FinishedAt:  start.Add(time.Second),
			Findings: []model.Finding{{
				Message:  "no answer within 30 seconds",
				Severity: model.SeverityError,
			}},
		}},
	}

	err := markdown.Write(os.Stdout, report)
	if err != nil {
		fmt.Println(err)
	}
	// Output:
	// # OCTANE conformance report
	//
	// **0 of 1 stories passed (0.0%).** Failed: 1. Setup errors: 0. Skipped: 0.
	//
	// ## Results
	//
	// | OCPP | Category | Passed | Failed | Setup errors | Skipped | Total |
	// | --- | --- | ---: | ---: | ---: | ---: | ---: |
	// | 1.6 | Provisioning | 0 | 1 | 0 | 0 | 1 |
	//
	// ## Failed
	//
	// - `chargepoint_boot_accepted (CP01)`, OCPP 1.6, `OCPP-J 1.6 -4.2 BootNotification`\
	//   `no answer within 30 seconds`
	//
	// ## Run
	//
	// - CSMS: `ws://localhost:8080`
	// - Test suite: `smoke`
	// - OCTANE: `v0.4.0`
	// - Run id: `run-1`
	// - Started: `2026-01-01T00:00:00Z`
	// - Finished: `2026-01-01T00:00:01Z`
	// - Duration: `1s`
	// - Cache: hits 0, misses 0
}
