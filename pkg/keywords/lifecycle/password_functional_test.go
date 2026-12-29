// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// passwordMaker is an operator whose CSMS makes the password of a station, or
// takes the given one when password is empty.
type passwordMaker struct {
	mock.Controller

	password string
}

func (p *passwordMaker) RegisterStation(_ context.Context, _ string, station api.StationRegistration) error {
	if p.password != "" {
		station.UsePassword(p.password)
	}

	return nil
}

// The station connects with the password that the CSMS made (ADR 0047).
func Test_lifecycle_security_passwordOfTheCSMS(t *testing.T) {
	t.Parallel()

	const pattern = "the operator has registered station {station:string} with security profile {profile:int}"

	state := basicAuthState(t, http.StatusUnauthorized)

	state.SetControl(&passwordMaker{password: stationPassword})

	// The CSMS does not know the password of the configuration.
	security := state.Security()
	security.StationPassword = security.NextPassword()
	state.SetSecurity(security)

	if err := run(t, state, pattern, profileArgs(1)); err != nil {
		t.Fatal(err)
	}

	if err := run(t, state, patternConnectProfile, profileArgs(1)); err != nil {
		t.Fatalf("connect: %v", err)
	}

	if err := run(t, state, patternHandshake, map[string]any{"timeout": handshakeTimeout}); err != nil {
		t.Errorf("the station does not use the password: %v", err)
	}
}

// The last registration decides which password the station uses.
func Test_lifecycle_security_passwordOfTheLastRegistration(t *testing.T) {
	t.Parallel()

	const pattern = "the operator has registered station {station:string} with security profile {profile:int}"

	state := basicAuthState(t, http.StatusUnauthorized)

	for _, made := range []string{"another", ""} {
		state.SetControl(&passwordMaker{password: made})

		if err := run(t, state, pattern, profileArgs(1)); err != nil {
			t.Fatal(err)
		}
	}

	if err := run(t, state, patternConnectProfile, profileArgs(1)); err != nil {
		t.Fatalf("connect: %v", err)
	}

	if err := run(t, state, patternHandshake, map[string]any{"timeout": handshakeTimeout}); err != nil {
		t.Errorf("the station does not use the given password: %v", err)
	}
}

// A step that names no security profile takes the password of the CSMS too (ADR
// 0048).
func Test_lifecycle_security_passwordOfTheCSMSByDefault(t *testing.T) {
	t.Parallel()

	state := basicAuthState(t, http.StatusUnauthorized)
	state.SetControl(&passwordMaker{password: stationPassword})

	security := state.Security()
	security.StationPassword = security.NextPassword()
	security.DefaultProfile = api.SecurityProfileBasicAuth
	state.SetSecurity(security)

	station := map[string]any{"station": stationHandle}
	if err := run(t, state, "the operator has registered station {station:string}", station); err != nil {
		t.Fatal(err)
	}

	if err := run(t, state, patternConnect, station); err != nil {
		t.Errorf("the station does not use the password: %v", err)
	}
}
