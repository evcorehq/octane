// SPDX-License-Identifier: MIT

//go:build !functional && !integration

// Package redact_test contains unit tests for the redact package.
// Task: T-007-12.
package redact_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/internal/redact"
)

const (
	// authKeyToken is the credential key name for bearer tokens.
	authKeyToken = "token"

	// authKeyPassword is the credential key name for passwords.
	authKeyPassword = "password"

	// authKeyBasic is the credential key name for Basic auth credentials.
	authKeyBasic = "basic"
)

// TestAuthBlock_redactsToken verifies that a token field in an auth
// block is replaced by the placeholder.
func TestAuthBlock_redactsToken(t *testing.T) {
	t.Parallel()

	input := map[string]any{authKeyToken: "secret-token-value"}
	got := redact.AuthBlock(input)

	if got[authKeyToken] != redact.Placeholder {
		t.Errorf(
			"token: got %q, want %q",
			got[authKeyToken],
			redact.Placeholder,
		)
	}
}

// TestAuthBlock_redactsPassword verifies that a password field in an
// auth block is replaced by the placeholder.
func TestAuthBlock_redactsPassword(t *testing.T) {
	t.Parallel()

	input := map[string]any{authKeyPassword: "s3cr3t"}
	got := redact.AuthBlock(input)

	if got[authKeyPassword] != redact.Placeholder {
		t.Errorf(
			"password: got %q, want %q",
			got[authKeyPassword],
			redact.Placeholder,
		)
	}
}

// TestAuthBlock_redactsBasic verifies that a basic field in an auth
// block is replaced by the placeholder.
func TestAuthBlock_redactsBasic(t *testing.T) {
	t.Parallel()

	input := map[string]any{authKeyBasic: "dXNlcjpwYXNz"}
	got := redact.AuthBlock(input)

	if got[authKeyBasic] != redact.Placeholder {
		t.Errorf(
			"basic: got %q, want %q",
			got[authKeyBasic],
			redact.Placeholder,
		)
	}
}

// TestAuthBlock_redactsAllFields verifies that all fields in an auth
// block are replaced — deny-by-default means every key is a credential.
func TestAuthBlock_redactsAllFields(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		authKeyToken:    "tok",
		authKeyPassword: "pw",
		authKeyBasic:    "b64",
		"other":         "value",
	}
	got := redact.AuthBlock(input)

	for key, val := range got {
		if val != redact.Placeholder {
			t.Errorf("key %q: got %q, want %q", key, val, redact.Placeholder)
		}
	}
}

// TestAuthBlock_doesNotMutateInput verifies that AuthBlock returns a new
// map and does not modify the original.
func TestAuthBlock_doesNotMutateInput(t *testing.T) {
	t.Parallel()

	original := "original-value"
	input := map[string]any{authKeyToken: original}

	_ = redact.AuthBlock(input)

	if input[authKeyToken] != original {
		t.Errorf(
			"input mutated: got %q, want %q",
			input[authKeyToken],
			original,
		)
	}
}

// TestHeader_redactsAuthorization verifies that the Authorization header
// is replaced by the placeholder.
func TestHeader_redactsAuthorization(t *testing.T) {
	t.Parallel()

	got := redact.Header("Authorization", "Bearer token123")

	if got != redact.Placeholder {
		t.Errorf("Authorization: got %q, want %q", got, redact.Placeholder)
	}
}

// TestHeader_redactsCookie verifies that the Cookie header is replaced
// by the placeholder.
func TestHeader_redactsCookie(t *testing.T) {
	t.Parallel()

	got := redact.Header("Cookie", "session=abc")

	if got != redact.Placeholder {
		t.Errorf("Cookie: got %q, want %q", got, redact.Placeholder)
	}
}

// TestHeader_redactsXAPIKey verifies that the X-Api-Key header is
// replaced by the placeholder.
func TestHeader_redactsXAPIKey(t *testing.T) {
	t.Parallel()

	got := redact.Header("X-Api-Key", "key-abc123")

	if got != redact.Placeholder {
		t.Errorf("X-Api-Key: got %q, want %q", got, redact.Placeholder)
	}
}

// TestHeader_preservesSafeHeader verifies that a non-sensitive header
// such as Content-Type is returned unchanged.
func TestHeader_preservesSafeHeader(t *testing.T) {
	t.Parallel()

	value := "application/json"
	got := redact.Header("Content-Type", value)

	if got != value {
		t.Errorf("Content-Type: got %q, want %q", got, value)
	}
}

func Test_redact_Text_credentials(t *testing.T) {
	t.Parallel()

	//nolint:gosec // invented credentials: the test looks for them
	for text, want := range map[string]string{
		`dial wss://CP01:pass@csms/ocpp: refused`:     `dial wss://<redacted>@csms/ocpp: refused`,
		`header Authorization: Basic Q1AwMTpwYXNz`:    `header Authorization: Basic <redacted>`,
		`sent Bearer abcdefgh1234`:                    `sent Bearer <redacted>`,
		`step "sends {\"password\": \"secret\"}"`:     `step "sends {\"password\": \"<redacted>\"}"`,
		`got {"idToken":{"idToken":"AA","type":"x"}}`: `got {"idToken":{"idToken":"<redacted>","type":"x"}}`,
		`the bearer of a token`:                       `the bearer of a token`,
		`mail a@b.example, 1:30`:                      `mail a@b.example, 1:30`,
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
