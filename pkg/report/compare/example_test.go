// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package compare_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/report/compare"
)

// ExampleCompare compares a CitrineOS run with another CSMS's run of the
// same story. The message ids, the timestamps and the interval differ, so
// they are ignored; the BootNotification status differs, so it is reported.
func ExampleCompare() {
	base := []byte(`{"schemaVersion": 1, "stories": [{
		"testId": "boot_notification_accepted", "scopeKey": "CP01",
		"status": "passed", "tracePresent": true, "trace": {"frames": [
			[2, "1", "BootNotification", {"chargePointModel": "M", "chargePointVendor": "V"}],
			[3, "1", {"currentTime": "2026-12-20T10:00:00Z", "interval": 300, "status": "Accepted"}]
		]}}]}`)

	other := []byte(`{"schemaVersion": 1, "stories": [{
		"testId": "boot_notification_accepted", "scopeKey": "CP01",
		"status": "passed", "tracePresent": true, "trace": {"frames": [
			[2, "a7", "BootNotification", {"chargePointModel": "M", "chargePointVendor": "V"}],
			[3, "a7", {"currentTime": "2026-12-21T08:30:00Z", "interval": 60, "status": "Pending"}]
		]}}]}`)

	diffs, err := compare.Compare(base, other, compare.Options{})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, diff := range diffs {
		fmt.Println(diff)
	}
	// Output:
	// boot_notification_accepted/CP01: frame 2: CALLRESULT BootNotification: payload.status is "Accepted" in base, "Pending" in other
}
