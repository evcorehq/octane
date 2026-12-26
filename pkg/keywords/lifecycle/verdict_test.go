// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package lifecycle

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/transport"
)

const verdictStation = "CS001"

var (
	// errClosed is the error of a connection that the CSMS closed.
	errClosed = io.EOF

	// errClosedIdle is that of net/http when the close comes before the request.
	errClosedIdle = errors.New("transport: dial: http: server closed idle connection")

	// errAlert is that of a TLS handshake which the CSMS ended with an alert.
	errAlert = &net.OpError{Op: "remote error", Err: tls.AlertError(42)}
)

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func stationSubject() pkix.Name {
	return pkix.Name{CommonName: "SN-0001", Organization: []string{"EVCore"}}
}

// signCertificate returns a certificate in PEM form for the public key of a
// Certificate Signing Request.
func signCertificate(t *testing.T, public any, subject pkix.Name, notBefore, notAfter time.Time) string {
	t.Helper()

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: subject, NotBefore: notBefore, NotAfter: notAfter,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, public, newKey(t))
	if err != nil {
		t.Fatal(err)
	}

	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// requestCertificate returns a state at the time now, and the request of its
// station for a new certificate.
func requestCertificate(t *testing.T, now time.Time) (*mock.State, *x509.CertificateRequest) {
	t.Helper()

	state := mock.NewMockState()
	state.SetNow(now)
	state.SetSecurity(api.Security{
		StationCertificate: &tls.Certificate{Leaf: &x509.Certificate{Subject: stationSubject()}},
	})

	text, err := NewSigningRequest(state, verdictStation)
	if err != nil {
		t.Fatal(err)
	}

	block, _ := pem.Decode([]byte(text))
	if block == nil || block.Type != "CERTIFICATE REQUEST" {
		t.Fatalf("NewSigningRequest() = %q, want a PEM block CERTIFICATE REQUEST", text)
	}

	request, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	return state, request
}

// The request names the serial number and the owner of the station.
func TestNewSigningRequest(t *testing.T) {
	t.Parallel()

	_, request := requestCertificate(t, time.Now())

	if err := request.CheckSignature(); err != nil {
		t.Errorf("signature of the request: %v", err)
	}

	if got, want := request.Subject.String(), stationSubject().String(); got != want {
		t.Errorf("subject of the request = %s, want %s", got, want)
	}
}

func TestNewSigningRequestWithoutCertificate(t *testing.T) {
	t.Parallel()

	if _, err := NewSigningRequest(mock.NewMockState(), verdictStation); !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("NewSigningRequest() error = %v, want %v", err, api.ErrNotSupported)
	}
}

// A station accepts a certificate only for its own key and its own name, and
// only while the certificate is valid (A02.FR.06). The two ends of the
// validity period belong to it.
func TestKeepSignedCertificate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)
	before, after := now.Add(-time.Hour), now.Add(time.Hour)

	tests := []struct {
		name                string
		subject             pkix.Name
		notBefore, notAfter time.Time
		otherKey            bool
		want                error
	}{
		{"valid", stationSubject(), before, after, false, nil},
		{"valid from now", stationSubject(), now, after, false, nil},
		{"valid until now", stationSubject(), before, now, false, nil},
		{"not valid yet", stationSubject(), now.Add(time.Second), after, false, errNotValidNow},
		{"expired", stationSubject(), before, now.Add(-time.Second), false, errNotValidNow},
		{"other key", stationSubject(), before, after, true, errOtherKey},
		{
			"other serial number",
			pkix.Name{CommonName: "SN-0002", Organization: []string{"EVCore"}},
			before, after, false, errOtherSubject,
		},
		{
			"other owner",
			pkix.Name{CommonName: "SN-0001", Organization: []string{"Other"}},
			before, after, false, errOtherSubject,
		},
		{"no owner", pkix.Name{CommonName: "SN-0001"}, before, after, false, errOtherSubject},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			state, request := requestCertificate(t, now)

			public := request.PublicKey
			if test.otherKey {
				public = newKey(t).Public()
			}

			chain := signCertificate(t, public, test.subject, test.notBefore, test.notAfter)

			err := KeepSignedCertificate(state, verdictStation, chain)
			if !errors.Is(err, test.want) {
				t.Fatalf("KeepSignedCertificate() error = %v, want %v", err, test.want)
			}

			if _, kept := state.Pop(signedCertificateKey(verdictStation)); kept != (test.want == nil) {
				t.Errorf("certificate kept = %t, want %t", kept, test.want == nil)
			}
		})
	}
}

// One request gives one certificate: a second one has no key.
func TestKeepSignedCertificateTwice(t *testing.T) {
	t.Parallel()

	now := time.Now()
	state, request := requestCertificate(t, now)
	chain := signCertificate(t, request.PublicKey, stationSubject(), now.Add(-time.Hour), now.Add(time.Hour))

	if err := KeepSignedCertificate(state, verdictStation, chain); err != nil {
		t.Fatal(err)
	}

	if err := KeepSignedCertificate(state, verdictStation, chain); !errors.Is(err, errNoNewKey) {
		t.Errorf("second KeepSignedCertificate() error = %v, want %v", err, errNoNewKey)
	}
}

