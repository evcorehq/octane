// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Patterns and values of the certificate renewal keywords.
const (
	patternCSMSSendExtendedTrigger = "the CSMS sends ExtendedTriggerMessage" +
		" with requestedMessage {requestedMessage:string} to station {station:string} within {timeout:duration}"
	patternStationRespondsExtendedTrigger = "station {station:string} responds to ExtendedTriggerMessage" +
		" with status {status:string}"
	patternSendSignCertificate = "station {station:string} sends SignCertificate for a new key pair"
	patternCSMSRespondsSign    = "the CSMS responds to SignCertificate with status {status:string}" +
		" within {timeout:duration}"
	patternCSMSSendSigned = "the CSMS sends CertificateSigned with the signed certificate" +
		" to station {station:string} within {timeout:duration}"
	patternStationRespondsSigned = "station {station:string} responds to CertificateSigned with status {status:string}"
	patternSwitchCertificate     = "station {station:string} switches to the signed certificate"

	actionExtendedTrigger   = "ExtendedTriggerMessage"
	actionSignCertificate   = "SignCertificate"
	actionCertificateSigned = "CertificateSigned"

	fieldRequestedMessage = "requestedMessage"
	signChargePoint       = "SignChargePointCertificate"
	blockCertificate      = "CERTIFICATE"
	serialNumber          = "SN-0001"
	organization          = "EVCore"
)

// stationArgs are the arguments of a step about the station of the tests.
func stationArgs() map[string]any {
	return map[string]any{"station": stationHandle, "timeout": defaultTimeout}
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

// certify returns a certificate for key, in DER form, that is valid from the
// time of the tests for one hour.
func certify(t *testing.T, subject pkix.Name, key crypto.PublicKey, start time.Time) []byte {
	t.Helper()

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: subject, NotBefore: start, NotAfter: start.Add(time.Hour),
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, key, newKey(t))
	if err != nil {
		t.Fatal(err)
	}

	return der
}

func pemCertificate(der []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: blockCertificate, Bytes: der}))
}

func stationSubject() pkix.Name {
	return pkix.Name{CommonName: serialNumber, Organization: []string{organization}}
}

// renewalState returns a state whose station has a client certificate.
func renewalState(t *testing.T, station *mock.Station) *mock.State {
	t.Helper()

	state := newState(t, station)
	key := newKey(t)

	leaf, err := x509.ParseCertificate(certify(t, stationSubject(), key.Public(), state.Now()))
	if err != nil {
		t.Fatal(err)
	}

	state.SetSecurity(api.Security{StationCertificate: &tls.Certificate{
		Certificate: [][]byte{leaf.Raw}, PrivateKey: key, Leaf: leaf,
	}})

	return state
}

// signRequest runs the step that sends SignCertificate and returns the
// Certificate Signing Request on the wire.
func signRequest(t *testing.T, state *mock.State, station *mock.Station) *x509.CertificateRequest {
	t.Helper()

	if err := runKeyword(t, state, patternSendSignCertificate, stationArgs()); err != nil {
		t.Fatalf("sendSignCertificate: %v", err)
	}

	csr := valueAs[string](t, requireSentCallPayload(t, station, "sendSignCertificate", actionSignCertificate)["csr"])

	block, rest := pem.Decode([]byte(csr))
	if block == nil || block.Type != "CERTIFICATE REQUEST" || len(rest) != 0 {
		t.Fatalf("csr: want one PEM request, got %q", csr)
	}

	request, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	return request
}

// receiveSigned queues CertificateSigned with chain and runs the step that
// waits for it.
func receiveSigned(t *testing.T, state *mock.State, station *mock.Station, chain string) error {
	t.Helper()

	station.QueueFrame([]any{
		msgTypeCall, csmsUniqueID, actionCertificateSigned, map[string]any{"certificateChain": chain},
	})

	return runKeyword(t, state, patternCSMSSendSigned, stationArgs())
}

func Test_extendedTrigger(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		payload map[string]any
		wantErr bool
	}{
		"asked":         {map[string]any{fieldRequestedMessage: signChargePoint}, false},
		"other message": {map[string]any{fieldRequestedMessage: actionHeartbeat}, true},
		"with a connector": {
			map[string]any{fieldRequestedMessage: signChargePoint, "connectorId": connectorIDOne}, true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionExtendedTrigger, tc.payload})

			args := stationArgs()
			args[fieldRequestedMessage] = signChargePoint

			err := runKeyword(t, newState(t, station), patternCSMSSendExtendedTrigger, args)
			if (err != nil) != tc.wantErr {
				t.Errorf("want error %t, got %v", tc.wantErr, err)
			}
		})
	}
}

func Test_extendedTrigger_answer(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	station.QueueFrame([]any{
		msgTypeCall, csmsUniqueID, actionExtendedTrigger, map[string]any{fieldRequestedMessage: signChargePoint},
	})

	args := stationArgs()
	args[fieldRequestedMessage] = signChargePoint

	if err := runKeyword(t, state, patternCSMSSendExtendedTrigger, args); err != nil {
		t.Fatal(err)
	}

	args["status"] = "Later"
	if err := runKeyword(t, state, patternStationRespondsExtendedTrigger, args); err == nil {
		t.Error("want error for a status outside the enumeration, got nil")
	}

	args["status"] = statusAccepted
	if err := runKeyword(t, state, patternStationRespondsExtendedTrigger, args); err != nil {
		t.Fatal(err)
	}

	if got := requireSentCallResultPayload(t, station, "answer")["status"]; got != statusAccepted {
		t.Errorf("status: want %q, got %v", statusAccepted, got)
	}
}

