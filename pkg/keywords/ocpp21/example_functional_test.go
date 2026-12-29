// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp21_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Find the keyword of a step of an OCPP 2.1 story.
//
// A program calls Register once when it starts. Here TestMain has done so.
func ExampleRegister() {
	match, err := registry.Resolve(
		`station "CP01" sends Heartbeat`,
		api.OCPP21,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(match.Keyword.Pattern)
	fmt.Println(match.Args.String("station"))
	// Output:
	// station {station:string} sends {action:string}
	// CP01
}
