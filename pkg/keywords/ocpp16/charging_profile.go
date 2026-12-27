// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	fieldChargingProfileID = "chargingProfileId"
	fieldTransactionID     = "transactionId"
	fieldStackLevel        = "stackLevel"
	fieldPurpose           = "purpose"
	fieldLimit             = "limit"
	fieldDuration          = "duration"

	// remoteStartProfileID is the chargingProfileId of the profile that the
	// operator adds to a remote start.
	remoteStartProfileID = 1

	// firstPeriodStart is the startPeriod of the first period of a schedule
	// (OCPP 1.6 section 7.13).
	firstPeriodStart = 0

	// lowestStackLevel is the lowest stackLevel (section 7.8).
	lowestStackLevel = 0

	// assumedPhases is the numberPhases that a station assumes (section
	// 7.14).
	assumedPhases = 3
)

// Errors of the charging profile keywords.
var (
	errNoChargingProfile = api.MissingStepError("ocpp16: no charging profile: the station received none")
	errMissingField      = errors.New("the field is absent")
	errRelativeStart     = errors.New("a relative schedule has a startSchedule")
	errRecurringProfile  = errors.New("the profile is Recurring")
)

func registerChargingProfileKeywords() {
	const profile = "the charging profile of station {station:string}"

	for _, keyword := range []api.Keyword{
		{
			Pattern: "the operator asks the CSMS to send SetChargingProfile {chargingProfileId:int}" +
				" with purpose {purpose:string} and stackLevel {stackLevel:int} and limit {limit:string}" +
				" for connector {connectorId:int} to station {station:string} for {duration:duration}",
			Func: operatorSetsChargingProfile,
		},
		{
			Pattern: "the CSMS sends SetChargingProfile with purpose {purpose:string}" +
				" and stackLevel {stackLevel:int} for connector {connectorId:int}" + csmsSendsSuffix,
			Func: csmsSendsSetChargingProfile,
		},
		{
			Pattern:     profile + " has an absolute schedule with limit {limit:string}",
			Func:        profileIsAbsolute,
			Requirement: requirementProfile,
		},
		{
			Pattern:     profile + " has an absolute or relative schedule",
			Func:        profileIsAbsoluteOrRelative,
			Requirement: requirementProfile,
		},
		{
			Pattern:     profile + " has an absolute or relative schedule with limit {limit:string}",
			Func:        profileIsAbsoluteOrRelative,
			Requirement: requirementProfile,
		},
		{
			Pattern:     profile + " has a chargingProfileId of its own",
			Func:        profileIDIsUnique,
			Requirement: requirementProfile,
		},
		{
			Pattern: "station {station:string} responds to SetChargingProfile with status {status:string}",
			Func:    stationRespondsToSetChargingProfile,
		},
		{
			Pattern: "the operator asks the CSMS to send RemoteStartTransaction for idTag {idTag:string}" +
				" and connector {connectorId:int} to station {station:string}" +
				" with a charging profile with limit {limit:string} for {duration:duration}",
			Func: operatorAsksRemoteStartWithProfile,
		},
		{
			Pattern:     "the RemoteStartTransaction to station {station:string} has a charging profile",
			Func:        remoteStartHasProfile,
			Requirement: "OCPP 1.6 section 5.11",
		},
	} {
		registerKeyword(keyword)
	}
}

// operatorSetsChargingProfile implements:
//
//	the operator asks the CSMS to send SetChargingProfile {chargingProfileId:int} with purpose {purpose:string} and stackLevel {stackLevel:int} and limit {limit:string} for connector {connectorId:int} to station {station:string} for {duration:duration}
//
// It builds a SetChargingProfile.req (OCPP 1.6 section 6.43) with an
// absolute schedule of one period, in amperes, that starts now on the
// injected clock and lasts for duration. A TxProfile gets the transactionId
// of the running transaction (section 3.13.1). It asks the CSMS to send the
// request as operatorAsksReservation does.
func operatorSetsChargingProfile(ctx context.Context, state api.State, args api.Args) error {
	req, err := newSetChargingProfileReq(state, args)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: SetChargingProfile.req: %w", err)
	}

	return operatorAsksRequest(ctx, state, args.String("station"), ocpp16json.ActionSetChargingProfile, req)
}

