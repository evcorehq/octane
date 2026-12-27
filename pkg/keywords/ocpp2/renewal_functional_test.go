// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	sendsRequest = `station "CP01" sends SignCertificate {"csr": "<certificate-signing-request>",` +
		` "certificateType": "ChargingStationCertificate"}`
	expectsSigned = `the CSMS sends CertificateSigned {"certificateChain": "<signed-certificate>"}` +
		` to station "CP01" within 1 second`
	switches = `station "CP01" switches to the signed certificate`
)

// authority signs the certificates of the tests.
type authority struct {
	key *ecdsa.PrivateKey
	now time.Time
}

func newAuthority(t *testing.T, now time.Time) authority {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	return authority{key: key, now: now}
}

// certify returns a certificate in DER form for key, valid for one hour.
func (a authority) certify(t *testing.T, key crypto.PublicKey) []byte {
	t.Helper()

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "SN-0001", Organization: []string{"EVCore"}},
		NotBefore:    a.now,
		NotAfter:     a.now.Add(time.Hour),
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, key, a.key)
	if err != nil {
		t.Fatal(err)
	}

	return der
}

// renewalScript returns a script whose station has a client certificate.
func renewalScript(t *testing.T) (script, authority) {
	t.Helper()

	s := newScript()
	ca := newAuthority(t, s.state.Now())

	leaf, err := x509.ParseCertificate(ca.certify(t, ca.key.Public()))
	if err != nil {
		t.Fatal(err)
	}

	s.state.SetSecurity(api.Security{StationCertificate: &tls.Certificate{
		Certificate: [][]byte{leaf.Raw}, PrivateKey: ca.key, Leaf: leaf,
	}})

	return s, ca
}

// requestedKey returns the public key in the last SignCertificateRequest.
func requestedKey(t *testing.T, s script) crypto.PublicKey {
	t.Helper()

	var (
		frame   []json.RawMessage
		payload struct {
			CSR string `json:"csr"`
		}
	)

	if err := json.Unmarshal([]byte(s.sent(t)), &frame); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(frame[len(frame)-1], &payload); err != nil {
		t.Fatal(err)
	}

	block, _ := pem.Decode([]byte(payload.CSR))
	if block == nil {
		t.Fatalf("csr = %q, want PEM", payload.CSR)
	}

	request, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	return request.PublicKey
}

// signed queues a CertificateSignedRequest with a certificate for key.
func signed(t *testing.T, s script, ca authority, key crypto.PublicKey) {
	t.Helper()

	chain, err := json.Marshal(string(pem.EncodeToMemory(
		&pem.Block{Type: "CERTIFICATE", Bytes: ca.certify(t, key)},
	)))
	if err != nil {
		t.Fatal(err)
	}

	s.csms(t, `[2,"`+rand.Text()+`","CertificateSigned",{"certificateChain":`+string(chain)+`}]`)
}

// The station asks for a certificate, gets it and switches to it (use case
// A02).
func Test_certificate_renewed(t *testing.T) {
	t.Parallel()

	s, ca := renewalScript(t)
	s.pass(t, sendsRequest)
	signed(t, s, ca, requestedKey(t, s))
	s.pass(t, expectsSigned, `station "CP01" answers CertificateSigned {"status": "Accepted"}`, switches)
}

// A certificate for another key, one that the station did not ask for, and a
// switch without a certificate fail the step.
func Test_certificate_renewal_refused(t *testing.T) {
	t.Parallel()

	s, ca := renewalScript(t)
	s.fail(t, switches, "no signed certificate")

	signed(t, s, ca, ca.key.Public())
	s.fail(t, expectsSigned, "no new key pair")

	s.pass(t, sendsRequest)
	signed(t, s, ca, ca.key.Public())
	s.fail(t, expectsSigned, "public key of the Certificate Signing Request")

	s.fail(t, `station "CP01" sends SignCertificate {"csr": "<signed-certificate>"}`, "only an expected payload")
}

// Without a station certificate the story ends as skipped (ADR 0028).
func Test_certificate_renewal_notSupported(t *testing.T) {
	t.Parallel()

	if err := newScript().step(t, sendsRequest); !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("error = %v, want %v", err, api.ErrNotSupported)
	}
}
