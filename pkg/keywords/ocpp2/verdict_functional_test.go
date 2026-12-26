// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// A BasicAuthPassword has 16 to 64 characters of a passwordString (requirement
// A00.FR.205 and Part 2, section 2.1.1).
func Test_isPassword(t *testing.T) {
	t.Parallel()

	const rest = "0123456789abcde"

	for value, want := range map[any]bool{
		strings.Repeat("a", 15): false, strings.Repeat("a", 16): true,
		strings.Repeat("a", 64): true, strings.Repeat("a", 65): false,
		nil: false, 1234567890123456: false,
	} {
		if got := isPassword(value); got != want {
			t.Errorf("isPassword(%v) = %v, want %v", value, got, want)
		}
	}

	for _, char := range "azAZ09*-_=:+|@." {
		if !isPassword(rest + string(char)) {
			t.Errorf("%q is refused", char)
		}
	}

	// The characters next to the ranges, and others that OCPP leaves out.
	for _, char := range "`{[/;&~ é" {
		if isPassword(rest + string(char)) {
			t.Errorf("%q is accepted", char)
		}
	}
}

// With a control endpoint the CSMS must send the certificate of the operator
// step. A person may choose another one.
func Test_checkCertificate(t *testing.T) {
	t.Parallel()

	byHand, controlled := mock.NewMockState(), mock.NewMockState()
	controlled.SetControl(new(mock.Controller))

	other := newCertificate(t)

	for name, tc := range map[string]struct {
		state *mock.State
		value any
		want  error
	}{
		"the certificate":           {controlled, lifecycle.TestCertificate(), nil},
		"another one":               {controlled, other, errOtherCertificate},
		"another one, by hand":      {byHand, other, nil},
		"no certificate, by hand":   {byHand, "x", errNoCertificate},
		"no text":                   {controlled, 1, errNoCertificate},
		"two certificates, by hand": {byHand, other + other, errNoCertificate},
	} {
		if err := checkCertificate(tc.state, tc.value); !errors.Is(err, tc.want) {
			t.Errorf("%s: error %v, want %v", name, err, tc.want)
		}
	}
}

func newCertificate(t *testing.T) string {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{SerialNumber: big.NewInt(1)}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// The element "<none>" ends a list, also a list of nothing else.
func Test_match_endOfList(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		want, got string
		matches   bool
	}{
		{`{"a":["<none>"]}`, `{"a":[]}`, true},
		{`{"a":["<none>"]}`, `{"a":[1]}`, false},
		{`{"a":[1,"<none>"]}`, `{"a":[1]}`, true},
		{`{"a":[1,"<none>"]}`, `{"a":[1,2]}`, false},
		{`{"a":[1,"<none>"]}`, `{"a":[]}`, false},
		{`{"a":[]}`, `{"a":[1]}`, true},
		{`{"a":1e999999999}`, `{"a":1}`, false},
	} {
		want, err := readObject([]byte(tc.want))
		if err != nil {
			t.Fatal(err)
		}

		got, err := readObject([]byte(tc.got))
		if err != nil {
			t.Fatal(err)
		}

		if err := match(mock.NewMockState(), "CP01", want, got); (err == nil) != tc.matches {
			t.Errorf("match(%s, %s) = %v, want a match: %v", tc.want, tc.got, err, tc.matches)
		}
	}
}
