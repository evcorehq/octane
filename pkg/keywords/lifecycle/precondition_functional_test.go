// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	patternReachable  = "the CSMS is reachable"
	patternRegistered = "station {station:string} is registered to the CSMS"
	patternDisconnect = "Disconnect station {station:string}"
)

// The CSMS counts as reachable when the run has an endpoint for it.
func Test_lifecycle_csmsIsReachable(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()

	reachable := func() error {
		return resolveFunc(t, patternReachable)(context.Background(), state, api.NewArgs(nil))
	}

	if err := reachable(); err == nil {
		t.Error("no error without an endpoint")
	}

	state.SetCSMSBaseURL("ws://localhost:9210")

	if err := reachable(); err != nil {
		t.Errorf("with an endpoint: %v", err)
	}
}

// A station counts as registered while its connection is open.
func Test_lifecycle_stationIsRegistered(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.RegisterStation(stationHandle, mock.NewMockStation())

	if err := run(t, state, patternRegistered, nil); err != nil {
		t.Errorf("open connection: %v", err)
	}

	if err := run(t, state, patternDisconnect, nil); err != nil {
		t.Errorf("disconnect: %v", err)
	}

	if err := run(t, state, patternRegistered, nil); err == nil {
		t.Error("no error after the station disconnected")
	}
}
