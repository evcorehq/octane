// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package control_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// This example asks the CSMS, through a control adapter, to send
// RemoteStartTransaction to station CP01. A story then checks the CALL on
// the wire.
func Example() {
	adapter := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.Method, r.URL)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer adapter.Close()

	client, err := control.New(adapter.URL, "", nil)
	if err != nil {
		fmt.Println(err)

		return
	}

	err = client.SendCommand(context.Background(), "CP01", api.Command{
		OCPPVersion: "1.6",
		Action:      "RemoteStartTransaction",
		Payload:     json.RawMessage(`{"connectorId":1,"idTag":"ABC"}`),
	})
	fmt.Println(err)

	// Output:
	// POST /v1/stations/CP01/commands/RemoteStartTransaction?ocppVersion=1.6
	// <nil>
}
