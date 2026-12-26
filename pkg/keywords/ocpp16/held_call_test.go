// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package ocpp16

import (
	"testing"

	ocpp16json "github.com/evcorehq/ocpp16j"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// The keywords read the held Calls of a station in the order in which the
// CSMS sent them, each one once, and never those of another station.
func Test_takeHeldCall_order(t *testing.T) {
	t.Parallel()

	const station = "CS001"

	state := mock.NewMockState()
	want := []string{"first", "second", "third"}

	for _, id := range want {
		uniqueID, err := ocpp16json.NewUniqueId(id)
		if err != nil {
			t.Fatal(err)
		}

		call, err := ocpp16json.NewCall(uniqueID, "Heartbeat", []byte("{}"))
		if err != nil {
			t.Fatal(err)
		}

		holdCall(state, station, call)
	}

	if _, ok := takeHeldCall(state, "CS002"); ok {
		t.Error("takeHeldCall() of another station returned a Call")
	}

	for _, id := range want {
		call, ok := takeHeldCall(state, station)
		if !ok || call.UniqueId().String() != id {
			t.Errorf("takeHeldCall() = %q, %t, want %q", call.UniqueId().String(), ok, id)
		}
	}

	if _, ok := takeHeldCall(state, station); ok {
		t.Error("takeHeldCall() returned a fourth Call")
	}
}
