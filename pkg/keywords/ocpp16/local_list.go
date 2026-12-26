// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	fieldListVersion = "listVersion"
	fieldUpdateType  = "updateType"

	// onlyEntryCount is the number of entries of an update for one idTag.
	onlyEntryCount = 1

	// comparedUpdates is the number of updates that a version comparison
	// needs.
	comparedUpdates = 2
)

// errNoLocalListUpdate is returned by the keywords for "the local list
// update" when the station received no SendLocalList.req in this scenario.
var errNoLocalListUpdate = api.MissingStepError(
	"ocpp16: no local list update: the station received no SendLocalList.req",
)

func registerLocalListKeywords() {
	const update = "the local list update of station {station:string}"

	for _, keyword := range []api.Keyword{
		{Pattern: "the CSMS sends GetLocalListVersion" + csmsSendsSuffix, Func: csmsSendsGetLocalListVersion},
		{
			Pattern: "station {station:string} responds to GetLocalListVersion with listVersion {listVersion:int}",
			Func:    stationRespondsToGetLocalListVersion,
		},
		{
			Pattern: "the operator asks the CSMS to send SendLocalList to station {station:string}" +
				" with listVersion {listVersion:int} and updateType {updateType:string} for idTag {idTag:string}",
			Func: operatorSendsLocalList,
		},
		{
			Pattern: "the CSMS sends SendLocalList with updateType {updateType:string}" + csmsSendsSuffix,
			Func:    csmsSendsLocalList,
		},
		{
			Pattern:     update + " has idTag {idTag:string} with status {status:string}",
			Func:        localListHas,
			Requirement: requirementLocalList,
		},
		{
			Pattern:     update + " has only idTag {idTag:string} with status {status:string}",
			Func:        localListHasOnly,
			Requirement: requirementLocalList,
		},
		{
			Pattern:     "the listVersion of " + update + " is higher than before",
			Func:        localListVersionIsHigher,
			Requirement: requirementLocalList,
		},
		{
			Pattern: "station {station:string} responds to SendLocalList with status {status:string}",
			Func:    stationRespondsToSendLocalList,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registerKeyword(keyword)
	}
}

// csmsSendsGetLocalListVersion implements:
//
//	the CSMS sends GetLocalListVersion to station {station:string} within {timeout:duration}
//
// It waits for a GetLocalListVersion CALL, reads it as
// GetLocalListVersion.req (OCPP 1.6 section 5.10), and stashes the uniqueID
// for the subsequent response keyword.
func csmsSendsGetLocalListVersion(ctx context.Context, state api.State, args api.Args) error {
	_, err := receiveCSMSRequest[getlocallistversion.Req](
		ctx, state, args.String("station"), ocpp16json.ActionGetLocalListVersion, args.Duration("timeout"),
	)

	return err
}

// stationRespondsToGetLocalListVersion implements:
//
//	station {station:string} responds to GetLocalListVersion with listVersion {listVersion:int}
//
// It sends a GetLocalListVersion.conf for the pending GetLocalListVersion
// CALL. Version 0 says that the list is empty, and -1 that the station does
// not support local lists (OCPP 1.6 section 5.10).
func stationRespondsToGetLocalListVersion(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	version, err := newInteger(fieldListVersion, args.Int(fieldListVersion))
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetLocalListVersion.conf: %w", station, err)
	}

	conf := getlocallistversion.NewConf(getlocallistversion.ConfFields{ListVersion: version})

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionGetLocalListVersion, conf)
}

// operatorSendsLocalList implements:
//
//	the operator asks the CSMS to send SendLocalList to station {station:string} with listVersion {listVersion:int} and updateType {updateType:string} for idTag {idTag:string}
//
// It builds a SendLocalList.req (OCPP 1.6 section 6.41) with one entry, the
// idTag with the status Accepted, and, with a control endpoint, asks the
// CSMS to send it through the control contract (ADR 0021). Without one it
// logs the operator action for a person.
func operatorSendsLocalList(ctx context.Context, state api.State, args api.Args) error {
	req, err := newSendLocalListReq(args)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: SendLocalList.req: %w", err)
	}

	return operatorAsksRequest(ctx, state, args.String("station"), ocpp16json.ActionSendLocalList, req)
}

// newSendLocalListReq builds the SendLocalList.req that the operator asks
// for.
func newSendLocalListReq(args api.Args) (sendlocallist.Req, error) {
	version, err := newInteger(fieldListVersion, args.Int(fieldListVersion))
	if err != nil {
		return sendlocallist.Req{}, err
	}

	token, err := newIDToken(args.String(fieldIDTag))
	if err != nil {
		return sendlocallist.Req{}, err
	}

	info, err := ocpp16types.NewIdTagInfo(ocpp16types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      ocpp16types.AuthorizationStatusAccepted,
	})
	if err != nil {
		return sendlocallist.Req{}, fmt.Errorf("idTagInfo: %w", err)
	}

	entry, err := ocpp16types.NewAuthorizationData(ocpp16types.AuthorizationDataFields{
		IdTag:     token,
		IdTagInfo: &info,
	})
	if err != nil {
		return sendlocallist.Req{}, fmt.Errorf("localAuthorizationList: %w", err)
	}

	req, err := sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion:            version,
		LocalAuthorizationList: []ocpp16types.AuthorizationData{entry},
		UpdateType:             ocpp16types.UpdateType(args.String(fieldUpdateType)),
	})
	if err != nil {
		return sendlocallist.Req{}, fmt.Errorf("build: %w", err)
	}

	return req, nil
}

