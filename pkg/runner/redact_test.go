// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package runner

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

func TestRedactor(t *testing.T) {
	t.Parallel()

	security := api.Security{StationPassword: "00112233445566778899aabbccddeeff"}
	redact := newRedactor(security)

	for input, want := range map[string]string{
		`{"value":"00112233445566778899AABBCCDDEEFF"}`:  `{"value":"***"}`,
		"new password " + security.NextPassword() + ".": "new password ***.",
		`[2,"1","ChangeConfiguration",{"key":"AuthorizationKey","value":"0f0f"}]`: `[2,"1",` +
			`"ChangeConfiguration",{"key":"AuthorizationKey","value":"***"}]`,
		`{"value" : "0f0f","key":"authorizationkey"}`: `{"value":"***","key":"authorizationkey"}`,
		`{"key":"AuthorizationKey","value":"a\"b\\"}`: `{"key":"AuthorizationKey","value":"***"}`,
		`{"key":"HeartbeatInterval","value":"0f0f"}`:  `{"key":"HeartbeatInterval","value":"0f0f"}`,
		"nothing to hide": "nothing to hide",
	} {
		if got := string(redact.text([]byte(input))); got != want {
			t.Errorf("text(%q) = %q, want %q", input, got, want)
		}
	}

	if got := newRedactor(api.Security{}).text([]byte("abc")); string(got) != "abc" {
		t.Errorf("without a password: text = %q, want it unchanged", got)
	}
}

// A password that is text travels as text in OCPP 2.x and in hexadecimal form in
// OCPP 1.6 (ADR 0045).
func TestRedactor_textPassword(t *testing.T) {
	t.Parallel()

	const password = "secret|of+CP01.ok" //nolint:gosec // for tests only

	redact := newRedactor(api.Security{StationPassword: password})
	digits := hex.EncodeToString([]byte(password))

	for _, secret := range []string{password, digits, strings.ToUpper(digits)} {
		if got := string(redact.text([]byte("a " + secret + " b"))); got != "a *** b" {
			t.Errorf("text with %q = %q, want it hidden", secret, got)
		}
	}
}

// The token of the URL is hidden as it is and as the URL has it.
func TestRedactor_token(t *testing.T) {
	t.Parallel()

	redact := newRedactor(api.Security{StationToken: "a/b+c&d-0123"}) //nolint:gosec // for tests only

	for input, want := range map[string]string{
		"wss://csms/a%2Fb+c&d-0123/CP01":          "wss://csms/***/CP01",
		"wss://csms/CP01?auth=a%2Fb%2Bc%26d-0123": "wss://csms/CP01?auth=***",
		"token a/b+c&d-0123.":                     "token ***.",
	} {
		if got := string(redact.text([]byte(input))); got != want {
			t.Errorf("text(%q) = %q, want %q", input, got, want)
		}
	}
}
