// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"crypto/tls"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// ownStationState is a state of a run in which each story has its own stations.
type ownStationState struct{ *mock.State }

func (ownStationState) StationID(handle string) string {
	return handle + "-own"
}

// A CSMS can want the identity of the station in its certificate, so a station
// with a certificate keeps its name (ADR 0046).
func Test_lifecycle_StationID_certificate(t *testing.T) {
	t.Parallel()

	const pattern = "the operator has registered station {station:string} with security profile {profile:int}"

	for profile, want := range map[int]string{1: stationHandle + "-own", 3: stationHandle} {
		state := ownStationState{certificateState(t, tls.RequireAndVerifyClientCert)}
		security := state.Security()
		security.StationPassword = stationPassword
		state.SetSecurity(security)

		adapter := &mock.Controller{}
		state.SetControl(adapter)

		err := resolveFunc(t, pattern)(t.Context(), state, api.NewArgs(map[string]any{
			"station": stationHandle, "profile": profile,
		}))
		if err != nil {
			t.Fatal(err)
		}

		if calls := adapter.Calls(); len(calls) != 1 || calls[0].Args[0] != want {
			t.Errorf("profile %d: calls %v, want one for %s", profile, calls, want)
		}

		if got := lifecycle.StationID(state, stationHandle); got != want {
			t.Errorf("profile %d: identity %s, want %s", profile, got, want)
		}
	}
}

// Without a control endpoint a person does the steps, and needs the identity that
// the CSMS sees.
func Test_operatorSteps_nameTheIdentity(t *testing.T) {
	t.Parallel()

	for pattern, args := range map[string]map[string]any{
		"the operator has registered station {station:string}": {"station": stationHandle},
		"the operator has registered station {station:string} with security profile {profile:int}": {
			"station": stationHandle, "profile": 1,
		},
		"the operator has set the BootNotification answer for station {station:string} to status {status:string} " +
			"with interval {interval:int}": {"station": stationHandle, "status": "Pending", "interval": 30},
	} {
		state := ownStationState{mock.NewMockState()}
		security := state.Security()
		security.StationPassword = stationPassword
		state.SetSecurity(security)

		if err := resolveFunc(t, pattern)(t.Context(), state, api.NewArgs(args)); err != nil {
			t.Fatal(err)
		}

		if logs := state.Logs(); len(logs) != 1 || !strings.Contains(logs[0], `"`+stationHandle+`-own"`) {
			t.Errorf("%s: logs %q, want the identity", pattern, logs)
		}
	}
}

// With security profile 3 as the default, each station has the certificate, so
// it keeps the identity of the run (ADR 0048).
func Test_lifecycle_StationID_defaultCertificate(t *testing.T) {
	t.Parallel()

	state := ownStationState{mock.NewMockState()}
	state.SetSecurity(api.Security{DefaultProfile: api.SecurityProfileClientCertificate, StationID: "EVSE-7"})

	if got := lifecycle.StationID(state, stationHandle); got != "EVSE-7" {
		t.Errorf("identity %s, want EVSE-7", got)
	}
}
