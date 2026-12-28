// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp201_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Find the keyword of a step of an OCPP 2.0.1 story.
//
// A program calls Register once when it starts. Here TestMain has done so.
func ExampleRegister() {
	match, err := registry.Resolve(
		`station "CP01" sends Heartbeat`,
		api.OCPP201,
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
