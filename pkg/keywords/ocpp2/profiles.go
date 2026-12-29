// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	// reportTimeout is the time that the CSMS gets to answer a report of charging
	// profiles.
	reportTimeout = 10 * time.Second

	// setByCSMS is the source of each profile that came with a SetChargingProfile.
	setByCSMS = "CSO"

	purposeTransaction = "TxProfile"
	statusAccepted     = "Accepted"
	actionTransaction  = "TransactionEvent"
)

var errNoAnswer = errors.New("the CSMS sent no answer")

// profileFields are the fields of a charging profile that a question names, or that
// say how long the station keeps it.
type profileFields struct {
	ID            json.Number `json:"id"`
	StackLevel    json.Number `json:"stackLevel"`
	Purpose       string      `json:"chargingProfilePurpose"`
	TransactionID string      `json:"transactionId"`
}

// installedProfile is a charging profile that a station accepted.
type installedProfile struct {
	profileFields

	evse    json.Number
	content json.RawMessage
}

// profileQuestion is the payload of a GetChargingProfiles.
type profileQuestion struct {
	RequestID json.Number     `json:"requestId"`
	EVSE      *json.Number    `json:"evseId"`
	Profile   profileCriteria `json:"chargingProfile"`
}

// profileCriteria are the fields that a profile of the answer has.
type profileCriteria struct {
	IDs        []json.Number `json:"chargingProfileId"`
	Purpose    string        `json:"chargingProfilePurpose"`
	StackLevel *json.Number  `json:"stackLevel"`
	Sources    []string      `json:"chargingLimitSource"`
}

// profileClearing is the payload of a ClearChargingProfile.
type profileClearing struct {
	ID       *json.Number     `json:"chargingProfileId"`
	Criteria clearingCriteria `json:"chargingProfileCriteria"`
}

// clearingCriteria are the fields that a profile has when the station clears it.
type clearingCriteria struct {
	EVSE       *json.Number `json:"evseId"`
	Purpose    string       `json:"chargingProfilePurpose"`
	StackLevel *json.Number `json:"stackLevel"`
}

// names returns the question about the profiles that the station clears: the one
// with the id, or else those that fit the criteria.
func (clearing profileClearing) names() profileQuestion {
	if clearing.ID != nil {
		return profileQuestion{Profile: profileCriteria{IDs: []json.Number{*clearing.ID}}}
	}

	return profileQuestion{
		EVSE: clearing.Criteria.EVSE,
		Profile: profileCriteria{
			Purpose: clearing.Criteria.Purpose, StackLevel: clearing.Criteria.StackLevel,
		},
	}
}

// asksFor reports whether the question is about profile (Part 2, K09.FR.03 to
// K09.FR.06). What the CSMS leaves out fits every profile.
func (question profileQuestion) asksFor(profile installedProfile) bool {
	wanted := question.Profile

	return (question.EVSE == nil || equalNumbers(*question.EVSE, profile.evse)) &&
		(len(wanted.IDs) == 0 || slices.ContainsFunc(wanted.IDs, func(id json.Number) bool {
			return equalNumbers(id, profile.ID)
		})) &&
		(wanted.Purpose == "" || wanted.Purpose == profile.Purpose) &&
		(wanted.StackLevel == nil || equalNumbers(*wanted.StackLevel, profile.StackLevel)) &&
		(len(wanted.Sources) == 0 || slices.Contains(wanted.Sources, setByCSMS))
}

// profileReport is the payload of a ReportChargingProfiles.
type profileReport struct {
	RequestID json.Number       `json:"requestId"`
	EVSE      json.Number       `json:"evseId"`
	Source    string            `json:"chargingLimitSource"`
	Continues bool              `json:"tbc,omitempty"`
	Profiles  []json.RawMessage `json:"chargingProfile"`
}

// installedProfiles returns the charging profiles of station.
func installedProfiles(state api.State, station string) []installedProfile {
	key := profilesKey(station)
	value, _ := state.Pop(key)

	profiles, ok := value.([]installedProfile)
	if ok {
		state.Stash(key, profiles)
	}

	return profiles
}

// dropProfiles removes the charging profiles of station for which drop is true.
func dropProfiles(state api.State, station string, drop func(installedProfile) bool) {
	kept := slices.DeleteFunc(slices.Clone(installedProfiles(state, station)), drop)
	state.Stash(profilesKey(station), kept)
}

// keepProfiles follows the charging profiles of station through answer, which the
// station gave to call.
func keepProfiles(state api.State, station string, call Frame, answer json.RawMessage) {
	var result struct {
		Status string `json:"status"`
	}

	if json.Unmarshal(answer, &result) != nil || result.Status != statusAccepted {
		return
	}

	switch call.Action {
	case "SetChargingProfile":
		installProfile(state, station, call.Payload)
	case "ClearChargingProfile":
		clearProfiles(state, station, call.Payload)
	default: // the others change no profile
	}
}

// installProfile adds the profile of request, a SetChargingProfile. It replaces the
// one with the same id (Part 2, K01.FR.05).
func installProfile(state api.State, station string, request json.RawMessage) {
	var set struct {
		EVSE    json.Number     `json:"evseId"`
		Profile json.RawMessage `json:"chargingProfile"`
	}

	profile := installedProfile{}
	if json.Unmarshal(request, &set) != nil || json.Unmarshal(set.Profile, &profile.profileFields) != nil {
		return // the message is valid, so this does not happen
	}

	profile.evse, profile.content = set.EVSE, set.Profile

	dropProfiles(state, station, func(old installedProfile) bool { return equalNumbers(old.ID, profile.ID) })
	state.Stash(profilesKey(station), append(installedProfiles(state, station), profile))
}

