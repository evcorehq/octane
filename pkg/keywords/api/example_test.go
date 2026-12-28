// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package api_test

import (
	"context"
	"fmt"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Write a keyword: a pattern, and the function that runs when a step matches
// it. The names in the pattern are the names of the arguments. Add the keyword
// to the story language with registry.Register.
func ExampleKeyword() {
	pause := api.Keyword{
		Pattern:     "station {station:string} takes a break of {time:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func: func(_ context.Context, state api.State, args api.Args) error {
			state.Logf("%s waits %s", args.String("station"), args.Duration("time"))

			return nil
		},
		Requirement: "",
	}

	// The registry makes the arguments from the text of the step.
	state := mock.NewMockState()
	err := pause.Func(context.Background(), state, api.NewArgs(map[string]any{
		"station": "CP01", "time": time.Minute,
	}))
	fmt.Println(state.Logs(), err)
	// Output:
	// [CP01 waits 1m0s] <nil>
}
