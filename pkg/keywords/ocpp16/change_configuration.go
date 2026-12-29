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

// csmsSendsChangeConfiguration implements:
//
//	the CSMS sends ChangeConfiguration with key {key:string} and value {value:string} to station {station:string} within {timeout:duration}
//
// It waits for a ChangeConfiguration CALL with this key and value, reads it as
// ChangeConfiguration.req (OCPP 1.6 section 6.9), and stashes the uniqueID
// for the subsequent response keyword. Keys are compared without regard to
// case: key is a CiString50Type (section 2.2). The station answers a change of
// another key, or of this key to another value, by itself (ADR 0036): a CSMS
// can set its own value after a boot. When the wanted value does not come, the
// error names the last other one.
func csmsSendsChangeConfiguration(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	key := args.String("key")
	value := args.String("value")
	station := args.String("station")
	timeout := args.Duration("timeout")

	other := ""

	_, err := receiveWantedRequest(
		ctx, state, station, ocpp16json.ActionChangeConfiguration, timeout,
		func(req changeconfiguration.Req) bool {
			if !equalCiString(req.Key().Value(), key) {
				return false
			}

			got := req.Value().Value()
			if got != value {
				other = fmt.Sprintf(", got %q", got)
			}

			return got == value
		},
	)
	if err != nil {
		return fmt.Errorf("%w (want the key %q with the value %q%s)", err, key, value, other)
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
	return answerWithStatus(
		ctx, state, args, ocpp16json.ActionChangeConfiguration,
		func(status string) (changeconfiguration.Conf, error) {
			return changeconfiguration.NewConf(
				changeconfiguration.ConfFields{Status: ocpp16types.ConfigurationStatus(status)},
			)
		},
	)
}
