// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// authorizationKey is the configuration key that holds the password of the
// station (OCPP 1.6 Security Whitepaper section 2.3).
const authorizationKey = "AuthorizationKey"

// Length of the password, in bytes (requirement A00.FR.205).
const (
	minPasswordBytes = 16
	maxPasswordBytes = 20
)

var (
	// errPasswordForm is returned for a value of AuthorizationKey that breaks
	// the whitepaper. The message leaves out the value: it is a secret.
	errPasswordForm = errors.New("AuthorizationKey: want 16 to 20 bytes in hexadecimal form")

	// errNoNewPassword is returned when the station has no new password.
	errNoNewPassword = api.MissingStepError("the CSMS sent no new password in this story")
)

func registerPasswordKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "the operator asks the CSMS to give station {station:string} a new password",
			Func:    operatorGivesNewPassword,
		},
		{
			Pattern: "the CSMS sends ChangeConfiguration with a new password" + csmsSendsSuffix,
			Func:    csmsSendsNewPassword,
			// The whitepaper has a requirement of its own for this key.
			Requirement: "A01.FR.02",
		},
		{
			Pattern: "station {station:string} stores the new password",
			Func:    stationStoresNewPassword,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registerKeyword(keyword)
	}
}

// operatorGivesNewPassword implements:
//
//	the operator asks the CSMS to give station {station:string} a new password
//
// It builds a ChangeConfiguration.req (OCPP 1.6 section 6.9) for the key
// AuthorizationKey with the second password of the run (ADR 0027), and asks
// the CSMS to send it through the control contract (ADR 0021). Without a
// control endpoint it logs the operator action for a person, without the
// password: the person may choose one.
func operatorGivesNewPassword(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	if _, err := state.Security().Password(); err != nil {
		return fmt.Errorf("ocpp16: new password for station %q: %w", station, err)
	}

	key, keyErr := ocpp16types.NewCiString50Type(authorizationKey)
	value, valueErr := ocpp16types.NewCiString500Type(state.Security().NextPassword())

	if err := errors.Join(keyErr, valueErr); err != nil {
		return fmt.Errorf("ocpp16: operator step: ChangeConfiguration.req: %w", err)
	}

	req := changeconfiguration.NewReq(changeconfiguration.ReqFields{Key: key, Value: value})

	payload, err := ocpp16json.EncodePayload(req)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: encode ChangeConfiguration.req: %w", err)
	}

	return lifecycle.OperatorStep(
		state,
		fmt.Sprintf("send ChangeConfiguration to station %q with a new %s", station, authorizationKey),
		func(control api.Controller) error {
			return control.SendCommand(ctx, station, string(ocpp16json.ActionChangeConfiguration), payload)
		},
	)
}

// csmsSendsNewPassword implements:
//
//	the CSMS sends ChangeConfiguration with a new password to station {station:string} within {timeout:duration}
//
// It waits for a ChangeConfiguration CALL for the key AuthorizationKey whose
// value is 16 to 20 bytes in hexadecimal form (requirement A00.FR.205). It
// keeps the password for the keyword that stores it, and the uniqueID for
// the subsequent response keyword.
func csmsSendsNewPassword(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	req, err := receiveCSMSRequest[changeconfiguration.Req](
		ctx, state, station, ocpp16json.ActionChangeConfiguration, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := req.Key().Value(); !equalCiString(got, authorizationKey) {
		return fmt.Errorf(
			"ocpp16: station %q: ChangeConfiguration key: want %q, got %q", station, authorizationKey, got,
		)
	}

	password := req.Value().Value()

	decoded, err := hex.DecodeString(password)
	if err != nil || len(decoded) < minPasswordBytes || len(decoded) > maxPasswordBytes {
		return fmt.Errorf("ocpp16: station %q: ChangeConfiguration: %w", station, errPasswordForm)
	}

	state.Stash(newPasswordKey(station), password)

	return nil
}

// stationStoresNewPassword implements:
//
//	station {station:string} stores the new password
//
// From now on the station connects with the password of the last
// ChangeConfiguration.req.
func stationStoresNewPassword(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	value, _ := state.Pop(newPasswordKey(station))

	password, ok := value.(string)
	if !ok {
		return fmt.Errorf("ocpp16: station %q: %w", station, errNoNewPassword)
	}

	lifecycle.SetStationPassword(state, station, password)

	return nil
}

// newPasswordKey returns the per-station stash key of a password that the
// station has received and not stored yet.
func newPasswordKey(station string) string {
	return "ocpp16:new_password:" + station
}
