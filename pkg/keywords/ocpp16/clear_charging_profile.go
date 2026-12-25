// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

func registerClearChargingProfileKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "the operator asks the CSMS to send ClearChargingProfile" +
				" for the charging profile with purpose {purpose:string} to station {station:string}",
			Func: operatorClearsProfileByID,
		},
		{
			Pattern: "the CSMS sends ClearChargingProfile for the charging profile" +
				" with purpose {purpose:string}" + csmsSendsSuffix,
			Func: csmsClearsProfileByID,
		},
		{
			Pattern: "the CSMS sends ClearChargingProfile with purpose {purpose:string}" +
				" and stackLevel {stackLevel:int} for connector {connectorId:int}" + csmsSendsSuffix,
			Func: csmsClearsProfilesByCriteria,
		},
		{
			Pattern: "the CSMS sends ClearChargingProfile for all charging profiles" + csmsSendsSuffix,
			Func:    csmsClearsAllProfiles,
		},
		{
			Pattern: "station {station:string} responds to ClearChargingProfile with status {status:string}",
			Func:    stationRespondsToClearChargingProfile,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// operatorClearsProfileByID implements:
//
//	the operator asks the CSMS to send ClearChargingProfile for the charging profile with purpose {purpose:string} to station {station:string}
//
// It builds a ClearChargingProfile.req (OCPP 1.6 section 6.13) with only the
// id of the last profile with that purpose that the station received, and
// asks the CSMS to send it as operatorAsksReservation does.
func operatorClearsProfileByID(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	id, err := profileIDWithPurpose(state, station, args.String(fieldPurpose))
	if err != nil {
		return err
	}

	req, err := clearchargingprofile.NewReq(clearchargingprofile.ReqFields{
		Id:                     &id,
		ConnectorId:            nil,
		ChargingProfilePurpose: nil,
		StackLevel:             nil,
	})
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: ClearChargingProfile.req: %w", err)
	}

	return operatorAsksRequest(ctx, state, station, ocpp16json.ActionClearChargingProfile, req)
}

// profileIDWithPurpose returns the chargingProfileId of the last profile with
// purpose that the station received.
func profileIDWithPurpose(state api.State, station, purpose string) (ocpp16types.Integer, error) {
	found := false

	var id ocpp16types.Integer

	for _, profile := range chargingProfiles(state, station) {
		if string(profile.ChargingProfilePurpose()) == purpose {
			found = true
			id = profile.ChargingProfileId()
		}
	}

	if !found {
		return id, fmt.Errorf("%w with purpose %q", errNoChargingProfile, purpose)
	}

	return id, nil
}

// csmsClearsProfileByID implements:
//
//	the CSMS sends ClearChargingProfile for the charging profile with purpose {purpose:string} to station {station:string} within {timeout:duration}
//
// It waits for a ClearChargingProfile CALL whose only field is the id of the
// last profile with that purpose that the station received (OCPP 1.6
// sections 5.5 and 6.13).
func csmsClearsProfileByID(ctx context.Context, state api.State, args api.Args) error {
	id, err := profileIDWithPurpose(state, args.String("station"), args.String(fieldPurpose))
	if err != nil {
		return err
	}

	return expectClearChargingProfile(ctx, state, args, fmt.Sprintf("id=%s", id))
}

// csmsClearsProfilesByCriteria implements:
//
//	the CSMS sends ClearChargingProfile with purpose {purpose:string} and stackLevel {stackLevel:int} for connector {connectorId:int} to station {station:string} within {timeout:duration}
//
// It waits for a ClearChargingProfile CALL with these three fields and no id
// (OCPP 1.6 section 6.13).
func csmsClearsProfilesByCriteria(ctx context.Context, state api.State, args api.Args) error {
	return expectClearChargingProfile(ctx, state, args, fmt.Sprintf(
		"connectorId=%d chargingProfilePurpose=%s stackLevel=%d",
		args.Int(fieldConnectorID), args.String(fieldPurpose), args.Int(fieldStackLevel),
	))
}

// csmsClearsAllProfiles implements:
//
//	the CSMS sends ClearChargingProfile for all charging profiles to station {station:string} within {timeout:duration}
//
// It waits for a ClearChargingProfile CALL without fields, which clears every
// profile (OCPP 1.6 section 5.5).
func csmsClearsAllProfiles(ctx context.Context, state api.State, args api.Args) error {
	return expectClearChargingProfile(ctx, state, args, "no field")
}

// expectClearChargingProfile waits for a ClearChargingProfile CALL that has
// exactly the fields want, in the form of clearedFields.
func expectClearChargingProfile(ctx context.Context, state api.State, args api.Args, want string) error {
	station := args.String("station")

	req, err := receiveCSMSRequest[clearchargingprofile.Req](
		ctx, state, station, ocpp16json.ActionClearChargingProfile, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := clearedFields(req); got != want {
		return fmt.Errorf("ocpp16: station %q: ClearChargingProfile: want %s, got %s", station, want, got)
	}

	return nil
}

// clearedFields lists the fields that req has, in the order of section 6.13.
func clearedFields(req clearchargingprofile.Req) string {
	fields := ""
	add := func(name string, value any) { fields += fmt.Sprintf(" %s=%v", name, value) }

	if id := req.Id(); id != nil {
		add("id", id)
	}

	if connector := req.ConnectorId(); connector != nil {
		add(fieldConnectorID, connector)
	}

	if purpose := req.ChargingProfilePurpose(); purpose != nil {
		add("chargingProfilePurpose", *purpose)
	}

	if level := req.StackLevel(); level != nil {
		add(fieldStackLevel, level)
	}

	if fields == "" {
		return "no field"
	}

	return fields[1:]
}

// stationRespondsToClearChargingProfile implements:
//
//	station {station:string} responds to ClearChargingProfile with status {status:string}
//
// It sends a ClearChargingProfile.conf (OCPP 1.6 section 6.14) with the given
// status for the pending ClearChargingProfile CALL. A status that is not a
// ClearChargingProfileStatus (section 7.21) fails the step before anything
// is sent.
func stationRespondsToClearChargingProfile(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	conf, err := clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
		Status: ocpp16types.ClearChargingProfileStatus(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: ClearChargingProfile.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionClearChargingProfile, conf)
}