// csmsSendsLocalList implements:
//
//	the CSMS sends SendLocalList with updateType {updateType:string} to station {station:string} within {timeout:duration}
//
// It waits for a SendLocalList CALL and reads it as SendLocalList.req (OCPP
// 1.6 section 6.41). A listVersion of 0 or -1, an idTag that appears twice,
// and an entry of a Full list without idTagInfo break that section and fail
// the step. It checks updateType, stashes the uniqueID for the subsequent
// response keyword, and keeps the request for the keywords for "the local
// list update".
func csmsSendsLocalList(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	want := args.String(fieldUpdateType)

	req, err := receiveCSMSRequest[sendlocallist.Req](
		ctx, state, station, ocpp16json.ActionSendLocalList, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := req.UpdateType().String(); got != want {
		return fmt.Errorf("ocpp16: station %q: SendLocalList updateType: want %q, got %q", station, want, got)
	}

	state.Stash(localListKey(station), append(localListUpdates(state, station), req))

	return nil
}

// localListHas implements:
//
//	the local list update of station {station:string} has idTag {idTag:string} with status {status:string}
//
// It checks that the last SendLocalList.req the station received has an
// entry for idTag with that idTagInfo.status (OCPP 1.6 section 7.1). The
// idTag is compared without regard to case (section 7.28).
func localListHas(_ context.Context, state api.State, args api.Args) error {
	_, err := findLocalListEntry(state, args)

	return err
}

// localListHasOnly implements:
//
//	the local list update of station {station:string} has only idTag {idTag:string} with status {status:string}
//
// It is localListHas, and it also checks that the update has no other entry.
func localListHasOnly(_ context.Context, state api.State, args api.Args) error {
	entries, err := findLocalListEntry(state, args)
	if err != nil {
		return err
	}

	if len(entries) != onlyEntryCount {
		return fmt.Errorf(
			"ocpp16: station %q: SendLocalList localAuthorizationList: want only idTag %q, got %d entries",
			args.String("station"), args.String(fieldIDTag), len(entries),
		)
	}

	return nil
}

// findLocalListEntry checks that the last update has the idTag of the step
// with its status, and returns every entry of the update.
func findLocalListEntry(state api.State, args api.Args) ([]ocpp16types.AuthorizationData, error) {
	station := args.String("station")
	idTag := args.String(fieldIDTag)
	want := args.String(fieldStatus)

	updates := localListUpdates(state, station)
	if len(updates) == 0 {
		return nil, errNoLocalListUpdate
	}

	entries := updates[len(updates)-1].LocalAuthorizationList()

	for _, entry := range entries {
		if !equalCiString(entry.IdTag().String(), idTag) {
			continue
		}

		info := entry.IdTagInfo()
		if info == nil || info.Status().String() != want {
			return nil, fmt.Errorf(
				"ocpp16: station %q: SendLocalList idTag %q: want idTagInfo.status %q, got %v",
				station, idTag, want, info,
			)
		}

		return entries, nil
	}

	return nil, fmt.Errorf(
		"ocpp16: station %q: SendLocalList localAuthorizationList: no entry for idTag %q", station, idTag,
	)
}

// localListVersionIsHigher implements:
//
//	the listVersion of the local list update of station {station:string} is higher than before
//
// It compares the last two SendLocalList.req the station received:
// listVersion is the version of the list after the update (OCPP 1.6 section
// 6.41), so a changed list needs a new one.
func localListVersionIsHigher(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	updates := localListUpdates(state, station)
	if len(updates) < comparedUpdates {
		return fmt.Errorf(
			"ocpp16: station %q: listVersion: want %d local list updates to compare, got %d",
			station, comparedUpdates, len(updates),
		)
	}

	last := updates[len(updates)-1].ListVersion().Value()

	before := updates[len(updates)-comparedUpdates].ListVersion().Value()
	if last <= before {
		return fmt.Errorf(
			"ocpp16: station %q: SendLocalList listVersion: want more than %d, got %d", station, before, last,
		)
	}

	return nil
}

// stationRespondsToSendLocalList implements:
//
//	station {station:string} responds to SendLocalList with status {status:string}
//
// It sends a SendLocalList.conf (OCPP 1.6 section 6.42) with the given
// status for the pending SendLocalList CALL. A status that is not an
// UpdateStatus (section 7.47) fails the step before anything is sent.
func stationRespondsToSendLocalList(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	conf, err := sendlocallist.NewConf(sendlocallist.ConfFields{
		Status: ocpp16types.UpdateStatus(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SendLocalList.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionSendLocalList, conf)
}

// localListUpdates returns the SendLocalList.req that the station received,
// oldest first, and leaves them for the next step.
func localListUpdates(state api.State, station string) []sendlocallist.Req {
	val, ok := state.Pop(localListKey(station))
	if !ok {
		return nil
	}

	state.Stash(localListKey(station), val)

	updates, ok := val.([]sendlocallist.Req)
	if !ok {
		return nil
	}

	return updates
}
