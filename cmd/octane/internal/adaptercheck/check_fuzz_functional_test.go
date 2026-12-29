// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package adaptercheck_test

import (
	"net/http"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/adaptercheck"
)

// FuzzRun_password answers a registration with any body. A password that a
// station of OCPP 1.6 can use is one that a station of OCPP 2.1 can use too.
func FuzzRun_password(f *testing.F) {
	for _, seed := range []string{
		`{"basicAuthPassword":"6d616465"}`, `{"basicAuthPassword":"made"}`, `{"basicAuthPassword":""}`,
		`{"basicAuthPassword":1}`, `{}`, `null`, `[]`, `"made"`, `{"basicAuthPassword"`, "", "\xff",
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, body []byte) {
		results := check(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) }, "")

		for _, name := range []string{password16, password21} {
			if got := results[name].Status; got != adaptercheck.Works && got != adaptercheck.Breaks {
				t.Fatalf("%s: %q", name, got)
			}
		}

		if results[password16].Status == adaptercheck.Works && results[password21].Status != adaptercheck.Works {
			t.Fatalf("OCPP 1.6 %+v, OCPP 2.1 %+v", results[password16], results[password21])
		}
	})
}