// clearProfiles removes the profiles that request, a ClearChargingProfile, names by
// its id or else by its criteria (Part 2, K10.FR.03 and K10.FR.04).
func clearProfiles(state api.State, station string, request json.RawMessage) {
	var clearing profileClearing
	if json.Unmarshal(request, &clearing) != nil {
		return // the message is valid, so this does not happen
	}

	named := clearing.names()
	dropProfiles(state, station, named.asksFor)
}

// transactionEvent is what the station keeps in mind of a TransactionEvent.
type transactionEvent struct {
	Type        string          `json:"eventType"`
	Transaction transactionInfo `json:"transactionInfo"`
}

type transactionInfo struct {
	ID string `json:"transactionId"`
}

// endProfiles removes the profiles that end with event, a message of station: those
// of a transaction that ends, and in OCPP 2.1 those of every transaction when the
// station boots. A station of OCPP 2.0.1 keeps them (Part 2, K01.FR.27), and one of
// OCPP 2.1 only when it says so (ChargingProfilePersistence).
func (k keywords) endProfiles(state api.State, station string, event Frame) {
	switch event.Action {
	case "BootNotification":
		var boot struct {
			Reason string `json:"reason"`
		}

		// The CSMS can ask for the message without a boot.
		isBoot := json.Unmarshal(event.Payload, &boot) == nil && boot.Reason != "Triggered"
		if isBoot && k.protocol.Version == api.OCPP21 {
			dropProfiles(state, station, func(profile installedProfile) bool {
				return profile.Purpose == purposeTransaction
			})
		}
	case actionTransaction:
		var ended transactionEvent
		if json.Unmarshal(event.Payload, &ended) != nil || ended.Type != "Ended" {
			return
		}

		dropProfiles(state, station, func(profile installedProfile) bool {
			return profile.Purpose == purposeTransaction &&
				strings.EqualFold(profile.TransactionID, ended.Transaction.ID)
		})
	default: // the others end no profile
	}
}

// profileReports returns what station has to report after request, a
// GetChargingProfiles: one message for each EVSE with a profile that request asks
// for.
func profileReports(state api.State, station string, request json.RawMessage) ([]profileReport, error) {
	var question profileQuestion
	if err := json.Unmarshal(request, &question); err != nil {
		return nil, fmt.Errorf("read the request: %w", err)
	}

	var reports []profileReport

	for _, profile := range installedProfiles(state, station) {
		if !question.asksFor(profile) {
			continue
		}

		at := slices.IndexFunc(reports, func(report profileReport) bool {
			return equalNumbers(report.EVSE, profile.evse)
		})
		if at < 0 {
			at = len(reports)
			reports = append(reports, profileReport{
				RequestID: question.RequestID, EVSE: profile.evse, Source: setByCSMS,
			})
		}

		reports[at].Profiles = append(reports[at].Profiles, profile.content)
	}

	// Each message but the last one says that more follow (Part 2, K09.FR.02).
	for at := range len(reports) - 1 {
		reports[at].Continues = true
	}

	return reports, nil
}

// sendReports sends reports, each after the answer to the one before (Part 4,
// section 4.1.1). A CALLERROR fails no step: no step is about the report.
func (k keywords) sendReports(ctx context.Context, state api.State, station string, reports []profileReport) error {
	const action = "ReportChargingProfiles"

	for _, report := range reports {
		payload, err := json.Marshal(report)
		if err != nil {
			return fmt.Errorf("write %s: %w", action, err)
		}

		call := &pending{station: station, action: action, messageID: nextMessageID(state, action)}

		err = k.send(ctx, state, station, Frame{Type: Call, ID: call.messageID, Action: action, Payload: payload})
		if err != nil {
			return err
		}

		answer, err := k.receiveAnswer(ctx, state, call, reportTimeout)
		if err == nil && answer.Type == CallResult {
			err = k.checkResponse(action, answer.Payload)
		}

		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			// A step that reads until its own time ends must not take this for that.
			err = fmt.Errorf("%w within %s", errNoAnswer, reportTimeout)
		}

		if err != nil {
			return fmt.Errorf("answer to %s: %w", action, err)
		}

		state.Logf("station %q reported %d charging profiles of EVSE %s, and got a %s",
			station, len(report.Profiles), report.EVSE, answer.Type)
	}

	return nil
}

// checkResponse returns an error for the payload of an answer that breaks the
// message definition of action.
func (k keywords) checkResponse(action string, payload json.RawMessage) error {
	known, err := k.message(action)
	if err != nil {
		return err
	}

	if _, err := known.Response(payload); err != nil {
		return breaks(sectionValidity, err)
	}

	return nil
}

// stationStaysOnline implements:
//
//	station {station:string} stays online for {duration:duration}
//
// The station answers in that time what the CSMS sends by itself, as while an
// operator asks (ADR 0036). It keeps a CALL that an operator asked for.
func (k keywords) stationStaysOnline(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	reader := askedCalls{keywords: k, state: state, station: station}

	online, cancel := context.WithTimeout(ctx, args.Duration("duration"))
	defer cancel()

	err := reader.AnswerHeld(ctx)
	for err == nil && online.Err() == nil {
		err = reader.AnswerNext(online)
	}

	if err != nil && (online.Err() == nil || ctx.Err() != nil || !errors.Is(err, context.DeadlineExceeded)) {
		return fmt.Errorf("station %q: %w", station, err)
	}

	return nil
}
