// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package api_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const testPassword = "00112233445566778899aabbccddeeff"

func TestSecurityEndpoint(t *testing.T) {
	t.Parallel()

	full := api.Security{BasicAuthURL: "ws://csms:2", TLSURL: "wss://csms:3"}

	tests := map[string]struct {
		security api.Security
		profile  int
		want     string
		skips    bool
	}{
		"profile 0":                  {full, 0, "ws://csms:1", false},
		"profile 1":                  {full, 1, "ws://csms:2", false},
		"profile 1 falls back":       {api.Security{}, 1, "ws://csms:1", false},
		"profile 2":                  {full, 2, "wss://csms:3", false},
		"profile 2 without endpoint": {api.Security{}, 2, "", true},
		"profile 3":                  {full, 3, "", true},
	}
	for name, test := range tests {
		got, err := test.security.Endpoint(test.profile, "ws://csms:1")
		if got != test.want || errors.Is(err, api.ErrNotSupported) != test.skips {
			t.Errorf("%s: Endpoint = %q, %v; want %q, skips %t", name, got, err, test.want, test.skips)
		}
	}

	if _, err := full.Endpoint(4, "ws://csms:1"); err == nil || errors.Is(err, api.ErrNotSupported) {
		t.Errorf("profile 4 does not exist: error %v, want a failure", err)
	}
}

func TestSecurityValidate(t *testing.T) {
	t.Parallel()

	for name, password := range map[string]string{
		"not hexadecimal": "zz112233445566778899aabbccddeeff",
		"15 bytes":        "00112233445566778899aabbccddee",
		"21 bytes":        "00112233445566778899aabbccddeeff0011223344",
	} {
		if err := (api.Security{StationPassword: password}).Validate(); err == nil {
			t.Errorf("%s: Validate gave no error", name)
		}
	}

	for _, password := range []string{"", testPassword, testPassword + "00112233"} {
		if err := (api.Security{StationPassword: password}).Validate(); err != nil {
			t.Errorf("Validate(%q): %v", password, err)
		}
	}
}

// The derived password is a valid AuthorizationKey (16 to 20 bytes), is
// always the same, and differs from the first one.
func TestSecurityNextPassword(t *testing.T) {
	t.Parallel()

	security := api.Security{StationPassword: testPassword}
	next := security.NextPassword()

	if next == testPassword || next != security.NextPassword() {
		t.Errorf("NextPassword = %q", next)
	}

	if err := (api.Security{StationPassword: next}).Validate(); err != nil {
		t.Errorf("NextPassword is not valid: %v", err)
	}

	if got, err := security.Password(); got != testPassword || err != nil {
		t.Errorf("Password = %q, %v", got, err)
	}

	if _, err := (api.Security{}).Password(); !errors.Is(err, api.ErrNotSupported) || err.Error() == "" {
		t.Errorf("Password without a password: error %v, want ErrNotSupported", err)
	}

	if got := (api.Security{}).NextPassword(); got != "" {
		t.Errorf("NextPassword without a password = %q, want none", got)
	}
}
