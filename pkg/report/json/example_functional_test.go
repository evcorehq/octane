// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package reportjson_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	reportjson "github.com/evcorehq/octane/pkg/report/json"
	"github.com/evcorehq/octane/pkg/report/model"
)

// Write octane.json, and read a value from it. A program gets the Report from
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

	var out bytes.Buffer

	err := reportjson.Write(&out, report)
	if err != nil {
		fmt.Println(err)

		return
	}

	var read struct {
		Summary map[string]any `json:"summary"`
	}

	err = json.Unmarshal(out.Bytes(), &read)
	fmt.Println(read.Summary["failed"], err)
	// Output:
	// 1 <nil>
}
