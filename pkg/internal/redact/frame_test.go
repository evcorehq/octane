// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package redact_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/internal/redact"
)

func Test_redact_Frame(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ frame, want string }{
		"credential field": {
			frame: `[2,"abc","SetNetworkProfile",{"connectionData":{"identityDocument":` +
				`{"idToken":"station-01","password":"s3cr3t","type":"Basic"},"ocppVersion":"OCPP20"}}]`,
			want: `[2,"abc","SetNetworkProfile",{"connectionData":{"identityDocument":` +
				`{"idToken":"<redacted>","password":"<redacted>","type":"Basic"},"ocppVersion":"OCPP20"}}]`,
		},
		"JWT in a text": {
			frame: `[3,"abc",{"error":"invalid token eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ4In0.abc123"}]`,
			want:  `[3,"abc",{"error":"invalid token <redacted>"}]`,
		},
		"credentials in a text": {
			frame: `[4,"abc","InternalError","bad {\"password\":\"s3cr3t\"}",{"log":"Authorization: Basic dXNlcjpwYXNz"}]`,
			want:  `[4,"abc","InternalError","bad {\"password\":\"<redacted>\"}",{"log":"Authorization: Basic <redacted>"}]`,
		},
		"reported variable": {
			frame: `[2,"abc","NotifyReport",{"reportData":[{"variable":{"name":"BasicAuthPassword"},` +
				`"variableAttribute":[{"type":"Actual","value":"s3cr3t"}]}]}]`,
			want: `[2,"abc","NotifyReport",{"reportData":[{"variable":{"name":"BasicAuthPassword"},` +
				`"variableAttribute":[{"type":"Actual","value":"<redacted>"}]}]}]`,
		},
		"no JSON": {frame: `not-json`, want: `not-json`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := string(redact.Frame([]byte(test.frame))); got != test.want {
				t.Errorf("Frame(%s) = %s, want %s", test.frame, got, test.want)
			}
		})
	}
}
