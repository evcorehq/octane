// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package mock_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Test a keyword without a CSMS: queue what the CSMS answers, run the code of
// the keyword, and look at what it sent.
func Example() {
	ctx := context.Background()
	state := mock.NewMockState()
	wire := mock.NewMockStation()
	state.RegisterStation("CP01", wire)
	wire.QueueFrame([]any{"the answer of the CSMS"})

	// This is the code of a keyword.
	station, err := state.Station("CP01")
	if err != nil {
		fmt.Println(err)

		return
	}

	err = station.Send(ctx, []any{"the message of the station"})
	if err != nil {
		fmt.Println(err)

		return
	}

	answer, err := station.Expect(ctx)
	fmt.Println(answer, err)

	// This is what the test checks.
	fmt.Println(wire.SentFrames())
	// Output:
	// [the answer of the CSMS] <nil>
	// [[the message of the station]]
}
