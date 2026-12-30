// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// The patterns of the operator steps that every OCPP version has (ADR 0021).
const (
	provisionIDToken        = "the operator has provisioned id token {idTag:string}"
	withStatus              = " with status {status:string}"
	ofType                  = " of type {type:string}"
	inGroup                 = " in group {group:string} of type {groupType:string}"
	andAccount              = " and account {account:any}"
	patternProvisionIDToken = provisionIDToken + withStatus
	patternProvisionTyped   = provisionIDToken + ofType + withStatus
	patternProvisionGrouped = provisionIDToken + ofType + inGroup + withStatus
	patternProvisionAccount = patternProvisionTyped + andAccount
	patternProvisionMember  = provisionIDToken + " with parentIdTag {parentIdTag:string} and status {status:string}"
	patternRegisterStation  = "the operator has registered station {station:string}"
	patternRegisterSecure   = patternRegisterStation + " with security profile {profile:int}"
	patternSetBootAnswer    = "the operator has set the BootNotification answer for station {station:string}" +
		" to status {status:string} with interval {interval:int}"
)

func registerOperatorKeywords(version api.OCPPVersion) {
	for pattern, keyword := range map[string]api.Func{
		patternRegisterStation: operatorRegistersStation(version),
		patternRegisterSecure:  operatorRegistersSecureStation(version),
		patternSetBootAnswer:   operatorSetsBootAnswer,
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: version,
			Func:        keyword,
		})
	}
}

// registerIDTokenKeywords adds the steps that provision an id token of version.
// An idTag of OCPP 1.6 has no type and can have a parentIdTag. An id token of
// OCPP 2.x always has a type, and can have a group.
func registerIDTokenKeywords(version api.OCPPVersion) {
	patterns := map[api.OCPPVersion][]string{
		api.OCPP16:  {patternProvisionIDToken, patternProvisionMember},
		api.OCPP201: {patternProvisionTyped, patternProvisionGrouped},
		api.OCPP21:  {patternProvisionTyped, patternProvisionGrouped, patternProvisionAccount},
	}

	for _, pattern := range patterns[version] {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: version,
			Func:        operatorProvisionedIDTag(version),
		})
	}
}

// operatorProvisionedIDTag returns the keyword function, for id tokens of version,
// of:
//
//	the operator has provisioned id token {idTag:string} with status {status:string}
//	the operator has provisioned id token {idTag:string} with parentIdTag {parentIdTag:string} and status {status:string}
//	the operator has provisioned id token {idTag:string} of type {type:string} with status {status:string}
//	the operator has provisioned id token {idTag:string} of type {type:string} in group {group:string} of type {groupType:string} with status {status:string}
//	the operator has provisioned id token {idTag:string} of type {type:string} with status {status:string} and account {account:any}
//
// The account is a JSON object with what the CSMS knows about the driver in
// OCPP 2.1 (ADR 0031).
//
// With a control endpoint it provisions the id token through the control
// contract (ADR 0021). Without one it logs the precondition for a person.
func operatorProvisionedIDTag(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		idTag := args.String("idTag")
		token := api.IDToken{OCPPVersion: version.String(), Status: args.String("status")}
		what := fmt.Sprintf("provision id token %q of OCPP %s with status %q", idTag, version, token.Status)

		if args.Has("type") {
			token.Type = args.String("type")
			what += fmt.Sprintf(", of type %q", token.Type)
		}

		if args.Has("group") {
			token.GroupID = args.String("group")
			token.GroupType = args.String("groupType")
			what += fmt.Sprintf(", in group %q of type %q", token.GroupID, token.GroupType)
		}

		if args.Has("parentIdTag") {
			token.ParentIDTag = args.String("parentIdTag")
			what += fmt.Sprintf(", with parentIdTag %q", token.ParentIDTag)
		}

		if args.Has("account") {
			token.Account = json.RawMessage(args.String("account"))
			what += fmt.Sprintf(", with account %s", token.Account)
		}

		return OperatorStep(
			state,
			what,
			func(control api.Controller) error { return control.ProvisionIDToken(ctx, idTag, token) },
		)
	}
}

