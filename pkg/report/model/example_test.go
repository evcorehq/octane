// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package model_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// Make the report of a run. The result comes from runner.Run. The report keeps
// the scheme and the host of the CSMS, and leaves out the password.
func ExampleFromRunner() {
	result := &runner.RunResult{
		RunID: "run-1",
		Stories: []runner.StoryResult{{
			TestID: "chargepoint_boot_accepted",
			Status: runner.StatusPassed,
		}},
		Summary: runner.Summary{Total: 1, Passed: 1},
	}

	report := model.FromRunner(result, model.Options{
		OctaneVersion: "v0.4.0",
		Endpoint:      "wss://user:secret@csms.example/ocpp",
	})
	fmt.Println(report.Target)
	fmt.Println(report.Summary.Passed, "of", report.Summary.Total)
	fmt.Println(report.Stories[0].TestID, report.Stories[0].Status)
	// Output:
	// wss://csms.example
	// 1 of 1
	// chargepoint_boot_accepted passed
}
