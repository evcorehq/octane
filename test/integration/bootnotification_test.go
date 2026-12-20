// SPDX-License-Identifier: MIT

//go:build reference

package integration_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/transport"
	"github.com/evcorehq/octane/pkg/wire"
)

// TestBootNotificationHandshake asserts that a BootNotification CALL sent to
// CitrineOS yields a CALLRESULT with status "Accepted" and the matching
// UniqueID, confirming end-to-end OCPP 1.6 framing over WebSocket.
func TestBootNotificationHandshake(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	sta, err := transport.Dial(
		ctx,
		// CP002, not CP001: the primitives smoke test uses CP001 in
		// parallel, and a CSMS may refuse a second connection for a
		// station identity that is already connected.
		"ws://localhost:9210/CP002",
		transport.DialOptions{
			Subprotocols: []string{"ocpp1.6"},
		},
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer sta.Close()

	// Send BootNotification CALL
	// [2, "bn-001", "BootNotification", {"chargePointModel":"TestCP","chargePointVendor":"OCTANE"}]
	callFrame := []any{float64(2), "bn-001", "BootNotification", map[string]any{
		"chargePointModel":  "TestCP",
		"chargePointVendor": "OCTANE",
	}}
	err = sta.Send(ctx, callFrame)
	if err != nil {
		t.Fatalf("send BootNotification: %v", err)
	}

	// Receive CALLRESULT
	inbound, err := sta.Expect(ctx)
	if err != nil {
		t.Fatalf("expect response: %v", err)
	}

	result, err := wire.ParseResult(inbound)
	if err != nil {
		t.Fatalf("parse result: %v", err)
	}

	if result.UniqueID != "bn-001" {
		t.Errorf("UniqueID = %q, want %q", result.UniqueID, "bn-001")
	}

	var payload struct {
		Status string `json:"status"`
	}
	err = json.Unmarshal(result.Payload, &payload)
	if err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}

	if payload.Status != "Accepted" {
		t.Errorf("status = %q, want Accepted", payload.Status)
	}
}
