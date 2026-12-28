// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package api_test

import (
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const testPassword = "00112233445566778899aabbccddeeff"

func TestSecurityEndpoint(t *testing.T) {
	t.Parallel()

	full := api.Security{
		BasicAuthURL: "ws://csms:2", TLSURL: "wss://csms:3", ClientCertificateURL: "wss://csms:4",
	}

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
		"profile 3":                  {full, 3, "wss://csms:4", false},
		"profile 3 falls back":       {api.Security{TLSURL: "wss://csms:3"}, 3, "wss://csms:3", false},
		"profile 3 without endpoint": {api.Security{}, 3, "", true},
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

func TestSecurityECDSAEndpoint(t *testing.T) {
	t.Parallel()

	full := api.Security{
		TLSURL: "wss://csms:3", ClientCertificateURL: "wss://csms:4",
		TLSECDSAURL: "wss://csms:5", ClientCertificateECDSAURL: "wss://csms:6",
	}

	tests := map[string]struct {
		security api.Security
		profile  int
		want     string
		skips    bool
	}{
		"profile 2":                  {full, 2, "wss://csms:5", false},
		"profile 2, one address":     {api.Security{TLSURL: "wss://csms:3"}, 2, "wss://csms:3", false},
		"profile 2 without endpoint": {api.Security{}, 2, "", true},
		"profile 3":                  {full, 3, "wss://csms:6", false},
		"profile 3, one address": {
			api.Security{TLSECDSAURL: "wss://csms:5", ClientCertificateURL: "wss://csms:4"},
			3,
			"wss://csms:4",
			false,
		},
		"profile 3 like profile 2": {
			api.Security{TLSECDSAURL: "wss://csms:5", TLSURL: "wss://csms:3"},
			3,
			"wss://csms:5",
			false,
		},
		"all profiles at one address": {api.Security{TLSURL: "wss://csms:3"}, 3, "wss://csms:3", false},
		"profile 3 without endpoint":  {api.Security{}, 3, "", true},
	}
	for name, test := range tests {
		got, err := test.security.ECDSAEndpoint(test.profile)
		if got != test.want || errors.Is(err, api.ErrNotSupported) != test.skips {
			t.Errorf("%s: ECDSAEndpoint = %q, %v; want %q, skips %t", name, got, err, test.want, test.skips)
		}
	}

	if _, err := full.ECDSAEndpoint(4); !errors.Is(err, api.ErrInvalidSecurityProfile) {
		t.Errorf("profile 4 does not exist: error %v", err)
	}
}

func TestSecurityValidate(t *testing.T) {
	t.Parallel()

	for name, password := range map[string]string{
		"15 characters":            "abcdefghijklmno",
		"65 characters":            strings.Repeat("a", 65),
		"space":                    "a password with spaces",
		"not ASCII":                "contraseña-de-CP01",
		"line end":                 "abcdefghijklmnop\n",
		"15 bytes, no hexadecimal": "0011223344zz",
	} {
		err := (api.Security{StationPassword: password}).Validate()
		if !errors.Is(err, api.ErrInvalidPassword) || strings.Contains(err.Error(), password) {
			t.Errorf("%s: Validate = %v, want ErrInvalidPassword without the password", name, err)
		}
	}

	for _, password := range []string{
		"", testPassword, testPassword + "00112233", "abcdefghijklmnop", "aA0*-_=:+|@.aA0*", strings.Repeat("a", 64),
	} {
		if err := (api.Security{StationPassword: password}).Validate(); err != nil {
			t.Errorf("Validate(%q): %v", password, err)
		}
	}
}

// A certificate must name the station and its owner.
func TestSecurityCertificate(t *testing.T) {
	t.Parallel()

	certificate := func(subject pkix.Name) api.Security {
		return api.Security{StationCertificate: &tls.Certificate{Leaf: &x509.Certificate{Subject: subject}}}
	}
	full := certificate(pkix.Name{CommonName: "SN-0001", Organization: []string{"Example CPO"}})

	if got, err := full.Certificate(); got != full.StationCertificate || err != nil || full.Validate() != nil {
		t.Errorf("Certificate = %v, %v; Validate = %v", got, err, full.Validate())
	}

	if _, err := (api.Security{}).Certificate(); !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("Certificate without a certificate: error %v, want ErrNotSupported", err)
	}

	for name, security := range map[string]api.Security{
		"no serial number": certificate(pkix.Name{Organization: []string{"Example CPO"}}),
		"no organization":  certificate(pkix.Name{CommonName: "SN-0001"}),
		"no leaf":          {StationCertificate: &tls.Certificate{}},
	} {
		if err := security.Validate(); !errors.Is(err, api.ErrInvalidStationCertificate) {
			t.Errorf("%s: Validate = %v, want ErrInvalidStationCertificate", name, err)
		}
	}
}

// The expired certificate has expired, and the other one names another station.
func TestSecurityInvalidCertificates(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	certificate := func(serialNumber string, end time.Time) *tls.Certificate {
		return &tls.Certificate{Leaf: &x509.Certificate{
			Subject:  pkix.Name{CommonName: serialNumber, Organization: []string{"Example CPO"}},
			NotAfter: end,
		}}
	}
	full := api.Security{
		StationCertificate: certificate("SN-0001", now.Add(time.Hour)),
		ExpiredCertificate: certificate("SN-0001", now.Add(-time.Second)),
		OtherCertificate:   certificate("SN-0002", now.Add(time.Hour)),
	}

	if err := full.Validate(); err != nil {
		t.Errorf("Validate = %v", err)
	}

	if got, err := full.Expired(now); got != full.ExpiredCertificate || err != nil {
		t.Errorf("Expired = %v, %v", got, err)
	}

	if _, err := full.Expired(now.Add(-time.Second)); !errors.Is(err, api.ErrNotExpired) {
		t.Errorf("Expired while it is valid: error %v, want ErrNotExpired", err)
	}

	if got, err := full.Other(); got != full.OtherCertificate || err != nil {
		t.Errorf("Other = %v, %v", got, err)
	}

	_, noExpired := (api.Security{}).Expired(now)
	_, noOther := (api.Security{}).Other()

	if !errors.Is(noExpired, api.ErrNotSupported) || !errors.Is(noOther, api.ErrNotSupported) {
		t.Errorf("errors without certificates = %v and %v, want ErrNotSupported", noExpired, noOther)
	}

	full.OtherCertificate = full.StationCertificate
	if err := full.Validate(); !errors.Is(err, api.ErrSameStation) {
		t.Errorf("Validate with the same station = %v, want ErrSameStation", err)
	}
}

// The derived password is a valid AuthorizationKey (16 to 20 bytes), is
// always the same, and differs from the first one.
// isHex reports whether text holds hexadecimal digits only.
func isHex(text []byte) bool {
	_, err := hex.DecodeString(string(text))

	return err == nil
}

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

	// A CSMS may store a password as text, so its bytes are hexadecimal digits.
	if text, err := hex.DecodeString(next); err != nil || !isHex(text) {
		t.Errorf("NextPassword = %q, want the hexadecimal form of printable characters", next)
	}

	if got := (api.Security{}).NextPassword(); got != "" {
		t.Errorf("NextPassword without a password = %q, want none", got)
	}
}

