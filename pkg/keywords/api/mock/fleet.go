// SPDX-License-Identifier: MIT

package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// Fleet is an in-memory implementation of [api.FleetServer]. The zero value
// is ready to use and safe for concurrent use. Set the fields before use.
type Fleet struct {
	// Err is returned by StartFleet. Nil means success.
	Err error

	// Statuses are returned by FleetStatus, one after the other. The last
	// one is repeated.
	Statuses []api.FleetStatus

	mu      sync.Mutex
	started []int
	looks   int
	stops   int
}

// Started returns the number of stations of each fleet that was started.
func (f *Fleet) Started() []int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]int(nil), f.started...)
}

// Stops returns how often StopFleet was called.
func (f *Fleet) Stops() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.stops
}

// Identities implements [api.FleetServer]. The first station is FLEET1, with
// the id token TOKEN1.
func (*Fleet) Identities(count int) []api.FleetIdentity {
	identities := make([]api.FleetIdentity, count)
	for index := range identities {
		identities[index] = api.FleetIdentity{
			StationID: fmt.Sprintf("FLEET%d", index+1),
			IDToken:   fmt.Sprintf("TOKEN%d", index+1),
		}
	}

	return identities
}

// StartFleet implements [api.FleetServer].
func (f *Fleet) StartFleet(_ context.Context, count int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.started = append(f.started, count)

	return f.Err
}

// FleetStatus implements [api.FleetServer].
func (f *Fleet) FleetStatus(context.Context) (api.FleetStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.Statuses) == 0 {
		return api.FleetStatus{}, nil
	}

	status := f.Statuses[min(f.looks, len(f.Statuses)-1)]
	f.looks++

	return status, nil
}

// StopFleet implements [api.FleetServer].
func (f *Fleet) StopFleet(context.Context) (api.FleetStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.stops++

	return api.FleetStatus{Transactions: f.looks}, nil
}
