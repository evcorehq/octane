// SPDX-License-Identifier: MIT

package runner

import (
	"context"
	"fmt"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// fleetStopLimit is the longest time that the stop of a fleet may take. The
// server stops up to 100 containers.
const fleetStopLimit = 2 * time.Minute

// storyFleet is the fleet server as one story sees it. It remembers whether
// the story started a fleet, so that no story stops the fleet of another.
type storyFleet struct {
	api.FleetServer

	isRunning bool
}

// newStoryFleet returns nil when there is no server.
func newStoryFleet(server api.FleetServer) *storyFleet {
	if server == nil {
		return nil
	}

	return &storyFleet{FleetServer: server, isRunning: false}
}

// StartFleet implements api.FleetServer.
func (f *storyFleet) StartFleet(ctx context.Context, count int) error {
	if err := f.FleetServer.StartFleet(ctx, count); err != nil {
		return fmt.Errorf("runner: %w", err)
	}

	f.isRunning = true

	return nil
}

// StopFleet implements api.FleetServer.
func (f *storyFleet) StopFleet(ctx context.Context) (api.FleetStatus, error) {
	f.isRunning = false

	status, err := f.FleetServer.StopFleet(ctx)
	if err != nil {
		return status, fmt.Errorf("runner: %w", err)
	}

	return status, nil
}

// Fleet implements api.State.
func (rs *runnerState) Fleet() api.FleetServer {
	if rs.fleet == nil {
		return nil // not a nil *storyFleet in an interface
	}

	return rs.fleet
}

// stopFleet stops the fleet that the story started, even when the run was
// canceled, and logs what the fleet did. The result of the story is already
// set.
func (rs *runnerState) stopFleet(ctx context.Context) {
	if rs.fleet == nil || !rs.fleet.isRunning {
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), fleetStopLimit)
	defer cancel()

	status, err := rs.fleet.StopFleet(ctx)
	if err != nil {
		rs.Logf("the fleet may still run: %v", err)

		return
	}

	rs.Logf(
		"the fleet had %d accepted transactions, %d completed and %d failed charging sessions, and %d stations that stopped",
		status.Transactions,
		status.Completed,
		status.Failed,
		status.Down,
	)
}