// newSetChargingProfileReq builds the SetChargingProfile.req that the
// operator asks for.
func newSetChargingProfileReq(state api.State, args api.Args) (setchargingprofile.Req, error) {
	var none setchargingprofile.Req

	connector, err := newInteger(fieldConnectorID, args.Int(fieldConnectorID))
	if err != nil {
		return none, err
	}

	purpose := ocpp16types.ChargingProfilePurposeType(args.String(fieldPurpose))

	var transactionID *ocpp16types.Integer

	if purpose == ocpp16types.ChargingProfilePurposeTypeTxProfile {
		running, ok := runningTransactionID(state, args.String("station"))
		if !ok {
			return none, errNoRunningTransaction
		}

		transaction, err := newInteger(fieldTransactionID, running)
		if err != nil {
			return none, err
		}

		transactionID = &transaction
	}

	profile, err := newAbsoluteProfile(state, args, absoluteProfile{
		id:            args.Int(fieldChargingProfileID),
		stackLevel:    args.Int(fieldStackLevel),
		purpose:       purpose,
		transactionID: transactionID,
	})
	if err != nil {
		return none, err
	}

	req, err := setchargingprofile.NewReq(setchargingprofile.ReqFields{
		ConnectorId:        connector,
		CsChargingProfiles: profile,
	})
	if err != nil {
		return none, fmt.Errorf("build: %w", err)
	}

	return req, nil
}

// absoluteProfile holds what differs between the charging profiles that the
// operator asks for.
type absoluteProfile struct {
	id, stackLevel int
	purpose        ocpp16types.ChargingProfilePurposeType
	transactionID  *ocpp16types.Integer
}

// newAbsoluteProfile builds a ChargingProfile (section 7.8) that is valid
// from now on the injected clock, for the duration of the step, with the
// limit of the step.
func newAbsoluteProfile(
	state api.State,
	args api.Args,
	want absoluteProfile,
) (ocpp16types.ChargingProfile, error) {
	var none ocpp16types.ChargingProfile

	id, err := newInteger(fieldChargingProfileID, want.id)
	if err != nil {
		return none, err
	}

	stackLevel, err := newInteger(fieldStackLevel, want.stackLevel)
	if err != nil {
		return none, err
	}

	from, err := newDateTime(state.Now())
	if err != nil {
		return none, fmt.Errorf("validFrom: %w", err)
	}

	duration := args.Duration(fieldDuration)

	until, err := newDateTime(state.Now().Add(duration))
	if err != nil {
		return none, fmt.Errorf("validTo: %w", err)
	}

	schedule, err := newChargingSchedule(args.String(fieldLimit), ocpp16types.ChargingRateUnitTypeA, duration, &from)
	if err != nil {
		return none, err
	}

	profile, err := ocpp16types.NewChargingProfile(ocpp16types.ChargingProfileFields{
		ChargingProfileId:      id,
		TransactionId:          want.transactionID,
		StackLevel:             stackLevel,
		ChargingProfilePurpose: want.purpose,
		ChargingProfileKind:    ocpp16types.ChargingProfileKindTypeAbsolute,
		RecurrencyKind:         nil,
		ValidFrom:              &from,
		ValidTo:                &until,
		ChargingSchedule:       schedule,
	})
	if err != nil {
		return none, fmt.Errorf("charging profile: %w", err)
	}

	return profile, nil
}

