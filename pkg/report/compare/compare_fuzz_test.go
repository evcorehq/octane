// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package compare_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/octane/pkg/report/compare"
)

// FuzzCompare checks that a report is equal to itself, whatever its frames are.
func FuzzCompare(f *testing.F) {
	for _, seed := range []string{
		`[2,"1","Heartbeat",{}]`,
		`[3,"1",{"transactionId":[1,{"interval":2}],"at":"2026-01-01T00:00:00Z"}]`,
		`[4,"1","InternalError","",{}]`,
		`[9]`, `null`, `{"a":1e400}`, `"text"`,
	} {
		f.Add([]byte(seed), []byte(seed))
	}

	f.Fuzz(func(t *testing.T, first, second []byte) {
		if !json.Valid(first) || !json.Valid(second) {
			return
		}

		report := []byte(`{"schemaVersion":1,"stories":[{"testId":"a","scopeKey":"CP01","status":"passed",` +
			`"tracePresent":true,"trace":{"frames":[` + string(first) + `,` + string(second) + `]}}]}`)

		got, err := compare.Compare(report, report, compare.Options{})
		if err != nil || len(got) != 0 {
			t.Fatalf("Compare of a report with itself = %v, %v", got, err)
		}
	})
}

// FuzzCompareReport checks that any file is a report or an error.
func FuzzCompareReport(f *testing.F) {
	f.Add([]byte(`{"schemaVersion":1,"stories":[{"testId":"a","tracePresent":true,"trace":{"frames":[null]}}]}`))
	f.Add([]byte(`{"schemaVersion":2}`))
	f.Add([]byte(`{"schemaVersion":1,"stories":[{},{}]}`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := compare.Compare(data, data, compare.Options{})
		if len(got) != 0 {
			t.Fatalf("Compare of a report with itself = %v, %v", got, err)
		}
	})
}
