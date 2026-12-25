// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// controlOCPPVersion is the OCPP version that OCPP 1.6 keywords register
// a station with through the control contract.
const controlOCPPVersion = "1.6"

// Keyword patterns for operator steps (ADR 0021).
const (
	patternOperatorProvisionedIDTag = "the operator has provisioned id token {idTag:string} with status {status:string}"
	patternOperatorRegistersStation = "the operator has registered station {station:string}"
	patternOperatorRegistersSecure  = patternOperatorRegistersStation + " with security profile {profile:int}"
	patternOperatorSetsBootAnswer   = "the operator has set the BootNotification answer for station {station:string}" +
		" to status {status:string} with interval {interval:int}"
	patternOperatorAsksCommand           = "the operator asks the CSMS to send {action:string} to station {station:string}"
	patternOperatorAsksCommandWithFields = patternOperatorAsksCommand + " with fields {fields:string}"
)

// Separators of the fields argument: name=value pairs, comma-separated.
const (
	fieldSeparator = ","
	valueSeparator = "="
)

func registerControlKeywords() {
	for _, keyword := range []api.Keyword{
		{Pattern: patternOperatorProvisionedIDTag, Func: operatorProvisionedIDTag},
		{Pattern: patternOperatorRegistersStation, Func: operatorRegistersStation},
		{Pattern: patternOperatorRegistersSecure, Func: operatorRegistersSecureStation},
		{Pattern: patternOperatorSetsBootAnswer, Func: operatorSetsBootAnswer},
		{Pattern: patternOperatorAsksCommand, Func: operatorAsksCommand},
		{Pattern: patternOperatorAsksCommandWithFields, Func: operatorAsksCommand},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// operatorProvisionedIDTag implements:
//
//	the operator has provisioned id token {idTag:string} with status {status:string}
//
// With a control endpoint it provisions the id token through the control
// contract (ADR 0021). Without one it logs the precondition for a person.
func operatorProvisionedIDTag(ctx context.Context, state api.State, args api.Args) error {
	idTag := unquote(args.String("idTag"))
	status := unquote(args.String("status"))

	return controlStep(
		state,
		fmt.Sprintf("provision idTag %q with status %q", idTag, status),
		func(control api.Controller) error { return control.ProvisionIDToken(ctx, idTag, status) },
	)
}

// operatorRegistersStation implements:
//
//	the operator has registered station {station:string}
//
// With a control endpoint it registers the station identity with the CSMS
// through the control contract (ADR 0021). Without one it logs the
// precondition for a person.
func operatorRegistersStation(ctx context.Context, state api.State, args api.Args) error {
	station := unquote(args.String("station"))

	return controlStep(
		state,
		fmt.Sprintf("register station %q for OCPP %s", station, controlOCPPVersion),
		func(control api.Controller) error {
			return control.RegisterStation(ctx, station, api.StationRegistration{OCPPVersion: controlOCPPVersion})
		},
	)
}

// operatorRegistersSecureStation implements:
//
//	the operator has registered station {station:string} with security profile {profile:int}
//
// It is operatorRegistersStation for a station that must use a security
// profile (OCPP 1.6 Security Whitepaper, section 2). For profiles 1 and 2 the
// station gets the password of OCTANE_STATION_PASSWORD (ADR 0027). For profile
// 3 the CSMS gets the serial number and the organization that the certificate
// of the station names (ADR 0028).
func operatorRegistersSecureStation(ctx context.Context, state api.State, args api.Args) error {
	station := unquote(args.String("station"))
	registration := api.StationRegistration{
		OCPPVersion:     controlOCPPVersion,
		SecurityProfile: args.Int("profile"),
	}

	switch registration.SecurityProfile {
	case api.SecurityProfileBasicAuth, api.SecurityProfileTLS:
		password, err := state.Security().Password()
		if err != nil {
			return fmt.Errorf("ocpp16: register station %q: %w", station, err)
		}

		registration.BasicAuthPassword = password
	case api.SecurityProfileClientCertificate:
		certificate, err := state.Security().Certificate()
		if err != nil {
			return fmt.Errorf("ocpp16: register station %q: %w", station, err)
		}

		registration.SerialNumber = certificate.Leaf.Subject.CommonName
		registration.OrganizationName = certificate.Leaf.Subject.Organization[0]
	default:
	}

	return controlStep(
		state,
		fmt.Sprintf(
			"register station %q for OCPP %s with security profile %d and the credentials of the run",
			station, controlOCPPVersion, registration.SecurityProfile,
		),
		func(control api.Controller) error { return control.RegisterStation(ctx, station, registration) },
	)
}

// operatorSetsBootAnswer implements:
//
//	the operator has set the BootNotification answer for station {station:string} to status {status:string} with interval {interval:int}
//
// With a control endpoint it sets how the CSMS answers the station's next
// BootNotification (OCPP 1.6 section 4.2) through the control contract
// (ADR 0021). Without one it logs the precondition for a person.
func operatorSetsBootAnswer(ctx context.Context, state api.State, args api.Args) error {
	station := unquote(args.String("station"))
	status := unquote(args.String("status"))
	interval := args.Int("interval")

	return controlStep(
		state,
		fmt.Sprintf("answer BootNotification of station %q with status %q and interval %d", station, status, interval),
		func(control api.Controller) error {
			return control.SetBootNotificationResponse(ctx, station, status, interval)
		},
	)
}

// operatorAsksCommand implements:
//
//	the operator asks the CSMS to send {action:string} to station {station:string}
//	the operator asks the CSMS to send {action:string} to station {station:string} with fields {fields:string}
//
// fields lists the top-level fields of the request payload as name=value
// pairs, separated by commas and written without spaces. Each value is a
// JSON value, for example connectorId=1,idTag="ABC". Without fields the
// payload is an empty object. With a control endpoint the keyword asks the
// CSMS to send the command through the control contract (ADR 0021). Without
// one it logs the operator action for a person. Either way the next step
// checks the CALL on the wire.
func operatorAsksCommand(ctx context.Context, state api.State, args api.Args) error {
	action := unquote(args.String("action"))
	station := unquote(args.String("station"))

	fields := ""
	if args.Has("fields") {
		fields = args.String("fields")
	}

	payload, err := fieldsToPayload(fields)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: %s: %w", action, err)
	}

	return controlStep(
		state,
		fmt.Sprintf("ask the CSMS to send %s to station %q with payload %s", action, station, payload),
		func(control api.Controller) error { return control.SendCommand(ctx, station, action, payload) },
	)
}

// errInvalidFields is returned when the fields argument is not a list of
// name=value pairs with JSON values.
var errInvalidFields = errors.New(`fields must be name=value pairs separated by commas, with JSON values, ` +
	`for example connectorId=1,idTag="ABC"`)

// fieldsToPayload turns name=value pairs into a JSON object with sorted
// keys, so the same fields always give the same payload. A repeated name is
// an error. A string value cannot hold a comma.
func fieldsToPayload(fields string) (json.RawMessage, error) {
	payload := map[string]json.RawMessage{}

	if fields != "" {
		for pair := range strings.SplitSeq(fields, fieldSeparator) {
			name, value, found := strings.Cut(pair, valueSeparator)
			if !found || name == "" || !json.Valid([]byte(value)) {
				return nil, fmt.Errorf("%w: got %q", errInvalidFields, pair)
			}

			if _, repeated := payload[name]; repeated {
				return nil, fmt.Errorf("%w: field %q appears twice", errInvalidFields, name)
			}

			payload[name] = json.RawMessage(value)
		}
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}

	return encoded, nil
}

// controlStep runs call through the control contract when one is
// configured, and otherwise logs what a person must do.
func controlStep(state api.State, what string, call func(api.Controller) error) error {
	control := state.Control()
	if control == nil {
		state.Logf("operator step (no control endpoint): a person must %s in the CSMS", what)

		return nil
	}

	if err := call(control); err != nil {
		return fmt.Errorf("ocpp16: operator step %q through the control contract: %w", what, err)
	}

	state.Logf("operator step done through the control contract: %s", what)

	return nil
}

// unquote removes one pair of double quotes around a story argument.
func unquote(value string) string {
	if len(value) >= len(`""`) && strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
		return value[1 : len(value)-1]
	}

	return value
}