// The request names the station and is signed with its new key.
func Test_signCertificate_request(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := renewalState(t, station)
	request := signRequest(t, state, station)

	if err := request.CheckSignature(); err != nil {
		t.Errorf("signature: %v", err)
	}

	if request.Subject.String() != stationSubject().String() {
		t.Errorf("subject: want %s, got %s", stationSubject(), request.Subject)
	}

	current, err := state.Security().Certificate()
	if err != nil {
		t.Fatal(err)
	}

	if key := valueAs[*ecdsa.PublicKey](t, request.PublicKey); key.Equal(current.Leaf.PublicKey) {
		t.Error("want a new key pair, got the current one")
	}
}

func Test_signCertificate_answer(t *testing.T) {
	t.Parallel()

	for status, wantErr := range map[string]bool{statusAccepted: false, statusRejected: true} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := renewalState(t, station)
			signRequest(t, state, station)
			station.QueueFrame([]any{
				msgTypeCallResult, station.SentFrames()[0][uniqueIDIndex],
				map[string]any{"status": status},
			})

			args := stationArgs()
			args["status"] = statusAccepted

			if err := runKeyword(t, state, patternCSMSRespondsSign, args); (err != nil) != wantErr {
				t.Errorf("want error %t, got %v", wantErr, err)
			}
		})
	}
}

// Steps whose earlier step is missing fail with an error that names it.
func Test_renewal_order(t *testing.T) {
	t.Parallel()

	for _, pattern := range []string{patternCSMSRespondsSign, patternCSMSSendSigned, patternSwitchCertificate} {
		args := stationArgs()
		args["status"] = statusAccepted

		station := mock.NewMockStation()
		queueCall(t, station, "CertificateSigned", `{"certificateChain":"pem"}`)

		if err := runKeyword(t, renewalState(t, station), pattern, args); err == nil {
			t.Errorf("%s: want error, got nil", pattern)
		}
	}

	err := runKeyword(t, newState(t, mock.NewMockStation()), patternSendSignCertificate, stationArgs())
	if !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("without a certificate: want ErrNotSupported, got %v", err)
	}
}

func Test_certificateSigned_accepted(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := renewalState(t, station)
	request := signRequest(t, state, station)

	// The CSMS may add the certificates of its CAs after the first one.
	chain := pemCertificate(certify(t, stationSubject(), request.PublicKey, state.Now())) +
		pemCertificate(certify(t, pkix.Name{CommonName: "CA"}, newKey(t).Public(), state.Now()))

	if err := receiveSigned(t, state, station, chain); err != nil {
		t.Fatalf("csmsSendsCertificateSigned: %v", err)
	}

	args := stationArgs()

	args["status"] = "Later"
	if err := runKeyword(t, state, patternStationRespondsSigned, args); err == nil {
		t.Error("want error for a status outside the enumeration, got nil")
	}

	args["status"] = statusAccepted
	if err := runKeyword(t, state, patternStationRespondsSigned, args); err != nil {
		t.Fatalf("stationRespondsToCertificateSigned: %v", err)
	}

	if err := runKeyword(t, state, patternSwitchCertificate, args); err != nil {
		t.Errorf("stationSwitchesCertificate: %v", err)
	}
}

func Test_certificateSigned_refused(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		chain func(t *testing.T, key crypto.PublicKey, now time.Time) string
		want  string
	}{
		"no PEM": {func(*testing.T, crypto.PublicKey, time.Time) string { return "certificate" }, "PEM form"},
		"no certificate": {func(*testing.T, crypto.PublicKey, time.Time) string {
			return pemCertificate([]byte("certificate"))
		}, "PEM form"},
		"other key": {func(t *testing.T, _ crypto.PublicKey, now time.Time) string {
			t.Helper()

			return pemCertificate(certify(t, stationSubject(), newKey(t).Public(), now))
		}, "public key"},
		"other serial number": {func(t *testing.T, key crypto.PublicKey, now time.Time) string {
			t.Helper()

			return pemCertificate(certify(
				t, pkix.Name{CommonName: "SN-0002", Organization: []string{organization}}, key, now,
			))
		}, "commonName"},
		"no owner": {func(t *testing.T, key crypto.PublicKey, now time.Time) string {
			t.Helper()

			return pemCertificate(certify(t, pkix.Name{CommonName: serialNumber}, key, now))
		}, "organizationName"},
		"not valid yet": {func(t *testing.T, key crypto.PublicKey, now time.Time) string {
			t.Helper()

			return pemCertificate(certify(t, stationSubject(), key, now.Add(time.Minute)))
		}, "valid now"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := renewalState(t, station)
			request := signRequest(t, state, station)

			err := receiveSigned(t, state, station, tc.chain(t, request.PublicKey, state.Now()))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error about %q, got %v", tc.want, err)
			}
		})
	}
}
