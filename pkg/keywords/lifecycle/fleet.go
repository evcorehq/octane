// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

const (
	patternFleetCharges = "a fleet of {count:int} stations charges at the CSMS"

	// fleetPoll is the time between two looks at a fleet that starts, and
	// fleetLimit the longest time until all its stations charge.
	fleetPoll  = time.Second
	fleetLimit = 5 * time.Minute

	versionOfFleet = api.OCPP16
	statusAccepted = "Accepted"
)

var (
	errNoFleetServer = fmt.Errorf("no fleet server (--fleet-endpoint): %w", api.ErrNotSupported)
	errFleetDown     = errors.New("a station of the fleet stopped")
	errFleetSlow     = errors.New("the fleet does not charge")
)

func registerFleetKeywords() {
	registry.Register(api.Keyword{
		Pattern:     patternFleetCharges,
		Layer:       api.LayerDomain,
		OCPPVersion: anyVersion,
		Func:        fleetCharges,
	})
}

// fleetCharges implements:
//
//	a fleet of {count:int} stations charges at the CSMS
//
// It registers the stations and their id tokens like an operator step (ADR
// 0021), starts the fleet, and waits until the CSMS has accepted a
// transaction for every station. The stations go on charging until the story
// ends; the runner then stops them. Without a fleet server the story is
// skipped (ADR 0032).
func fleetCharges(ctx context.Context, state api.State, args api.Args) error {
	server := state.Fleet()
	if server == nil {
		return errNoFleetServer
	}

	count := args.Int("count")

	for _, identity := range server.Identities(count) {
		if err := prepareFleetStation(ctx, state, identity); err != nil {
			return err
		}
	}

	if err := server.StartFleet(ctx, count); err != nil {
		return fmt.Errorf("lifecycle: %w: %w", api.ErrSetup, err)
	}

	return awaitFleet(ctx, state, server, count)
}

// prepareFleetStation makes the CSMS know a station and its id token. An
// adapter that cannot register a station may stand before a CSMS that takes
// unknown stations, so the fleet still tries.
func prepareFleetStation(ctx context.Context, state api.State, identity api.FleetIdentity) error {
	// The fleet server connects its stations without credentials (ADR 0048).
	err := registerIdentity(ctx, state, identity.StationID, api.StationRegistration{
		OCPPVersion: versionOfFleet.String(), SecurityProfile: api.SecurityProfileNone,
	})

	switch {
	case errors.Is(err, api.ErrNotSupported):
		state.Logf("the CSMS must take the unknown station %q", identity.StationID)
	case err != nil:
		return err
	default:
	}

	return OperatorStep(
		state,
		fmt.Sprintf("provision idTag %q with status %q", identity.IDToken, statusAccepted),
		func(control api.Controller) error {
			return control.ProvisionIDToken(ctx, identity.IDToken, api.IDToken{
				OCPPVersion: versionOfFleet.String(), Status: statusAccepted,
			})
		},
	)
}

// awaitFleet waits until the CSMS has accepted count transactions.
func awaitFleet(ctx context.Context, state api.State, server api.FleetServer, count int) error {
	for deadline := state.Now().Add(fleetLimit); state.Now().Before(deadline); {
		now, err := server.FleetStatus(ctx)

		switch {
		case err != nil:
			return fmt.Errorf("lifecycle: %w: %w", api.ErrSetup, err)
		case now.Down > 0:
			return fmt.Errorf("lifecycle: %w: %s", errFleetDown, now.Reason)
		case now.Transactions >= count:
			return nil
		default:
		}

		if err = state.Sleep(ctx, fleetPoll); err != nil {
			return fmt.Errorf("lifecycle: wait for the fleet: %w", err)
		}
	}

	return fmt.Errorf("lifecycle: %w within %s", errFleetSlow, fleetLimit)
}
