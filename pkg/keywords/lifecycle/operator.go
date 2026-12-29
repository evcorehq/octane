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
	inGroup                 = " in group {group:string}"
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
	// The 2.x tokens have a group in place of a parentIdTag.
	if version == api.OCPP16 {
		registry.Register(api.Keyword{
			Pattern:     patternProvisionMember,
			Layer:       api.LayerDomain,
			OCPPVersion: version,
			Func:        operatorProvisionedIDTag,
		})
	}

	for pattern, keyword := range map[string]api.Func{
		patternProvisionIDToken: operatorProvisionedIDTag,
		patternRegisterStation:  operatorRegistersStation(version),
		patternRegisterSecure:   operatorRegistersSecureStation(version),
		patternSetBootAnswer:    operatorSetsBootAnswer,
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: version,
			Func:        keyword,
		})
	}
}

// registerIDTokenKeywords adds the steps that provision an id token with a
// type, which OCPP 1.6 does not have.
func registerIDTokenKeywords(version api.OCPPVersion) {
	patterns := []string{patternProvisionTyped, patternProvisionGrouped}
	if version == api.OCPP21 {
		patterns = append(patterns, patternProvisionAccount)
	}

	for _, pattern := range patterns {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: version,
			Func:        operatorProvisionedIDTag,
		})
	}
}

// operatorProvisionedIDTag implements:
//
//	the operator has provisioned id token {idTag:string} with status {status:string}
//	the operator has provisioned id token {idTag:string} with parentIdTag {parentIdTag:string} and status {status:string}
//	the operator has provisioned id token {idTag:string} of type {type:string} with status {status:string}
//	the operator has provisioned id token {idTag:string} of type {type:string} in group {group:string} with status {status:string}
//	the operator has provisioned id token {idTag:string} of type {type:string} with status {status:string} and account {account:any}
//
// The account is a JSON object with what the CSMS knows about the driver in
// OCPP 2.1 (ADR 0031).
//
// With a control endpoint it provisions the id token through the control
// contract (ADR 0021). Without one it logs the precondition for a person.
func operatorProvisionedIDTag(ctx context.Context, state api.State, args api.Args) error {
	idTag := args.String("idTag")
	token := api.IDToken{Status: args.String("status")}
	what := fmt.Sprintf("provision idTag %q with status %q", idTag, token.Status)

	if args.Has("type") {
		token.Type = args.String("type")
		what += fmt.Sprintf(", of type %q", token.Type)
	}

	if args.Has("group") {
		token.GroupID = args.String("group")
		what += fmt.Sprintf(", in group %q", token.GroupID)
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

// operatorRegistersStation returns the keyword function, for stations of
// version, of:
//
//	the operator has registered station {station:string}
//
// With a control endpoint it registers the station identity with the CSMS
// through the control contract (ADR 0021). Without one it logs the
// precondition for a person.
func operatorRegistersStation(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		return registerStation(ctx, state, StationID(state, args.String("station")), version)
	}
}

// registerStation registers station, without a security profile, with the CSMS.
func registerStation(ctx context.Context, state api.State, station string, version api.OCPPVersion) error {
	return OperatorStep(
		state,
		fmt.Sprintf("register station %q for OCPP %s", station, version),
		func(control api.Controller) error {
			return control.RegisterStation(ctx, station, api.StationRegistration{OCPPVersion: version.String()})
		},
	)
}

// operatorRegistersSecureStation returns the keyword function, for stations of
// version, of:
//
//	the operator has registered station {station:string} with security profile {profile:int}
//
// It is operatorRegistersStation for a station that must use a security
// profile (OCPP 1.6 Security Whitepaper, section 2; OCPP 2.0.1 Part 2, use
// case A00). For profiles 1 and 2 the station gets the password of
// OCTANE_STATION_PASSWORD (ADR 0027), unless the CSMS makes one itself (ADR
// 0047). For profile 3 the CSMS gets the serial
// number and the organization that the certificate of the station names (ADR
// 0028).
func operatorRegistersSecureStation(version api.OCPPVersion) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		station := args.String("station")
		registration := api.StationRegistration{
			OCPPVersion:     version.String(),
			SecurityProfile: args.Int("profile"),
		}

		switch registration.SecurityProfile {
		case api.SecurityProfileBasicAuth, api.SecurityProfileTLS:
			password, err := state.Security().Password()
			if err != nil {
				return fmt.Errorf("lifecycle: register station %q: %w", station, err)
			}

			registration.BasicAuthPassword = password
			registration.UsePassword = func(made string) { registration.BasicAuthPassword = made }
		case api.SecurityProfileClientCertificate:
			certificate, err := state.Security().Certificate()
			if err != nil {
				return fmt.Errorf("lifecycle: register station %q: %w", station, err)
			}

			state.Stash(ownCertificateKey(station), true)

			registration.SerialNumber = certificate.Leaf.Subject.CommonName
			registration.OrganizationName = certificate.Leaf.Subject.Organization[0]
		default:
		}

		identity := StationID(state, station)

		err := OperatorStep(
			state,
			fmt.Sprintf(
				"register station %q for OCPP %s with security profile %d and the credentials of the run",
				identity, version.String(), registration.SecurityProfile,
			),
			func(control api.Controller) error {
				return control.RegisterStation(ctx, identity, registration)
			},
		)
		if err == nil && registration.BasicAuthPassword != "" {
			SetStationPassword(state, station, registration.BasicAuthPassword)
		}

		return err
	}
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
