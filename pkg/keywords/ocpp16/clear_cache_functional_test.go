// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Test_csmsSendsClearCache_failsOnExtraField verifies that a
// ClearCache.req with a field fails: the message has no fields (OCPP 1.6
// section 6.11, OCPP-J 1.6 errata v1.0 item 3.1).
func Test_csmsSendsClearCache_failsOnExtraField(t *testing.T) {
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
		t.Error("csmsSendsClearCache: want error for a field in ClearCache.req, got nil")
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

	if sent := station.SentFrames(); len(sent) != 0 {
		t.Errorf("stationRespondsToClearCache: sent %d frames, want none", len(sent))
	}
}