// newChargingSchedule builds a ChargingSchedule (section 7.13) with one
// period, whose limit is in unit.
func newChargingSchedule(
	limit string,
	unit ocpp16types.ChargingRateUnitType,
	duration time.Duration,
	start *ocpp16types.DateTime,
) (ocpp16types.ChargingSchedule, error) {
	var none ocpp16types.ChargingSchedule

	value, err := ocpp16types.NewDecimal(limit)
	if err != nil {
		return none, fmt.Errorf("%s: %w", fieldLimit, err)
	}

	seconds, err := newInteger(fieldDuration, int(duration.Seconds()))
	if err != nil {
		return none, err
	}

	startPeriod, err := newInteger("startPeriod", firstPeriodStart)
	if err != nil {
		return none, err
	}

	phases, err := newInteger("numberPhases", assumedPhases)
	if err != nil {
		return none, err
	}

	period, err := ocpp16types.NewChargingSchedulePeriod(ocpp16types.ChargingSchedulePeriodFields{
		StartPeriod:  startPeriod,
		Limit:        value,
		NumberPhases: &phases,
	})
	if err != nil {
		return none, fmt.Errorf("charging schedule period: %w", err)
	}

	schedule, err := ocpp16types.NewChargingSchedule(ocpp16types.ChargingScheduleFields{
		Duration:               &seconds,
		StartSchedule:          start,
		ChargingRateUnit:       unit,
		ChargingSchedulePeriod: []ocpp16types.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
	if err != nil {
		return none, fmt.Errorf("charging schedule: %w", err)
	}

	return schedule, nil
}

// csmsSendsSetChargingProfile implements:
//
//	the CSMS sends SetChargingProfile with purpose {purpose:string} and stackLevel {stackLevel:int} for connector {connectorId:int} to station {station:string} within {timeout:duration}
//
// It waits for a SetChargingProfile CALL, reads it as SetChargingProfile.req
// (OCPP 1.6 section 6.43), and checks connectorId, chargingProfilePurpose
// and stackLevel. A TxProfile must carry the transactionId of the running
// transaction (section 3.13.1); any other profile with a transactionId fails
// when it is read (section 7.8). The keyword stashes the uniqueID for the
// response keyword, and the profile for the keywords for "the charging
// profile".
func csmsSendsSetChargingProfile(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	req, err := receiveCSMSRequest[setchargingprofile.Req](
		ctx, state, station, ocpp16json.ActionSetChargingProfile, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	fail := func(field string, want, got any) error {
		return fmt.Errorf("ocpp16: station %q: SetChargingProfile %s: want %v, got %v", station, field, want, got)
	}

	if want, got := args.Int(fieldConnectorID), int(req.ConnectorId().Value()); got != want {
		return fail(fieldConnectorID, want, got)
	}

	profile := req.CsChargingProfiles()

	if want, got := args.String(fieldPurpose), string(profile.ChargingProfilePurpose()); got != want {
		return fail("chargingProfilePurpose", want, got)
	}

	if want, got := args.Int(fieldStackLevel), int(profile.StackLevel().Value()); got != want {
		return fail(fieldStackLevel, want, got)
	}

	if profile.ChargingProfilePurpose() == ocpp16types.ChargingProfilePurposeTypeTxProfile {
		running, ok := runningTransactionID(state, station)
		if !ok {
			return errNoRunningTransaction
		}

		transactionID := profile.TransactionId()
		if transactionID == nil {
			return fail(fieldTransactionID, running, "none")
		}

		if got := int(transactionID.Value()); got != running {
			return fail(fieldTransactionID, running, got)
		}
	}

	keepChargingProfile(state, station, profile)

	return nil
}

// profileIsAbsolute implements:
//
//	the charging profile of station {station:string} has an absolute schedule with limit {limit:string}
//
// It checks the last profile that the station received: chargingProfileKind
// Absolute with validFrom, validTo, startSchedule and duration (OCPP 1.6
// sections 7.8 and 7.13), and the limit, in amperes, in every period.
func profileIsAbsolute(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	profile, err := lastChargingProfile(state, station)
	if err != nil {
		return err
	}

	if got := profile.ChargingProfileKind(); got != ocpp16types.ChargingProfileKindTypeAbsolute {
		return fmt.Errorf("ocpp16: station %q: chargingProfileKind: want Absolute, got %s", station, got)
	}

	if err := checkSchedule(profile); err != nil {
		return fmt.Errorf("ocpp16: station %q: charging profile: %w", station, err)
	}

	return checkLimit(station, profile, args.String(fieldLimit))
}

// checkLimit checks that the limit of every period of profile is limit, in
// amperes.
func checkLimit(station string, profile ocpp16types.ChargingProfile, limit string) error {
	want, err := ocpp16types.NewDecimal(limit)
	if err != nil {
		return fmt.Errorf("ocpp16: %s: %w", fieldLimit, err)
	}

	schedule := profile.ChargingSchedule()

	if got := schedule.ChargingRateUnit(); got != ocpp16types.ChargingRateUnitTypeA {
		return fmt.Errorf("ocpp16: station %q: chargingRateUnit: want A, got %s", station, got)
	}

	for _, period := range schedule.ChargingSchedulePeriod() {
		if got := period.Limit(); got != want {
			return fmt.Errorf("ocpp16: station %q: limit: want %s, got %s", station, want, got)
		}
	}

	return nil
}

// profileIsAbsoluteOrRelative implements:
//
//	the charging profile of station {station:string} has an absolute or relative schedule
//	the charging profile of station {station:string} has an absolute or relative schedule with limit {limit:string}
//
// It checks the last profile that the station received. An absolute one has
// validFrom, validTo, startSchedule and duration; a relative one has no
// startSchedule, because it starts with the transaction (OCPP 1.6 sections
// 7.9 and 7.13). The limit is in amperes, as the operator asks for it.
func profileIsAbsoluteOrRelative(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	profile, err := lastChargingProfile(state, station)
	if err != nil {
		return err
	}

	if err := checkSchedule(profile); err != nil {
		return fmt.Errorf("ocpp16: station %q: charging profile: %w", station, err)
	}

	if !args.Has(fieldLimit) {
		return nil
	}

	return checkLimit(station, profile, args.String(fieldLimit))
}

// checkSchedule checks the fields that an absolute and a relative profile
// need, and refuses a recurring one.
func checkSchedule(profile ocpp16types.ChargingProfile) error {
	schedule := profile.ChargingSchedule()
	kind := profile.ChargingProfileKind()

	if kind == ocpp16types.ChargingProfileKindTypeRelative {
		if schedule.StartSchedule() != nil {
			return errRelativeStart
		}

		return nil
	}

	if kind != ocpp16types.ChargingProfileKindTypeAbsolute {
		return errRecurringProfile
	}

	for _, field := range []struct {
		name   string
		absent bool
	}{
		{name: "validFrom", absent: profile.ValidFrom() == nil},
		{name: "validTo", absent: profile.ValidTo() == nil},
		{name: "startSchedule", absent: schedule.StartSchedule() == nil},
		{name: fieldDuration, absent: schedule.Duration() == nil},
	} {
		if field.absent {
			return fmt.Errorf("%s: %w", field.name, errMissingField)
		}
	}

	return nil
}

// profileIDIsUnique implements:
//
//	the charging profile of station {station:string} has a chargingProfileId of its own
//
// It checks that no earlier profile of the station in this scenario has the
// chargingProfileId of the last one: a profile with the same id replaces the
// earlier one (OCPP 1.6 section 5.16.2).
func profileIDIsUnique(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	last, err := lastChargingProfile(state, station)
	if err != nil {
		return err
	}

	profiles := chargingProfiles(state, station)

	for _, earlier := range profiles[:len(profiles)-1] {
		if earlier.ChargingProfileId() == last.ChargingProfileId() {
			return fmt.Errorf(
				"ocpp16: station %q: chargingProfileId %s is also the id of an earlier profile",
				station, last.ChargingProfileId(),
			)
		}
	}

	return nil
}

// stationRespondsToSetChargingProfile implements:
//
//	station {station:string} responds to SetChargingProfile with status {status:string}
//
// It sends a SetChargingProfile.conf (OCPP 1.6 section 6.44) with the given
// status for the pending SetChargingProfile CALL. A status that is not a
// ChargingProfileStatus (section 7.11) fails the step before anything is
// sent.
func stationRespondsToSetChargingProfile(ctx context.Context, state api.State, args api.Args) error {
	return answerWithStatus(
		ctx, state, args, ocpp16json.ActionSetChargingProfile,
		func(status string) (setchargingprofile.Conf, error) {
			return setchargingprofile.NewConf(
				setchargingprofile.ConfFields{Status: ocpp16types.ChargingProfileStatus(status)},
			)
		},
	)
}

// operatorAsksRemoteStartWithProfile implements:
//
//	the operator asks the CSMS to send RemoteStartTransaction for idTag {idTag:string} and connector {connectorId:int} to station {station:string} with a charging profile with limit {limit:string} for {duration:duration}
//
// It builds a RemoteStartTransaction.req (OCPP 1.6 section 6.33) with a
// TxProfile, which has no transactionId because the transaction does not
// exist yet (section 5.11). The schedule is the one of
// operatorSetsChargingProfile. It asks the CSMS to send the request as
// operatorAsksReservation does.
func operatorAsksRemoteStartWithProfile(ctx context.Context, state api.State, args api.Args) error {
	const step = "ocpp16: operator step: RemoteStartTransaction.req: %w"

	connector, err := newInteger(fieldConnectorID, args.Int(fieldConnectorID))
	if err != nil {
		return fmt.Errorf(step, err)
	}

	token, err := newIDToken(args.String(fieldIDTag))
	if err != nil {
		return fmt.Errorf(step, err)
	}

	profile, err := newAbsoluteProfile(state, args, absoluteProfile{
		id:            remoteStartProfileID,
		stackLevel:    lowestStackLevel,
		purpose:       ocpp16types.ChargingProfilePurposeTypeTxProfile,
		transactionID: nil,
	})
	if err != nil {
		return fmt.Errorf(step, err)
	}

	req, err := remotestarttransaction.NewReq(remotestarttransaction.ReqFields{
		ConnectorId:     &connector,
		IdTag:           token,
		ChargingProfile: &profile,
	})
	if err != nil {
		return fmt.Errorf(step, err)
	}

	return operatorAsksRequest(ctx, state, args.String("station"), ocpp16json.ActionRemoteStartTransaction, req)
}

// remoteStartHasProfile implements:
//
//	the RemoteStartTransaction to station {station:string} has a charging profile
//
// It checks the last RemoteStartTransaction.req that the station received:
// its chargingProfile is a TxProfile (OCPP 1.6 section 6.33) without
// transactionId (section 5.11). The keywords for "the charging profile" then
// read that profile.
func remoteStartHasProfile(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	val, _ := state.Pop(remoteStartKey(station))

	req, ok := val.(remotestarttransaction.Req)
	if !ok {
		return api.MissingStepError(fmt.Sprintf(
			"ocpp16: station %q received no RemoteStartTransaction to check", station,
		))
	}

	if req.ChargingProfile() == nil {
		return fmt.Errorf("ocpp16: station %q: RemoteStartTransaction: want a chargingProfile, got none", station)
	}

	profile := *req.ChargingProfile()

	if got := profile.ChargingProfilePurpose(); got != ocpp16types.ChargingProfilePurposeTypeTxProfile {
		return fmt.Errorf("ocpp16: station %q: chargingProfilePurpose: want TxProfile, got %s", station, got)
	}

	if got := profile.TransactionId(); got != nil {
		return fmt.Errorf("ocpp16: station %q: transactionId: want none, got %s", station, got)
	}

	keepChargingProfile(state, station, profile)

	return nil
}

// keepChargingProfile adds profile to the profiles that the station
// received.
func keepChargingProfile(state api.State, station string, profile ocpp16types.ChargingProfile) {
	state.Stash(
		chargingProfilesKey(station),
		append(chargingProfiles(state, station), profile),
	)
}

// chargingProfiles returns the profiles that the station received, oldest
// first, and leaves them for the next step.
func chargingProfiles(state api.State, station string) []ocpp16types.ChargingProfile {
	profiles, _ := peek[[]ocpp16types.ChargingProfile](state, chargingProfilesKey(station))

	return profiles
}

// lastChargingProfile returns the last profile that the station received.
func lastChargingProfile(state api.State, station string) (ocpp16types.ChargingProfile, error) {
	profiles := chargingProfiles(state, station)
	if len(profiles) == 0 {
		return ocpp16types.ChargingProfile{}, errNoChargingProfile
	}

	return profiles[len(profiles)-1], nil
}
