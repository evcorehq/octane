// SPDX-License-Identifier: MIT

package api

import "context"

// FleetServer runs a fleet of virtual charging stations next to the story
// (ADR 0032). pkg/fleet provides the gRPC implementation. A fleet only puts
// load on the CSMS; keywords decide every verdict from the frames of the
// story's own stations.
type FleetServer interface {
	// Identities returns what the CSMS must know before a fleet of count
	// stations starts.
	Identities(count int) []FleetIdentity

	// StartFleet starts count stations. Each one charges again and again
	// until StopFleet. A server runs one fleet at a time.
	StartFleet(ctx context.Context, count int) error

	// FleetStatus returns the counts of the fleet that runs.
	FleetStatus(ctx context.Context) (FleetStatus, error)

	// StopFleet stops the fleet and returns its last counts.
	StopFleet(ctx context.Context) (FleetStatus, error)
}

// FleetIdentity is a station of a fleet and the id token that its driver
// presents.
type FleetIdentity struct {
	StationID string
	IDToken   string
}

// FleetStatus counts what a fleet did.
type FleetStatus struct {
	// Transactions is the number of transactions that the CSMS accepted.
	Transactions int
	// Completed and Failed count the charging sessions that ended.
	Completed, Failed int
	// Down is the number of stations that failed or were stopped, and
	// Reason why the first of them did.
	Down   int
	Reason string
}
