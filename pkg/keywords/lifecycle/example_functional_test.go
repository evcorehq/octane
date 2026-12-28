// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Find the keyword of a step.
//
// A program calls Register once when it starts. Here TestMain has done so.
func ExampleRegister() {
	match, err := registry.Resolve(
		`station "CP01" connects to the CSMS`,
		api.OCPP16,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(match.Keyword.Pattern)
	fmt.Println(match.Args.String("station"))
	// Output:
	// station {station:string} connects to the CSMS
	// CP01
}
