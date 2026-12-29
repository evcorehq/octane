// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// The patterns of the operator steps that only OCPP 2.1 has (ADR 0031).
const (
	patternLimits     = "the operator limits the transaction of station {station:string} to {payload:any}"
	patternProfileOn  = "the operator turns charging profiles on for station {station:string}"
	patternProfileOff = "the operator turns charging profiles off for station {station:string}"
	patternPays       = "a driver pays at the payment terminal for station {station:string} with {payload:any}"
	patternScans      = "a driver scans the QR code of station {station:string} with {payload:any}"
)

func registerOperator21() {
	for pattern, keyword := range map[string]api.Func{
		patternLimits:     withObject("limit the transaction of", api.Controller.LimitTransaction),
		patternProfileOn:  turnChargingProfiles(true),
		patternProfileOff: turnChargingProfiles(false),
		patternPays:       withObject("pay at the payment terminal for", api.Controller.Pay),
		patternScans:      withObject("scan the QR code of", api.Controller.ScanQRCode),
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: api.OCPP21,
			Func:        keyword,
		})
	}
}

// withObject returns the keyword function of these steps:
//
//	the operator limits the transaction of station {station:string} to {payload:any}
//	a driver pays at the payment terminal for station {station:string} with {payload:any}
//	a driver scans the QR code of station {station:string} with {payload:any}
//
// The payload is a JSON object, as ADR 0031 describes it. The step passes it
// to the control contract with call. The next steps check the wire.
func withObject(what string, call func(api.Controller, context.Context, string, json.RawMessage) error) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		station := lifecycle.StationID(state, args.String("station"))

		payload, err := buildPayload(state, args)
		if err != nil {
			return fmt.Errorf("operator step: %w", err)
		}

		return lifecycle.OperatorStep( //nolint:wrapcheck // the error names the step
			state,
			fmt.Sprintf("%s station %q with %s", what, station, payload),
			func(control api.Controller) error {
				return call(control, ctx, station, payload)
			},
		)
	}
}

// turnChargingProfiles returns the keyword function of these steps:
//
//	the operator turns charging profiles on for station {station:string}
//	the operator turns charging profiles off for station {station:string}
//
// When they are off, the CSMS answers the charging needs of an EV with
// NoChargingProfile (OCPP 2.1 Part 2, K18.FR.04 and K19.FR.04).
func turnChargingProfiles(provide bool) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		station := lifecycle.StationID(state, args.String("station"))

		return lifecycle.OperatorStep( //nolint:wrapcheck // the error names the step
			state,
			fmt.Sprintf("set that charging needs at station %q get a charging profile: %t", station, provide),
			func(control api.Controller) error {
				return control.ProvideChargingProfiles(ctx, station, provide)
			},
		)
	}
}
