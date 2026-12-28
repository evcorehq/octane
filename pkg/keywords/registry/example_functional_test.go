// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package registry_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// TestMain registers a keyword once, for the example.
func TestMain(m *testing.M) {
	registry.Register(api.Keyword{
		Pattern:     "station {station:string} takes a break",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func: func(context.Context, api.State, api.Args) error {
			return nil
		},
		Requirement: "",
	})
	m.Run()
}

// Find a keyword by the text of a step. When no keyword fits, the error names
// the closest one.
//
// A program registers its keywords once, when it starts. Here TestMain has
// registered "station {station:string} takes a break".
func ExampleResolve() {
	match, err := registry.Resolve(
		`station "CP01" takes a break`, api.OCPP16,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(match.Args.String("station"))

	_, err = registry.Resolve(`station "CP01" takes a brake`, api.OCPP16)

	var noMatch *registry.NoMatchError
	if errors.As(err, &noMatch) {
		fmt.Println("did you mean:", noMatch.Closest)
	}
	// Output:
	// CP01
	// did you mean: station {station:string} takes a break
}
