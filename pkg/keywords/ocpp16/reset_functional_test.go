// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Test_stationRespondsToReset_errorWithNoStash verifies that the respond keyword
// returns an error when no uniqueID is stashed.
func Test_stationRespondsToReset_errorWithNoStash(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternStationRespondsReset)
	args := api.NewArgs(map[string]any{
		"station": stationHandle,
		"status":  statusAccepted,
	})

	err := fn(context.Background(), state, args)
	if err == nil {
		t.Error(
			"stationRespondsToReset: want error without prior enqueue, got nil",
		)
	}
}
