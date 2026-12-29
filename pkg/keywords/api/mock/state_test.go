// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package mock_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	// stashKey is the scratch key the stash tests use.
	stashKey = "call-id"

	// stationID is the station identity the controller tests use.
	stationID = "CP01"

	// sleepFor is the duration the sleep tests wait on the clock.
	sleepFor = time.Second

	// bootInterval is the heartbeat interval passed to the controller.
	bootInterval = 300
)

// errControl is the error the controller tests make every call return.
var errControl = errors.New("control refused")

// TestState_StashAndPop asserts that Pop returns a stashed value once.
func TestState_StashAndPop(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.Stash(stashKey, "abc")

	got, ok := state.Pop(stashKey)
	if !ok || got != "abc" {
		t.Fatalf("Pop = %v, %v; want abc, true", got, ok)
	}

	_, ok = state.Pop(stashKey)
	if ok {
		t.Error("second Pop found the value; want it consumed")
	}
}

// TestState_CSMSBaseURLAndControl asserts the setters and their getters.
func TestState_CSMSBaseURLAndControl(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()

	if state.CSMSBaseURL() != "" || state.Control() != nil {
		t.Fatal("a new state has a CSMS URL or a controller")
	}

	state.SetCSMSBaseURL("ws://csms.test/ocpp")

	control := &mock.Controller{Err: nil}
	state.SetControl(control)

	if state.CSMSBaseURL() != "ws://csms.test/ocpp" {
		t.Errorf("CSMSBaseURL = %q", state.CSMSBaseURL())
	}

	if state.Security() != (api.Security{}) {
		t.Error("a new state has security settings")
	}

	security := api.Security{TLSURL: "wss://csms.test/ocpp"}
	state.SetSecurity(security)

	if state.Security() != security {
		t.Error("Security does not return the settings that were set")
	}

	if state.Control() != control {
		t.Error("Control does not return the controller that was set")
	}
}

// TestState_SleepUsesTheClock asserts that Sleep waits on the injected
// clock and returns the context's error once cancelled.
func TestState_SleepUsesTheClock(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	clk := clock.Deterministic(time.Time{})
	state.SetClock(clk)

	done := make(chan error, 1)

	go func() { done <- state.Sleep(context.Background(), sleepFor) }()

	// Advance until the sleeper has registered and returned.
	for {
		clk.Advance(sleepFor)

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("Sleep: %v", err)
			}

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			err = state.Sleep(ctx, sleepFor)
			if !errors.Is(err, context.Canceled) {
				t.Errorf("Sleep with a cancelled context: err = %v, want context.Canceled", err)
			}

			return
		default:
		}
	}
}

// TestStation_Close asserts that Close marks the station closed.
func TestStation_Close(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()

	if !station.IsOpen() {
		t.Fatal("a new station is not open")
	}

	err := station.Close()
	if err != nil {
		t.Fatalf("Close: %v", err)
	}

	if station.IsOpen() {
		t.Error("IsOpen after Close = true, want false")
	}
}

// TestStation_SendTextAndExpectText asserts that SendText records the
// decoded frame, that ExpectText returns a queued frame as JSON text, and
// that SendText refuses text that is not a JSON array.
func TestStation_SendTextAndExpectText(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	station := mock.NewMockStation()

	err := station.SendText(ctx, []byte(`[2,"1","Heartbeat",{}]`))
	if err != nil {
		t.Fatalf("SendText: %v", err)
	}

	sent := station.SentFrames()
	if len(sent) != 1 || sent[0][2] != "Heartbeat" {
		t.Errorf("SentFrames = %v, want the Heartbeat CALL", sent)
	}

	if err := station.SendText(ctx, []byte("not json")); err == nil {
		t.Error("SendText(not json) = nil, want an error")
	}

	station.QueueFrame([]any{3, "1", map[string]any{}})

	text, err := station.ExpectText(ctx)
	if err != nil {
		t.Fatalf("ExpectText: %v", err)
	}

	if string(text) != `[3,"1",{}]` {
		t.Errorf("ExpectText = %s, want [3,\"1\",{}]", text)
	}

	station.SetExpectError(errControl)

	if _, err := station.ExpectText(ctx); !errors.Is(err, errControl) {
		t.Errorf("ExpectText with an expect error = %v, want %v", err, errControl)
	}
}

// TestController_RecordsCalls asserts that each call is recorded in order
// with its arguments and returns Err.
func TestController_RecordsCalls(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	control := &mock.Controller{Err: errControl}

	errs := []error{
		control.RegisterStation(ctx, stationID, api.StationRegistration{OCPPVersion: "1.6"}),
		control.SetBootNotificationResponse(ctx, stationID, "Accepted", bootInterval),
		control.ProvisionIDToken(
			ctx,
			"TAG1",
			api.IDToken{
				OCPPVersion: "2.1", Status: "Accepted", Type: "Central", GroupID: "G1", GroupType: "Local",
				Account: []byte(`{}`),
			},
		),
		control.SendCommand(ctx, stationID, api.Command{
			OCPPVersion: "2.1", Action: "Reset", Payload: []byte(`{"type":"Soft"}`),
		}),
		control.LimitTransaction(ctx, stationID, []byte(`{"maxCost":5}`)),
		control.ProvideChargingProfiles(ctx, stationID, true),
		control.Pay(ctx, stationID, []byte(`{"evseId":1}`)),
		control.ScanQRCode(ctx, stationID, []byte(`{"evseId":2}`)),
	}

	for index, err := range errs {
		if !errors.Is(err, errControl) {
			t.Errorf("call %d: err = %v, want errControl", index, err)
		}
	}

	want := []mock.ControlCall{
		{Operation: "RegisterStation", Args: []string{stationID, "1.6", "0", "", "", ""}},
		{Operation: "SetBootNotificationResponse", Args: []string{stationID, "Accepted", "300"}},
		{Operation: "ProvisionIDToken", Args: []string{"TAG1", "2.1", "Accepted", "Central", "G1", "Local", "{}"}},
		{Operation: "SendCommand", Args: []string{stationID, "Reset", `{"type":"Soft"}`, "2.1"}},
		{Operation: "LimitTransaction", Args: []string{stationID, `{"maxCost":5}`}},
		{Operation: "ProvideChargingProfiles", Args: []string{stationID, "true"}},
		{Operation: "Pay", Args: []string{stationID, `{"evseId":1}`}},
		{Operation: "ScanQRCode", Args: []string{stationID, `{"evseId":2}`}},
	}

	got := control.Calls()
	if len(got) != len(want) {
		t.Fatalf("Calls = %d calls, want %d", len(got), len(want))
	}

	for index := range want {
		if got[index].Operation != want[index].Operation || !slices.Equal(got[index].Args, want[index].Args) {
			t.Errorf("call %d = %+v, want %+v", index, got[index], want[index])
		}
	}
}

// TestState_RunValue asserts that a value set for the run is returned.
func TestState_RunValue(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	if value, ok := state.RunValue("name"); ok {
		t.Errorf("RunValue = %s, want none", value)
	}

	state.SetRunValue("name", []byte(`1`))

	if value, ok := state.RunValue("name"); !ok || string(value) != "1" {
		t.Errorf("RunValue = %s, %t; want 1", value, ok)
	}
}
