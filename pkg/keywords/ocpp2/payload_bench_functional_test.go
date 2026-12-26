// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// BenchmarkMatchPayload compares an inventory report of a hundred variables with
// what a story wants. The elements are in the opposite order, the slowest case.
func BenchmarkMatchPayload(b *testing.B) {
	const variables = 100

	want, got := make([]any, 0, variables), make([]any, 0, variables)

	for index := range variables {
		want = append(want, map[string]any{"instance": string(rune('a' + index)), "value": "<any>"})
		got = append(
			got,
			map[string]any{"instance": string(rune('a' + variables - 1 - index)), "value": "x", "more": true},
		)
	}

	state := mock.NewMockState()

	for b.Loop() {
		if err := match(state, "CP01", map[string]any{"list": want}, map[string]any{"list": got}); err != nil {
			b.Fatal(err)
		}
	}
}
