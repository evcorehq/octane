// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package redact_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/internal/redact"
)

// BenchmarkFrame hides the credentials of a TransactionEvent. Every message of a
// run passes here.
func BenchmarkFrame(b *testing.B) {
	frame := []byte(`[2,"octane-transactionevent-7","TransactionEvent",{"eventType":"Updated",` +
		`"timestamp":"2026-01-02T03:04:05.000Z","triggerReason":"MeterValuePeriodic","seqNo":4,` +
		`"transactionInfo":{"transactionId":"transaction-1","chargingState":"Charging"},"evse":{"id":1,"connectorId":1},` +
		`"idToken":{"idToken":"AABBCCDD","type":"ISO14443"},"meterValue":[{"timestamp":"2026-01-02T03:04:05.000Z",` +
		`"sampledValue":[{"value":1234.5,"measurand":"Energy.Active.Import.Register","unitOfMeasure":{"unit":"Wh"}}]}]}]`)

	b.SetBytes(int64(len(frame)))

	for b.Loop() {
		redact.Frame(frame)
	}
}