// The password has one form in the settings, and the form of each OCPP version
// on the wire (ADR 0045).
func TestSecurityPassword(t *testing.T) {
	t.Parallel()

	const (
		text   = "secret-of-CP01:ok"
		long   = "a-password-of-24-letters"
		digits = "00112233445566778899"
	)

	for name, test := range map[string]struct {
		password string
		version  api.OCPPVersion
		want     string
	}{
		"hexadecimal, 1.6":        {testPassword, api.OCPP16, testPassword},
		"hexadecimal, 2.0.1":      {testPassword, api.OCPP201, testPassword},
		"text, 1.6":               {text, api.OCPP16, hex.EncodeToString([]byte(text))},
		"text, 2.0.1":             {text, api.OCPP201, text},
		"text, 2.1":               {text, api.OCPP21, text},
		"long text, 2.1":          {long, api.OCPP21, long},
		"long text, 1.6":          {long, api.OCPP16, ""},
		"10 bytes are text, 1.6":  {digits, api.OCPP16, hex.EncodeToString([]byte(digits))},
		"10 bytes are text, 2.1":  {digits, api.OCPP21, digits},
		"no password":             {"", api.OCPP16, ""},
		"no password, OCPP 2.0.1": {"", api.OCPP201, ""},
	} {
		got, err := api.Security{StationPassword: test.password}.Password(test.version)
		if got != test.want || errors.Is(err, api.ErrNotSupported) != (test.want == "") {
			t.Errorf("%s: Password = %q, %v; want %q", name, got, err, test.want)
		}
	}
}

func TestSecurityIdentity(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ id, station, want string }{
		{"", "CP01", "CP01"},
		{"EVSE-7", "CP01", "EVSE-7"},
		{"EVSE-7", "CP02", "CP02"},
	} {
		if got := (api.Security{StationID: test.id}).Identity(test.station); got != test.want {
			t.Errorf("Identity(%q) with StationID %q = %q, want %q", test.station, test.id, got, test.want)
		}
	}

	for _, id := range []string{"CP:01", "CP\n01", "CP\xff", strings.Repeat("a", 49)} {
		if err := (api.Security{StationID: id}).Validate(); !errors.Is(err, api.ErrInvalidStationID) {
			t.Errorf("Validate with StationID %q = %v, want ErrInvalidStationID", id, err)
		}
	}

	for _, id := range []string{"RDAM|123", "Station 7", strings.Repeat("ñ", 48)} {
		if err := (api.Security{StationID: id}).Validate(); err != nil {
			t.Errorf("Validate with StationID %q: %v", id, err)
		}
	}
}
