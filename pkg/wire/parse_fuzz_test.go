// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package wire_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/evcorehq/octane/pkg/wire"
)

// frameSeeds are messages that a CSMS can send, valid and not.
func frameSeeds() []string {
	return []string{
		`[2,"1","Heartbeat",{}]`,
		`[2,"1","Reset",{"type":"Hard"}]`,
		`[3,"1",{"currentTime":"2026-01-01T00:00:00Z"}]`,
		`[3,"1",null]`,
		`[4,"1","InternalError","",{}]`,
		`[4,"1","InternalError","text",{"a":[1.50,1e400]}]`,
		`[]`,
		`[2]`,
		`[2,1,"Heartbeat",{}]`,
		`["2","1","Heartbeat",{}]`,
		`[2.5,"1","Heartbeat",{}]`,
		`[2,"","",[]]`,
		`{"a":1}`,
		`[[[[`,
	}
}

// fuzzFrame checks parse with any JSON array: a refusal is a *FrameShapeError and
// the zero value, and an accepted frame gives the same value after a round trip.
func fuzzFrame[T any](f *testing.F, parse func([]any) (T, error), frame func(T) []any) {
	f.Helper()

	for _, seed := range frameSeeds() {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var input []any
		if json.Unmarshal(data, &input) != nil {
			return
		}

		got, err := parse(input)
		if err != nil {
			var shape *wire.FrameShapeError
			if !errors.As(err, &shape) {
				t.Fatalf("error %v is a %T, want a *FrameShapeError", err, err)
			}

			var zero T
			if !reflect.DeepEqual(got, zero) {
				t.Fatalf("refused, but got %+v", got)
			}

			return
		}

		encoded, err := json.Marshal(frame(got))
		if err != nil {
			t.Fatalf("encode %+v: %v", got, err)
		}

		var again []any
		if err := json.Unmarshal(encoded, &again); err != nil {
			t.Fatalf("decode %s: %v", encoded, err)
		}

		if second, err := parse(again); err != nil || !reflect.DeepEqual(second, got) {
			t.Fatalf("round trip of %s: %+v, %v; want %+v", encoded, second, err, got)
		}
	})
}

func FuzzParseCall(f *testing.F) {
	fuzzFrame(f, wire.ParseCall, func(c wire.Call) []any {
		return []any{wire.MessageTypeCall, c.UniqueID, c.Action, c.Payload}
	})
}

func FuzzParseResult(f *testing.F) {
	fuzzFrame(f, wire.ParseResult, func(r wire.Result) []any {
		return []any{wire.MessageTypeResult, r.UniqueID, r.Payload}
	})
}

func FuzzParseError(f *testing.F) {
	fuzzFrame(f, wire.ParseError, func(e wire.Error) []any {
		return []any{wire.MessageTypeError, e.UniqueID, e.ErrorCode, e.ErrorDescription, e.Details}
	})
}
