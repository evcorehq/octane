// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// ── csmsEnqueuesClearCache tests ──────────────────────────────────────────────

// Test_csmsEnqueuesClearCache_stashesCallID verifies that the keyword parses
// the inbound ClearCache CALL and stashes the uniqueID.
func Test_csmsEnqueuesClearCache_stashesCallID(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{
		msgTypeCall, csmsUniqueID, actionClearCache,
		map[string]any{},
	})
	state := newState(t, station)

	fn := resolveFunc(t, patternCSMSSendClearCache)
	args := api.NewArgs(map[string]any{
		"station": stationHandle,
		"timeout": defaultTimeout,
	})

	err := fn(context.Background(), state, args)
	if err != nil {
		t.Errorf("csmsEnqueuesClearCache: want nil, got %v", err)
	}

	val, ok := state.Pop("ocpp16:csms_call:" + stationHandle + ":ClearCache")
	if !ok {
		t.Fatal("csmsEnqueuesClearCache: want stashed uniqueID, got nothing")
	}

	uid, ok := val.(string)
	if !ok {
		t.Fatalf("stashed uniqueID: want string, got %T", val)
	}

	if uid != csmsUniqueID {
		t.Errorf("stashed uniqueID: want %q, got %q", csmsUniqueID, uid)
	}
}

// ── stationRespondsToClearCache tests ─────────────────────────────────────────

// Test_stationRespondsToClearCache_sendsCALLRESULT verifies that the respond
// keyword sends a CALLRESULT with status="Accepted".
func Test_stationRespondsToClearCache_sendsCALLRESULT(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	state.Stash("ocpp16:csms_call:"+stationHandle+":ClearCache", csmsUniqueID)

	fn := resolveFunc(t, patternStationRespondsClearCache)
	args := api.NewArgs(map[string]any{
		"station": stationHandle,
		"status":  statusAccepted,
	})

	err := fn(context.Background(), state, args)
	if err != nil {
		t.Fatalf("stationRespondsToClearCache: want nil, got %v", err)
	}

	respPayload := requireSentCallResultPayload(
		t,
		station,
		"stationRespondsToClearCache",
	)
	if respPayload["status"] != statusAccepted {
		t.Errorf(
			"payload.status: want %q, got %v",
			statusAccepted,
			respPayload["status"],
		)
	}
}

// Test_csmsEnqueuesClearCache_failsOnExtraField verifies that a
// ClearCache.req with a field fails: the message has no fields (OCPP 1.6
// section 6.11, OCPP-J 1.6 errata v1.0 item 3.1).
func Test_csmsEnqueuesClearCache_failsOnExtraField(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{
		msgTypeCall, csmsUniqueID, actionClearCache,
		map[string]any{"connectorId": float64(connectorIDOne)},
	})
	state := newState(t, station)

	fn := resolveFunc(t, patternCSMSSendClearCache)

	err := fn(context.Background(), state, api.NewArgs(map[string]any{
		"station": stationHandle,
		"timeout": defaultTimeout,
	}))
	if err == nil {
		t.Error("csmsEnqueuesClearCache: want error for a field in ClearCache.req, got nil")
	}
}

// Test_csmsEnqueuesClearCache_failsOnOtherAction verifies that a CALL for
// another action fails the step.
func Test_csmsEnqueuesClearCache_failsOnOtherAction(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionReset, map[string]any{"type": resetTypeSoft}})
	state := newState(t, station)

	fn := resolveFunc(t, patternCSMSSendClearCache)

	err := fn(context.Background(), state, api.NewArgs(map[string]any{
		"station": stationHandle,
		"timeout": defaultTimeout,
	}))
	if err == nil {
		t.Error("csmsEnqueuesClearCache: want error for a Reset CALL, got nil")
	}
}

// Test_stationRespondsToClearCache_failsOnUnknownStatus verifies that a
// status that is not a ClearCacheStatus (OCPP 1.6 section 7.20) fails the
// step and sends nothing.
func Test_stationRespondsToClearCache_failsOnUnknownStatus(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	state.Stash("ocpp16:csms_call:"+stationHandle+":ClearCache", csmsUniqueID)

	fn := resolveFunc(t, patternStationRespondsClearCache)

	err := fn(context.Background(), state, api.NewArgs(map[string]any{
		"station": stationHandle,
		"status":  statusUnlocked,
	}))
	if err == nil {
		t.Error("stationRespondsToClearCache: want error for status Unlocked, got nil")
	}

	if sent := station.SentFrames(); len(sent) != emptyCollectionCount {
		t.Errorf("stationRespondsToClearCache: sent %d frames, want none", len(sent))
	}
}
