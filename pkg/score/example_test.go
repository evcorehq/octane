// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package score_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/score"
)

// The CSMS boots stations but refuses reservations.
func ExampleCalculate() {
	run := score.Run{
		{
			ID: "chargepoint_boot_accepted", OCPPVersion: "1.6",
			SpecRef: "OCPP-J 1.6 -4.2 BootNotification", Outcome: score.Passed,
		},
		{
			ID: "reservation_connector_accepted", OCPPVersion: "1.6",
			SpecRef: "OCPP-J 1.6 -5.13 ReserveNow", Outcome: score.Failed,
		},
	}

	report, err := score.Calculate([]score.Run{run}, score.Options{})
	if err != nil {
		fmt.Println(err)

		return
	}

	version := report.Versions[0]
	fmt.Printf("OCPP %s: %d of %d areas passed\n", version.OCPPVersion, version.AreasPassed, len(version.Areas))

	for _, area := range version.Areas {
		fmt.Println(area.Name, area.Passed)
	}
	// Output:
	// OCPP 1.6: 1 of 2 areas passed
	// Core true
	// Reservation false
}
