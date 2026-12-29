// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"
	"slices"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsSendsGetConfiguration implements:
//
//	the CSMS sends GetConfiguration to station {station:string} within {timeout:duration}
//
// It waits for a GetConfiguration CALL, reads it as GetConfiguration.req
// (OCPP 1.6 section 6.23), and stashes the uniqueID for the subsequent
// response keyword. Any list of keys passes.
func csmsSendsGetConfiguration(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	_, err := receiveCSMSRequest[getconfiguration.Req](
		ctx, state, args.String("station"), ocpp16json.ActionGetConfiguration, args.Duration("timeout"),
	)

	return err
}

// csmsSendsGetConfigurationWithNoKey implements:
//
//	the CSMS sends GetConfiguration with no key to station {station:string} within {timeout:duration}
//
// It is csmsSendsGetConfiguration, and it also checks that the request
// lists no key: the CSMS asks for every key (OCPP 1.6 section 5.8).
func csmsSendsGetConfigurationWithNoKey(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")

	req, err := receiveCSMSRequest[getconfiguration.Req](
		ctx, state, station, ocpp16json.ActionGetConfiguration, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if keys := req.Key(); len(keys) != 0 {
		return fmt.Errorf(
			"ocpp16: station %q: GetConfiguration key: want no key, got %d keys",
			station, len(keys),
		)
	}

	return nil
}

// csmsSendsGetConfigurationWithKey implements:
//
//	the CSMS sends GetConfiguration with key {key:string} to station {station:string} within {timeout:duration}
//
// It is csmsSendsGetConfiguration, and it also checks that the request
// lists exactly the given key. Keys are compared without regard to case:
// key is a CiString50Type (section 2.2). The station answers a request without
// the key by itself (ADR 0036).
func csmsSendsGetConfigurationWithKey(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	key := args.String("key")

	req, err := receiveWantedRequest(
		ctx, state, station, ocpp16json.ActionGetConfiguration, args.Duration("timeout"),
		func(req getconfiguration.Req) bool {
			return slices.ContainsFunc(req.Key(), func(got ocpp16types.CiString50Type) bool {
				return equalCiString(got.Value(), key)
			})
		},
	)
	if err != nil {
		return fmt.Errorf("%w (want the key %q)", err, key)
	}

	keys := req.Key()
	if len(keys) != 1 || !equalCiString(keys[0].Value(), key) {
		return fmt.Errorf(
			"ocpp16: station %q: GetConfiguration key: want [%s], got %v",
			station, key, keys,
		)
	}

	return nil
}

// stationRespondsWithGetConfiguration implements:
//
//	station {station:string} responds to GetConfiguration with {count:int} configuration keys
//
// It sends a GetConfiguration.conf (OCPP 1.6 section 6.24) for the pending
// GetConfiguration CALL with count read-write keys named ConfigKey1 to
// ConfigKeyN, each with the value "true", and no unknown key.
func stationRespondsWithGetConfiguration(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	count := args.Int("count")

	keys := make([]ocpp16types.KeyValue, 0, max(count, 0))

	for index := range count {
		keyValue, err := newKeyValue(fmt.Sprintf("ConfigKey%d", index+1), "true")
		if err != nil {
			return fmt.Errorf("ocpp16: station %q: GetConfiguration.conf: %w", station, err)
		}

		keys = append(keys, keyValue)
	}

	return answerGetConfiguration(ctx, state, station, keys)
}

// stationRespondsToGetConfigurationWithKeyValue implements:
//
//	station {station:string} responds to GetConfiguration with key {key:string} and value {value:string}
//
// It sends a GetConfiguration.conf (OCPP 1.6 section 6.24) for the pending
// GetConfiguration CALL with one read-write key and its value, and no
// unknown key.
func stationRespondsToGetConfigurationWithKeyValue(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")

	keyValue, err := newKeyValue(args.String("key"), args.String("value"))
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetConfiguration.conf: %w", station, err)
	}

	return answerGetConfiguration(ctx, state, station, []ocpp16types.KeyValue{keyValue})
}

// answerGetConfiguration sends a GetConfiguration.conf with keys.
func answerGetConfiguration(
	ctx context.Context,
	state api.State,
	station string,
	keys []ocpp16types.KeyValue,
) error {
	conf := getconfiguration.NewConf(getconfiguration.ConfFields{
		ConfigurationKey: keys,
		UnknownKey:       nil,
	})

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionGetConfiguration, conf)
}

// newKeyValue builds a read-write KeyValue (OCPP 1.6 section 7.29).
func newKeyValue(key, value string) (ocpp16types.KeyValue, error) {
	name, err := ocpp16types.NewCiString50Type(key)
	if err != nil {
		return ocpp16types.KeyValue{}, fmt.Errorf("key: %w", err)
	}

	text, err := ocpp16types.NewCiString500Type(value)
	if err != nil {
		return ocpp16types.KeyValue{}, fmt.Errorf("value: %w", err)
	}

	return ocpp16types.NewKeyValue(ocpp16types.KeyValueFields{
		Key:      name,
		Readonly: false,
		Value:    &text,
	}), nil
}
