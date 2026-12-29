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

	var other *string

	_, err := receiveWantedRequest(
		ctx, state, station, ocpp16json.ActionChangeConfiguration, timeout,
		func(req changeconfiguration.Req) bool {
			if !equalCiString(req.Key().Value(), key) {
				return false
			}

			got := req.Value().Value()
			if got != value {
				other = &got
			}

			return got == value
		},
	)
	if err != nil {
		err = fmt.Errorf("%w (want the key %q with the value %q)", err, key, value)
	}

	if err != nil && other != nil {
		return OtherValueError{Value: *other, Err: err}
	}

	if err != nil {
		return err
	}

	return nil
}

// OtherValueError is returned when the CSMS set the wanted configuration key only
// to another value.
type OtherValueError struct {
	// Err names the wanted key and value.
	Err error
	// Value is the last value that the CSMS set.
	Value string
}

// Error implements the error interface.
func (e OtherValueError) Error() string { return fmt.Sprintf("%v, got %q", e.Err, e.Value) }

// Unwrap returns the error that names the wanted key and value.
func (e OtherValueError) Unwrap() error { return e.Err }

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
