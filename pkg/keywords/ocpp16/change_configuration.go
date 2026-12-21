// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsEnqueuesChangeConfiguration implements:
//
//	the CSMS sends ChangeConfiguration with key {key:string} and value {value:string} to station {station:string} within {timeout:duration}
//
// It waits for a ChangeConfiguration CALL, reads it as
// ChangeConfiguration.req (OCPP 1.6 section 6.9), checks key and value,
// and stashes the uniqueID for the subsequent response keyword. Keys are
// compared without regard to case: key is a CiString50Type (section 2.2).
func csmsEnqueuesChangeConfiguration(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	key := args.String("key")
	value := args.String("value")
	station := args.String("station")
	timeout := args.Duration("timeout")

	req, err := receiveCSMSRequest[changeconfiguration.Req](
		ctx, state, station, ocpp16json.ActionChangeConfiguration, timeout,
	)
	if err != nil {
		return err
	}

	if got := req.Key().Value(); !equalCiString(got, key) {
		return fmt.Errorf(
			"ocpp16: station %q: ChangeConfiguration key: want %q, got %q",
			station, key, got,
		)
	}

	if got := req.Value().Value(); got != value {
		return fmt.Errorf(
			"ocpp16: station %q: ChangeConfiguration value: want %q, got %q",
			station, value, got,
		)
	}

	return nil
}

// stationRespondsToChangeConfiguration implements:
//
//	station {station:string} responds to ChangeConfiguration with status {status:string}
//
// It sends a ChangeConfiguration.conf (OCPP 1.6 section 6.10) with the
// given status for the pending ChangeConfiguration CALL. A status that is
// not a ConfigurationStatus (section 7.22) fails the step before anything
// is sent.
func stationRespondsToChangeConfiguration(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	status := args.String("status")

	conf, err := changeconfiguration.NewConf(changeconfiguration.ConfFields{
		Status: ocpp16types.ConfigurationStatus(status),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: ChangeConfiguration.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionChangeConfiguration, conf)
}
