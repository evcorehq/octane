// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	patternOffer    = "station {station:string} offers subprotocols {subprotocols:string} to the CSMS"
	patternNone     = "the CSMS accepts none of the offered subprotocols"
	patternSelected = "the CSMS selects subprotocol {subprotocol:string}"

	// offerUnsupported holds only a subprotocol name that no OCPP
	// version uses (OCPP-J 1.6 section 3.1.2, Table 1).
	offerUnsupported = "ocpp0.1"
	// offerWithOCPP16 adds ocpp1.6 after the unsupported name.
	offerWithOCPP16 = "ocpp0.1,ocpp1.6"
)

// runOffer runs the offer step against baseURL and returns the state.
func runOffer(t *testing.T, baseURL, subprotocols string) *mock.State {
	t.Helper()

	state := mock.NewMockState()
	state.SetCSMSBaseURL(baseURL)

	err := resolveFunc(t, patternOffer)(
		context.Background(),
		state,
		api.NewArgs(map[string]any{
			"station":      stationHandle,
			"subprotocols": subprotocols,
		}),
	)
	if err != nil {
		t.Fatalf("offer step: unexpected error: %v", err)
	}

	return state
}

// runCheck runs one of the two checks that follow the offer step.
func runCheck(t *testing.T, state *mock.State, pattern string, vals map[string]any) error {
	t.Helper()

	return resolveFunc(t, pattern)(context.Background(), state, api.NewArgs(vals))
}

// newRefusingServer answers every opening handshake with 400, so the
// connection is never upgraded.
func newRefusingServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()

	srv := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "unsupported subprotocol", http.StatusBadRequest)
		}),
	)

	return srv, "ws" + strings.TrimPrefix(srv.URL, "http")
}

// OCPP-J 1.6 section 3.2: without a common subprotocol the server
// completes the handshake with no Sec-WebSocket-Protocol header.
func Test_lifecycle_subprotocol_noHeaderMeansNoneAccepted(t *testing.T) {
	t.Parallel()

	srv, baseURL := newOCPP16Server(t)
	defer srv.Close()

	state := runOffer(t, baseURL, offerUnsupported)

	if err := runCheck(t, state, patternNone, nil); err != nil {
		t.Fatalf("none check: want nil, got %v", err)
	}
}

// OCPP-J 1.6 section 3.2 asks for a completed handshake, so a refused
// upgrade fails the check.
func Test_lifecycle_subprotocol_refusedUpgradeFailsNoneCheck(t *testing.T) {
	t.Parallel()

	srv, baseURL := newRefusingServer(t)
	defer srv.Close()

	state := runOffer(t, baseURL, offerUnsupported)

	if err := runCheck(t, state, patternNone, nil); err == nil {
		t.Fatal("none check after a refused upgrade: want error, got nil")
	}
}

// OCPP-J 1.6 section 3.2: the server names the subprotocol it selects.
func Test_lifecycle_subprotocol_selectsOCPP16(t *testing.T) {
	t.Parallel()

	srv, baseURL := newOCPP16Server(t)
	defer srv.Close()

	state := runOffer(t, baseURL, offerWithOCPP16)

	err := runCheck(t, state, patternSelected, map[string]any{"subprotocol": subprotocolOCPP16})
	if err != nil {
		t.Fatalf("selected check: want nil, got %v", err)
	}

	sta, err := state.Station(stationHandle)
	if err != nil || !sta.IsOpen() {
		t.Fatalf("station after a selected subprotocol: want open, got %v", err)
	}

	_ = sta.Close()
}

func Test_lifecycle_subprotocol_selectedFailsNoneCheck(t *testing.T) {
	t.Parallel()

	srv, baseURL := newOCPP16Server(t)
	defer srv.Close()

	state := runOffer(t, baseURL, offerWithOCPP16)

	if err := runCheck(t, state, patternNone, nil); err == nil {
		t.Fatal("none check after ocpp1.6 was selected: want error, got nil")
	}
}

func Test_lifecycle_subprotocol_wrongSelectionFails(t *testing.T) {
	t.Parallel()

	srv, baseURL := newOCPP16Server(t)
	defer srv.Close()

	state := runOffer(t, baseURL, offerWithOCPP16)

	err := runCheck(t, state, patternSelected, map[string]any{"subprotocol": "ocpp1.5"})
	if err == nil {
		t.Fatal("selected check for ocpp1.5: want error, got nil")
	}
}

func Test_lifecycle_subprotocol_noHeaderFailsSelectedCheck(t *testing.T) {
	t.Parallel()

	srv, baseURL := newOCPP16Server(t)
	defer srv.Close()

	state := runOffer(t, baseURL, offerUnsupported)

	err := runCheck(t, state, patternSelected, map[string]any{"subprotocol": subprotocolOCPP16})
	if err == nil {
		t.Fatal("selected check without a selection: want error, got nil")
	}
}

// An unreachable CSMS is not a subprotocol refusal.
func Test_lifecycle_subprotocol_unreachableFailsNoneCheck(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), shortDialTimeout)
	defer cancel()

	state := mock.NewMockState()
	state.SetCSMSBaseURL("ws://127.0.0.1:19998") // nothing listens here

	err := resolveFunc(t, patternOffer)(ctx, state, api.NewArgs(map[string]any{
		"station":      stationHandle,
		"subprotocols": offerUnsupported,
	}))
	if err != nil {
		t.Fatalf("offer step: unexpected error: %v", err)
	}

	if err := runCheck(t, state, patternNone, nil); err == nil {
		t.Fatal("none check for an unreachable CSMS: want error, got nil")
	}
}

func Test_lifecycle_subprotocol_errors(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()

	if err := runCheck(t, state, patternNone, nil); err == nil {
		t.Error("none check without an offer: want error, got nil")
	}

	err := runCheck(t, state, patternSelected, map[string]any{"subprotocol": subprotocolOCPP16})
	if err == nil {
		t.Error("selected check without an offer: want error, got nil")
	}

	err = resolveFunc(t, patternOffer)(context.Background(), state, api.NewArgs(map[string]any{
		"station":      stationHandle,
		"subprotocols": " , ",
	}))
	if err == nil {
		t.Error("offer with an empty list: want error, got nil")
	}

	err = resolveFunc(t, patternOffer)(context.Background(), state, api.NewArgs(map[string]any{
		"station":      stationHandle,
		"subprotocols": offerUnsupported,
	}))
	if err == nil {
		t.Error("offer with no CSMS endpoint: want error, got nil")
	}

	state.Stash("lifecycle:subprotocol_offer", "not an offer")

	if err := runCheck(t, state, patternNone, nil); err == nil {
		t.Error("none check with a wrong stash value: want error, got nil")
	}
}
