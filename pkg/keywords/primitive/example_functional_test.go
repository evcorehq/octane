// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package primitive_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Find the keyword of a step. The step works for every OCPP version.
//
// A program calls Register once when it starts. Here TestMain has done so.
func ExampleRegister() {
	match, err := registry.Resolve(
		`wait 2s`,
		api.OCPP16,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(match.Keyword.Pattern)
	fmt.Println(match.Args.Duration("duration"))
	// Output:
	// wait {duration:duration}
	// 2s
}
