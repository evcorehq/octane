// SPDX-License-Identifier: MIT

package ocpp16

import (
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// pendingInfo holds the outbound request context stashed by "send" keywords
// so that the subsequent "response" keyword can correlate the CALLRESULT
// without needing the station handle or message ID in the step text.
//
// Only the StatusNotification send keywords set connectorID, for the log line
// of the acknowledgment keyword.
type pendingInfo struct {
	station     string
	msgID       string
	action      string
	connectorID int
}

// lastAnswer names the last CALL of the CSMS that a step answered, so that "the
// CSMS accepts the response without error" knows which CALLERROR to look for.
type lastAnswer struct {
	station  string
	uniqueID string
	action   ocpp16json.Action
}

const (
	// pendingKey is the stash key holding *pendingInfo from the most
	// recent "send" keyword. Popped by the matching "response" keyword.
	pendingKey = "ocpp16:pending"

	// lastPayloadKey is the stash key holding the most recent
	// confirmation from the CSMS, an ocpp16messages Conf value. Set by
	// "response" keywords; read (peek) by assertion keywords that inspect
	// specific fields.
	lastPayloadKey = "ocpp16:last_payload"

	// lastAnswerKey is the stash key holding the [lastAnswer]. Popped by
	// "the CSMS accepts the response without error".
	lastAnswerKey = "ocpp16:last_answer"
)

// transactionIDKey returns the per-station stash key holding the
// transactionId int that the CSMS gave to the last transaction of the station
// in StartTransaction.conf. Set by csmsRespondsToStartTransaction; consumed by
// sendStopTransaction, and by startTransaction, which begins another one.
func transactionIDKey(station string) string {
	return "ocpp16:transaction_id:" + station
}

// registeredKey returns the per-station stash key that records whether
// a successful BootNotification.conf with status "Accepted" has been
// received during this scenario execution.
func registeredKey(station string) string {
	return "ocpp16:registered:" + station
}

// connectorKey returns the per-station, per-connector stash key that
// holds the last status string reported by StatusNotification.
func connectorKey(station string, connectorID int) string {
	return fmt.Sprintf("ocpp16:connector:%s:%d", station, connectorID)
}

// msgCounterKey returns the per-station stash key for the incrementing
// message ID counter used by nextMsgID.
func msgCounterKey(station string) string {
	return "ocpp16:msg_counter:" + station
}

// csmsCallIDKey returns the per-station, per-action stash key holding the
// uniqueID of any CSMS-initiated CALL. Set by receiveCSMSRequest;
// consumed by the corresponding response keyword.
func csmsCallIDKey(station, action string) string {
	return fmt.Sprintf("ocpp16:csms_call:%s:%s", station, action)
}

// askedKey returns the per-station, per-action stash key that records that an
// operator asked the CSMS for a CALL. Set by askCommand; consumed by
// receiveCSMSRequest.
func askedKey(station string, action ocpp16json.Action) string {
	return fmt.Sprintf("ocpp16:asked:%s:%s", station, action)
}

// reservationKey returns the per-station stash key holding the last
// reservenow.Req that the station received. Set by csmsSendsReserveNow;
// read (peek) by the keywords for "the reservation".
func reservationKey(station string) string {
	return "ocpp16:reservation:" + station
}

// localListKey returns the per-station stash key holding the
// []sendlocallist.Req that the station received, oldest first. Set by
// csmsSendsLocalList; read (peek) by the keywords for "the local list
// update".
func localListKey(station string) string {
	return "ocpp16:local_list:" + station
}

// remoteStartKey returns the per-station stash key holding the last
// remotestarttransaction.Req that the station received. Set by
// csmsSendsRemoteStart; consumed by remoteStartHasProfile.
func remoteStartKey(station string) string {
	return "ocpp16:remote_start:" + station
}

// chargingProfilesKey returns the per-station stash key holding the
// []ocpp16types.ChargingProfile that the station received, oldest first.
// Read (peek) by the keywords for "the charging profile".
func chargingProfilesKey(station string) string {
	return "ocpp16:charging_profiles:" + station
}

// compositeRequestKey returns the per-station stash key holding the
// getcompositeschedule.Req that the station has to answer.
func compositeRequestKey(station string) string {
	return "ocpp16:composite_request:" + station
}

// heldCalls holds the Calls that the CSMS sent on one connection of a station.
type heldCalls struct {
	connection api.StationValue
	calls      []ocpp16json.Call
}

// heldCallsKey returns the per-station stash key holding the
// [heldCalls] that the CSMS sent while a station keyword waited for
// an answer. Set by expectConfirmation; consumed by receiveCSMSRequest.
func heldCallsKey(station string) string {
	return "ocpp16:held_calls:" + station
}

// usedIDs holds the UniqueIds of the Calls that the CSMS sent on one connection of
// a station, with the Action of each.
type usedIDs struct {
	connection api.StationValue
	ids        map[string]ocpp16json.Action
}

// csmsIDsKey returns the per-station stash key holding the [usedIDs].
func csmsIDsKey(station string) string {
	return "ocpp16:csms_ids:" + station
}

// popCSMSCallID retrieves and removes the uniqueID stashed by a
// CSMS-initiated CALL keyword (receiveCSMSRequest). Returns the uniqueID
// and nil, or an empty string and an error if the key is absent.
func popCSMSCallID(state api.State, station, action string) (string, error) {
	val, ok := state.Pop(csmsCallIDKey(station, action))
	if !ok {
		return "", api.MissingStepError(fmt.Sprintf(
			"ocpp16: station %q: no %s uniqueID stashed; call the CSMS-send keyword first",
			station,
			action,
		))
	}

	uid, ok := val.(string)
	if !ok {
		return "", fmt.Errorf(
			"ocpp16: station %q: %s uniqueID stash has unexpected type %T",
			station, action, val,
		)
	}

	return uid, nil
}

// popPending retrieves and removes the *pendingInfo stashed by the
// preceding "send" keyword, which must have sent action.
func popPending(state api.State, action ocpp16json.Action) (*pendingInfo, error) {
	info, ok := pop[*pendingInfo](state, pendingKey)
	if !ok || info.action != string(action) {
		return nil, api.MissingStepError(fmt.Sprintf("ocpp16: no pending %s; send one first", action))
	}

	return info, nil
}

// pop removes and returns the value of type T under key. It returns false when
// there is none.
func pop[T any](state api.State, key string) (T, bool) {
	val, _ := state.Pop(key)
	typed, ok := val.(T)

	return typed, ok
}

// peek is [pop], but leaves the value there for the next step, whatever its
// type is.
func peek[T any](state api.State, key string) (T, bool) {
	val, ok := state.Pop(key)
	if ok {
		state.Stash(key, val)
	}

	typed, ok := val.(T)

	return typed, ok
}
