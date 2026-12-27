// SPDX-License-Identifier: MIT

//go:build !functional && !integration

// Package redact_test contains unit tests for the redact package.
package redact_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/internal/redact"
)

func Test_redact_Text_credentials(t *testing.T) {
	t.Parallel()

	//nolint:gosec // invented credentials: the test looks for them
	for text, want := range map[string]string{
		`dial wss://CP01:pass@csms/ocpp: refused`:                    `dial wss://<redacted>@csms/ocpp: refused`,
		`dial wss://CP01:pa'ss@csms/ocpp: refused`:                   `dial wss://<redacted>@csms/ocpp: refused`,
		`dial wss://CP01:p@ss@csms/ocpp: refused`:                    `dial wss://<redacted>@csms/ocpp: refused`,
		`got {"password":"a\"b\\c","type":"x"}`:                      `got {"password":"<redacted>","type":"x"}`,
		`step "sends {\"password\": \"a\\\"b\\\\\", \"n\": 1}"`:      `step "sends {\"password\": \"<redacted>\", \"n\": 1}"`,
		`quoted twice {\\\"password\\\":\\\"secret\\\"}`:             `quoted twice {\\\"password\\\":\\\"<redacted>\\\"}`,
		`header Authorization: Basic Q1AwMTpwYXNz`:                   `header Authorization: Basic <redacted>`,
		`sent Bearer abcdefgh1234`:                                   `sent Bearer <redacted>`,
		`step "sends {\"password\": \"secret\"}"`:                    `step "sends {\"password\": \"<redacted>\"}"`,
		`got {"idToken":{"idToken":"AA","type":"x"}}`:                `got {"idToken":{"idToken":"<redacted>","type":"x"}}`,
		`token eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ4In0.abc123 rejected`: `token <redacted> rejected`,
		`the bearer of a token`:                                      `the bearer of a token`,
		`{"key":"AuthorizationKey","value":"s3cret"`:                 `{"key":"AuthorizationKey","value":"<redacted>"`,
		`got "{\"value\":\"s3cret\",\"key\":\"AuthorizationKey\""`:   `got "{\"value\":\"<redacted>\",\"key\":\"AuthorizationKey\""`,
		`{"attributeValue":"s","name":"BasicAuthPassword"`:           `{"attributeValue":"<redacted>","name":"BasicAuthPassword"`,
		`{"key":"HeartbeatInterval","value":"300"`:                   `{"key":"HeartbeatInterval","value":"300"`,
		`mail a@b.example, 1:30`:                                     `mail a@b.example, 1:30`,
	} {
		if got := redact.Text(text); got != want {
			t.Errorf("Text(%q) = %q, want %q", text, got, want)
		}
	}
}

func Test_redact_Endpoint(t *testing.T) {
	t.Parallel()

	//nolint:gosec // invented credentials: the test looks for them
	for raw, want := range map[string]string{
		"wss://user:pass@csms.example.com:8443/ocpp?token=x": "wss://csms.example.com:8443",
		"localhost:9210": "",
		"":               "",
		"ws://%zz":       "",
	} {
		if got := redact.Endpoint(raw); got != want {
			t.Errorf("Endpoint(%q) = %q, want %q", raw, got, want)
		}
	}
}

func Test_redact_Frame_configuration(t *testing.T) {
	t.Parallel()

	for _, frame := range []string{
		`[2,"a","ChangeConfiguration",{"key":"AuthorizationKey","value":"s3cret"}]`,
		`[2,"a","SetVariables",{"setVariableData":[{"attributeValue":"s3cret","component":{"name":"SecurityCtrlr"},` +
			`"variable":{"name":"BasicAuthPassword"}}]}]`,
		`[2,"a","SetNetworkProfile",{"connectionData":{"vpn":{"key":"s3cret","password":"s3cret"}}}]`,
		`[2,"a","GetDiagnostics",{"location":"ftp://user:s3cret@files.example.com/logs"}]`,
	} {
		got := string(redact.Frame([]byte(frame)))
		if strings.Contains(got, "s3cret") || !strings.Contains(got, "redacted") {
			t.Errorf("Frame(%s) = %s, want no secret", frame, got)
		}
	}

	// Other keys keep their value.
	const other = `[2,"a","ChangeConfiguration",{"key":"HeartbeatInterval","value":"300"}]`

	got := string(redact.Frame([]byte(other)))
	if got != other {
		t.Errorf("Frame(%s) = %s, want it unchanged", other, got)
	}
}