// operatorRegistersStation returns the keyword function, for stations of
// version, of:
//
//	the operator has registered station {station:string}
//
// With a control endpoint it registers the station identity, with the default
// security profile of the run (ADR 0048), with the CSMS through the control
// contract (ADR 0021). Without one it logs the precondition for a person.
func operatorRegistersStation(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		return registerStation(ctx, state, args.String("station"), version, state.Security().DefaultProfile)
	}
}

// operatorRegistersSecureStation returns the keyword function, for stations of
// version, of:
//
//	the operator has registered station {station:string} with security profile {profile:int}
//
// It is operatorRegistersStation for a station that must use a security
// profile (OCPP 1.6 Security Whitepaper, section 2; OCPP 2.0.1 Part 2, use
// case A00).
func operatorRegistersSecureStation(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		return registerStation(ctx, state, args.String("station"), version, args.Int("profile"))
	}
}

// registerStation registers station, with the credentials of the run for profile,
// with the CSMS. For profiles 1 and 2 the station then uses the password of
// OCTANE_STATION_PASSWORD (ADR 0027), unless the CSMS made one itself (ADR 0047).
func registerStation(
	ctx context.Context,
	state api.State,
	station string,
	version api.OCPPVersion,
	profile int,
) error {
	registration, err := state.Security().Registration(version, profile)
	if err != nil {
		return fmt.Errorf("lifecycle: register station %q: %w", station, err)
	}

	if profile == api.SecurityProfileClientCertificate {
		state.Stash(ownCertificateKey(station), true)
	}

	hasPassword := registration.BasicAuthPassword != ""
	if hasPassword {
		registration.UsePassword = func(made string) { registration.BasicAuthPassword = made }
	}

	err = registerIdentity(ctx, state, StationID(state, station), registration)
	if err == nil && hasPassword {
		SetStationPassword(state, station, registration.BasicAuthPassword)
	}

	return err
}

// registerIdentity registers the station that the CSMS knows by identity.
func registerIdentity(
	ctx context.Context, state api.State, identity string, registration api.StationRegistration,
) error {
	what := fmt.Sprintf("register station %q for OCPP %s", identity, registration.OCPPVersion)
	if registration.SecurityProfile != api.SecurityProfileNone {
		what += fmt.Sprintf(" with security profile %d and the credentials of the run", registration.SecurityProfile)
	}

	return OperatorStep(
		state, what,
		func(control api.Controller) error { return control.RegisterStation(ctx, identity, registration) },
	)
}

// operatorSetsBootAnswer implements:
//
//	the operator has set the BootNotification answer for station {station:string} to status {status:string} with interval {interval:int}
//
// With a control endpoint it sets how the CSMS answers the station's next
// BootNotification (OCPP 1.6 section 4.2, OCPP 2.0.1 use cases B01 to B03)
// through the control contract (ADR 0021). Without one it logs the
// precondition for a person.
func operatorSetsBootAnswer(ctx context.Context, state api.State, args api.Args) error {
	station := StationID(state, args.String("station"))
	status := args.String("status")
	interval := args.Int("interval")

	return OperatorStep(
		state,
		fmt.Sprintf("answer BootNotification of station %q with status %q and interval %d", station, status, interval),
		func(control api.Controller) error {
			return control.SetBootNotificationResponse(ctx, station, status, interval)
		},
	)
}

// OperatorStep does an operator step: it runs call through the control contract when one is
// configured, and otherwise logs what a person must do.
func OperatorStep(state api.State, what string, call func(api.Controller) error) error {
	control := state.Control()
	if control == nil {
		state.Logf("operator step (no control endpoint): a person must %s in the CSMS", what)

		return nil
	}

	if err := call(control); err != nil {
		return fmt.Errorf("operator step %q through the control contract: %w", what, err)
	}

	state.Logf("operator step done through the control contract: %s", what)

	return nil
}
