// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package clock_test

import (
	"fmt"
	"time"

	"github.com/evcorehq/octane/pkg/engine/clock"
)

// In a test, the time moves only when the test says so.
func ExampleDeterministic() {
	clk := clock.Deterministic(
		time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	)
	alarm := clk.After(time.Hour)

	clk.Advance(time.Hour)
	fmt.Println((<-alarm).Format(time.RFC3339))
	fmt.Println(clk.Now().Format(time.RFC3339))
	// Output:
	// 2026-01-01T01:00:00Z
	// 2026-01-01T01:00:00Z
}