func TestParseCertificatesChain(t *testing.T) {
	t.Parallel()

	now := time.Now()
	one := signCertificate(t, newKey(t).Public(), stationSubject(), now, now.Add(time.Hour))

	tests := []struct {
		name, chain string
		want        int
	}{
		{"one", one, 1},
		{"two", one + one, 2},
		{"space around", "\n " + one + " \n", 1},
		{"empty", "", 0},
		{"no PEM", "certificate", 0},
		{"text after", one + "certificate", 0},
		{"other block", string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1}})), 0},
		{
			"no certificate in the block",
			string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{1}})),
			0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			certificates, err := ParseCertificates(test.chain)
			if len(certificates) != test.want {
				t.Errorf("ParseCertificates() = %d certificates, want %d", len(certificates), test.want)
			}

			if wantError := test.want == 0; errors.Is(err, errNoCertificateChain) != wantError {
				t.Errorf("ParseCertificates() error = %v, want an error: %t", err, wantError)
			}
		})
	}
}

// A certificate breaks each rule on its own, and the smallest allowed keys
// break none.
func TestCheckCertificate(t *testing.T) {
	t.Parallel()

	const host = "csms.example.com"

	curve := func(curve elliptic.Curve) *ecdsa.PublicKey { return &ecdsa.PublicKey{Curve: curve} }
	modulus := func(bits uint) *rsa.PublicKey {
		return &rsa.PublicKey{N: new(big.Int).Lsh(big.NewInt(1), bits-1)}
	}
	owner := []string{"EVCore"}

	tests := []struct {
		name        string
		certificate x509.Certificate
		want        string
	}{
		{"smallest elliptic curve key", x509.Certificate{
			SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: host, Organization: owner},
			PublicKey: curve(elliptic.P224()),
		}, ""},
		{"smallest RSA key", x509.Certificate{
			SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "CSMS.example.com", Organization: owner},
			PublicKey: modulus(minRSABits),
		}, ""},
		{"short RSA key", x509.Certificate{
			SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: host, Organization: owner},
			PublicKey: modulus(minRSABits - 1),
		}, "A00.FR.502"},
		{"no serial number", x509.Certificate{
			Subject: pkix.Name{CommonName: host, Organization: owner}, PublicKey: curve(elliptic.P256()),
		}, "A00.FR.508"},
		{"serial number 0", x509.Certificate{
			SerialNumber: new(big.Int), Subject: pkix.Name{CommonName: host, Organization: owner},
			PublicKey: curve(elliptic.P256()),
		}, "A00.FR.508"},
		{"no owner", x509.Certificate{
			SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: host}, PublicKey: curve(elliptic.P256()),
		}, "A00.FR.509"},
		{"other domain name", x509.Certificate{
			SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "example.com", Organization: owner},
			PublicKey: curve(elliptic.P256()),
		}, "A00.FR.510"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := checkCertificate(&test.certificate, host)
			if test.want == "" {
				if err != nil {
					t.Errorf("checkCertificate() error = %v, want none", err)
				}

				return
			}

			broken, ok := errors.AsType[*api.RequirementError](err)
			if !ok || broken.Requirement != test.want {
				t.Errorf("checkCertificate() error = %v, want requirement %s", err, test.want)
			}
		})
	}
}

// Only an answer from 400 to 499 refuses a station. A closed connection
// or a TLS alert refuses only a station without a valid certificate: the CSMS
// sees the password after the TLS handshake.
func TestCSMSRefusesConnection(t *testing.T) {
	t.Parallel()

	status := func(code int) error { return &transport.UpgradeRefusedError{StatusCode: code} }

	tests := []struct {
		name           string
		err            error
		badCertificate bool
		refused        bool
	}{
		{"accepted", nil, false, false},
		{"accepted a bad certificate", nil, true, false},
		{"status 399", status(399), false, false},
		{"status 400", status(400), false, true},
		{"status 499", status(499), false, true},
		{"status 500", status(500), false, false},
		{"status 500 for a bad certificate", status(500), true, false},
		{"closed", errClosed, false, false},
		{"closed for a bad certificate", errClosed, true, true},
		{"closed when idle", errClosedIdle, false, false},
		{"closed when idle for a bad certificate", errClosedIdle, true, true},
		{"TLS alert", errAlert, false, false},
		{"TLS alert for a bad certificate", errAlert, true, true},
		{"other error", context.DeadlineExceeded, false, false},
		{"other error for a bad certificate", context.DeadlineExceeded, true, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			state := mock.NewMockState()
			state.Stash(connectionAttemptKey, &connectionAttempt{
				station: verdictStation, err: test.err, badCertificate: test.badCertificate,
			})

			err := csmsRefusesConnection(t.Context(), state, api.Args{})
			if (err == nil) != test.refused {
				t.Errorf("csmsRefusesConnection() error = %v, want refused: %t", err, test.refused)
			}
		})
	}
}
