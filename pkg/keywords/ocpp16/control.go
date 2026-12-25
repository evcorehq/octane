// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Keyword patterns for operator steps (ADR 0021).
const (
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
		{Pattern: patternOperatorAsksCommand, Func: operatorAsksCommand},
		{Pattern: patternOperatorAsksCommandWithFields, Func: operatorAsksCommand},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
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

	return lifecycle.OperatorStep(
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

// unquote removes one pair of double quotes around a story argument.
func unquote(value string) string {
	if len(value) >= len(`""`) && strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
		return value[1 : len(value)-1]
	}

	return value
}
