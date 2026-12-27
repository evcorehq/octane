// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/ocsp"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// setRunValue gives the story a value of the run.
func (s script) setRunValue(t *testing.T, name, value string) {
	t.Helper()

	s.state.SetRunValue(name, json.RawMessage(value))
	s.pass(t, `the run has the value "`+name+`"`)
}

// answer queues the CALLRESULT for the last CALL of the station.
func (s script) answer(t *testing.T, payload string) {
	t.Helper()

	var call []any
	if err := json.Unmarshal([]byte(s.sent(t)), &call); err != nil {
		t.Fatal(err)
	}

	s.csms(t, fmt.Sprintf(`[3,"%v",%s]`, call[1], payload))
}

// Each recorded request of an EV is an EXI message, and the same in each run.
func Test_evRequests(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"iso15118-2-installation-request",
		"iso15118-2-update-request",
		"iso15118-20-installation-request",
	} {
		s := newScript21()
		s.pass(t, `station "CP01" sends Get15118EVCertificate {"iso15118SchemaVersion": "urn:x",`+
			` "action": "Install", "exiRequest": "<`+name+`>"}`)

		sent := s.sent(t)

		_, rest, _ := strings.Cut(sent, `"exiRequest":"`)
		text, _, _ := strings.Cut(rest, `"`)

		message, err := base64.StdEncoding.DecodeString(text)
		if err != nil || len(message) < 100 || message[0] != 0x80 {
			t.Errorf("%s: %d bytes, %v: %s", name, len(message), err, sent)
		}
	}
}

func Test_exiMessage(t *testing.T) {
	t.Parallel()

	for response, want := range map[string]string{
		"gJgCAQ==": "",
		"gA==":     "does not start with",
		"PHhtbD4=": "does not start with",
		"":         "does not start with",
		"no EXI":   "illegal base64",
	} {
		s := newScript21()
		s.pass(t, `station "CP01" sends Get15118EVCertificate {"iso15118SchemaVersion": "urn:x",`+
			` "action": "Install", "exiRequest": "gJgCAQ=="}`)
		s.answer(t, `{"status":"Accepted","exiResponse":"`+response+`"}`)

		text := `the CSMS answers {"exiResponse": "<exi-message>"} within 1 second`
		if want == "" {
			s.pass(t, text)
		} else {
			s.fail(t, text, want)
		}
	}
}

// ocspResponse returns a response about the certificate with a serial number,
// in base64.
func ocspResponse(t *testing.T, serial int64) string {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	block, _ := pem.Decode([]byte(lifecycle.TestCertificate()))

	issuer, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	template := ocsp.Response{Status: ocsp.Good, SerialNumber: big.NewInt(serial)}

	response, err := ocsp.CreateResponse(issuer, issuer, template, key)
	if err != nil {
		t.Fatal(err)
	}

	return base64.StdEncoding.EncodeToString(response)
}

const asksStatus = `station "CP01" sends GetCertificateStatus {"ocspRequestData": "<ca>"}`

func Test_ocspResponse(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ result, want string }{
		"the certificate":     {ocspResponse(t, 0x1), ""},
		"another certificate": {ocspResponse(t, 0x2), "about another certificate: serial number 2"},
		"an error response": {
			base64.StdEncoding.EncodeToString(ocsp.UnauthorizedErrorResponse), "unauthorized",
		},
		"no DER":    {"AAAA", "no successful OCSP response"},
		"no base64": {"-----", "illegal base64"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := newScript21()
			s.setRunValue(t, "ca", hashData)
			s.pass(t, asksStatus)
			s.answer(t, `{"status":"Accepted","ocspResult":"`+test.result+`"}`)

			text := `the CSMS answers {"ocspResult": "<ocsp-response:ca>"} within 1 second`
			if test.want == "" {
				s.pass(t, text)
			} else {
				s.fail(t, text, test.want)
			}
		})
	}
}

// Without the hash data nobody can say what the response is about.
func Test_ocspResponse_noHashData(t *testing.T) {
	t.Parallel()

	s := newScript21()
	s.pass(t, strings.Replace(asksStatus, `"<ca>"`, hashData, 1))
	s.answer(t, `{"status":"Accepted","ocspResult":"`+ocspResponse(t, 1)+`"}`)
	s.fail(t, `the CSMS answers {"ocspResult": "<ocsp-response:ca>"} within 1 second`, "no OCSPRequestDataType")
}

// The step reads the list of the responder. The case of a serial number and
// leading zeroes do not matter.
func Test_csmsAskedResponder(t *testing.T) {
	t.Parallel()

	const asked = `the CSMS has asked the OCSP responder of "<location>" about "<certificates>"`

	for name, test := range map[string]struct {
		status           int
		list, want, data string
	}{
		"asked": {
			http.StatusOK, `[{"serialNumber": "00ab"}, {"serialNumber": "1"}, {"serialNumber": "2"}]`, "",
			`[{"serialNumber": "AB"}, {"serialNumber": "1"}]`,
		},
		"one missing": {
			http.StatusOK, `[{"serialNumber": "1"}]`, "did not ask the OCSP responder about the certificate with serial number ab",
			`[{"serialNumber": "1"}, {"serialNumber": "AB"}]`,
		},
		"never asked":  {http.StatusOK, `[]`, "serial number 1; it asked about 0 others", hashData},
		"no list":      {http.StatusOK, `{}`, "read the list", hashData},
		"no requests":  {http.StatusOK, `[1]`, "no OCSPRequestDataType", hashData},
		"other status": {http.StatusNotFound, `[]`, "404, want 200", hashData},
		"no hash data": {http.StatusOK, `[]`, "no OCSPRequestDataType", `"text"`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(test.status)
				_, _ = writer.Write([]byte(test.list))
			}))
			t.Cleanup(server.Close)

			s := newScript21()
			withLocation(t, s, server.URL)
			s.setRunValue(t, "certificates", test.data)

			if test.want == "" {
				s.pass(t, asked)
			} else {
				s.fail(t, asked, test.want)
			}
		})
	}

	s := newScript21()
	s.setRunValue(t, "certificates", hashData)
	s.fail(t, asked, "http or https")
	withLocation(t, s, "http://127.0.0.1:1/")
	s.fail(t, asked, "send the request")

	if err := s.step(t, asked); !errors.Is(err, api.ErrSetup) {
		t.Errorf("error %v, want ErrSetup: the list comes from the lab", err)
	}

	s.fail(t, `the CSMS has asked the OCSP responder of "<location>" about "<any>"`, "only an expected payload")
}
