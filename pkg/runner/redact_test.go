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
		`{"variable":{"name":"BasicAuthPassword"},"attributeValue":"made by the CSMS"}`: `{"variable":` +
			`{"name":"BasicAuthPassword"},"attributeValue":"***"}`,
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
// OCPP 1.6 (ADR 0048).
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
