// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	_ "github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/runner"
)

const storyOwnStation = `Meta
    Name:      Station of a story
    Id:        ID
    Tags:      ocpp1.6, helper
    Stations:  1
    Timeout:   10s

Scenario: Register and connect
    Given the operator has registered station "CP01"
    When  station "CP01" connects to the CSMS
`

// stationsOf runs two stories and returns the identities that the adapter and
// the CSMS got, each once.
func stationsOf(t *testing.T, own bool, identity string) (registered, connected map[string]bool) {
	t.Helper()

	registered, connected = map[string]bool{}, map[string]bool{}

	var mu sync.Mutex

	csms := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		connected[strings.TrimPrefix(r.URL.Path, "/")] = true

		w.WriteHeader(http.StatusNotFound)
	}))
	defer csms.Close()

	storyDir := t.TempDir()
	for _, id := range []string{"first", "second"} {
		writeFile(t, storyDir+"/"+id+".story", strings.Replace(storyOwnStation, "ID", id, 1))
	}

	adapter := &mock.Controller{}
	cfg := noopCfg(storyDir)
	cfg.CSMSEndpoint = "ws" + strings.TrimPrefix(csms.URL, "http")
	cfg.Control = adapter
	cfg.OwnStations = own
	cfg.Security.StationID = identity

	if _, err := runner.Run(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}

	for _, call := range adapter.Calls() {
		registered[call.Args[0]] = true
	}

	return registered, connected
}

// Nothing that a story leaves in the CSMS may change another one, so each story
// can have its own stations (ADR 0046), also with an identity of the operator (ADR
// 0048).
func TestRun_OwnStations(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		own      bool
		identity string
		want     []string
	}{
		{name: "shared", want: []string{"CP01"}},
		{name: "own", own: true, want: []string{"CP01-a7937b64", "CP01-16367aac"}},
		{name: "shared with an identity", identity: "EVSE-7", want: []string{"EVSE-7"}},
		{name: "own with an identity", own: true, identity: "EVSE-7", want: []string{"EVSE-7-a7937b64", "EVSE-7-16367aac"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			registered, connected := stationsOf(t, test.own, test.identity)
			for _, station := range test.want {
				if !registered[station] || !connected[station] {
					t.Errorf("registered %v, connected %v; want %s", registered, connected, station)
				}
			}

			if len(registered) != len(test.want) || len(connected) != len(test.want) {
				t.Errorf("registered %v, connected %v; want %v", registered, connected, test.want)
			}
		})
	}
}
