// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package runner

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Each request about a station names its identity, not its name in the story.
func TestRunnerState_controlTakesTheIdentity(t *testing.T) {
	t.Parallel()

	recorded := &mock.Controller{}
	state := newRunnerState(clock.Real(), "", recorded, api.Security{StationID: "EVSE-7"}, nil)
	control, ctx, body := state.Control(), t.Context(), json.RawMessage(`{}`)

	for name, call := range map[string]func(station string) error{
		"RegisterStation": func(station string) error {
			return control.RegisterStation(ctx, station, api.StationRegistration{OCPPVersion: "1.6"})
		},
		"SetBootNotificationResponse": func(station string) error {
			return control.SetBootNotificationResponse(ctx, station, "Accepted", 1)
		},
		"SendCommand":             func(station string) error { return control.SendCommand(ctx, station, "Reset", body) },
		"LimitTransaction":        func(station string) error { return control.LimitTransaction(ctx, station, body) },
		"ProvideChargingProfiles": func(station string) error { return control.ProvideChargingProfiles(ctx, station, true) },
		"Pay":                     func(station string) error { return control.Pay(ctx, station, body) },
		"ScanQRCode":              func(station string) error { return control.ScanQRCode(ctx, station, body) },
	} {
		for station, want := range map[string]string{"CP01": "EVSE-7", "CP02": "CP02"} {
			if err := call(station); err != nil {
				t.Fatalf("%s: %v", name, err)
			}

			calls := recorded.Calls()
			if last := calls[len(calls)-1]; last.Operation != name || last.Args[0] != want {
				t.Errorf("%s for %s: call %+v, want station %q", name, station, last, want)
			}
		}
	}

	if err := control.ProvisionIDToken(ctx, "CP01", api.IDToken{Status: "Accepted"}); err != nil {
		t.Fatal(err)
	}

	// An id token is not a station.
	calls := recorded.Calls()
	if last := calls[len(calls)-1]; !slices.Contains(last.Args, "CP01") {
		t.Errorf("ProvisionIDToken: call %+v, want id token CP01", last)
	}
}
