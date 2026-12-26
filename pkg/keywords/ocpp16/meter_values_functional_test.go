// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Test_sendMeterValues_sendsCALLFrameWithConnectorAndValue verifies that the
// keyword sends a CALL frame with action="MeterValues", the correct connectorId,
// and the sampled value.
func Test_sendMeterValues_sendsCALLFrameWithConnectorAndValue(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	fn := resolveFunc(t, patternSendMeterValues)
	args := api.NewArgs(map[string]any{
		"station":     stationHandle,
		"connectorId": connectorIDOne,
		"value":       sampledValue,
	})

	err := fn(context.Background(), state, args)
	if err != nil {
		t.Fatalf("sendMeterValues: unexpected error: %v", err)
	}

	payload := requireSentCallPayload(
		t,
		station,
		"sendMeterValues",
		actionMeterValues,
	)
	if payload["connectorId"] != float64(connectorIDOne) {
		t.Errorf(
			"payload.connectorId: want %d, got %v",
			connectorIDOne,
			payload["connectorId"],
		)
	}

	text, err := json.Marshal(payload["meterValue"])
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(text), `"value":"`+sampledValue+`"`) {
		t.Errorf("payload.meterValue = %s, want the value %s", text, sampledValue)
	}
}

// Test_csmsAcknowledgesMeterValues_passesOnEmptyConf verifies that the keyword
// passes when the CSMS returns an empty CALLRESULT (OCPP 1.6 §4.7).
func Test_csmsAcknowledgesMeterValues_passesOnEmptyConf(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)

	station.QueueFrame([]any{
		msgTypeCallResult, "octane-metervalues-1",
		map[string]any{},
	})

	sendFn := resolveFunc(t, patternSendMeterValues)
	sendArgs := api.NewArgs(map[string]any{
		"station":     stationHandle,
		"connectorId": connectorIDOne,
		"value":       sampledValue,
	})

	if err := sendFn(context.Background(), state, sendArgs); err != nil {
		t.Fatalf("sendMeterValues: %v", err)
	}

	ackFn := resolveFunc(t, patternCSMSAcksMeter)
	ackArgs := api.NewArgs(map[string]any{"timeout": defaultTimeout})

	err := ackFn(context.Background(), state, ackArgs)
	if err != nil {
		t.Errorf("csmsAcknowledgesMeterValues: want nil, got %v", err)
	}
}
