// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// JSON allows null in place of an empty payload (Part 4, section 4.1.5).
func Test_nullPayload(t *testing.T) {
	t.Parallel()

	for _, version := range []api.OCPPVersion{api.OCPP201, api.OCPP21} {
		s := newScript()
		s.version = version
		s.pass(t, `station "CP01" sends MeterValues {"evseId": 1, "meterValue": [`+
			`{"timestamp": "2026-01-02T03:04:05Z", "sampledValue": [{"value": 1}]}]}`)
		s.answer(t, `null`)
		s.pass(t, `the CSMS answers within 1 second`)

		s.csms(t, `[2,"c1","ClearCache",null]`)
		s.pass(t, `the CSMS sends ClearCache to station "CP01" within 1 second`)

		s.csms(t, `[2,"c2","Reset",null]`)
		s.fail(t, expectReset, "type")
	}
}

// An identifierString has no case (Part 2, section 2.1.4). Each other text has
// one.
func Test_match_identifiersWithoutCase(t *testing.T) {
	t.Parallel()

	const (
		start    = `{"remoteStartId": 1, "idToken": {"idToken": "%", "type": "ISO14443"}}`
		variable = `{"getVariableData": [{"component": {"name": "%", "instance": "Main"}, "variable": {"name": "Enabled"}}]}`
		remove   = `{"certificateHashData": {"hashAlgorithm": "SHA256", "issuerNameHash": "%",` +
			` "issuerKeyHash": "2f", "serialNumber": "3a"}}`
	)

	for _, test := range []struct{ action, payload, want, got, err string }{
		{"RequestStartTransaction", start, "04A1B2C3", "04a1b2c3", ""},
		{"RequestStartTransaction", start, "04A1B2C3", "04a1b2c4", "idToken.idToken"},
		{"GetVariables", variable, "AuthCtrlr", "authctrlr", ""},
		{"DeleteCertificate", remove, "1e5f", "1E5F", ""},
		{"SetVariables", `{"setVariableData": [{"attributeValue": "%",` +
			` "component": {"name": "A"}, "variable": {"name": "B"}}]}`, "Yes", "YES", "setVariableData"},
	} {
		s := newScript()
		s.csms(t, `[2,"c1","`+test.action+`",`+strings.ReplaceAll(test.payload, "%", test.got)+`]`)

		step := `the CSMS sends ` + test.action + ` ` + strings.ReplaceAll(test.payload, "%", test.want) +
			` to station "CP01" within 1 second`
		if test.err == "" {
			s.pass(t, step)
		} else {
			s.fail(t, step, test.err)
		}
	}
}

// A value that the story keeps has no case either, also inside an object.
func Test_match_keptIdentifiersWithoutCase(t *testing.T) {
	t.Parallel()

	const step = `the CSMS sends RequestStartTransaction {"idToken": "<token>"} to station "CP01" within 1 second`

	s := newScript()
	s.csms(t, `[2,"c1","RequestStartTransaction",{"remoteStartId":1,"idToken":{"idToken":"ab","type":"Central"}}]`)
	s.csms(t, `[2,"c2","RequestStartTransaction",{"remoteStartId":2,"idToken":{"idToken":"AB","type":"Central"}}]`)
	s.csms(t, `[2,"c3","RequestStartTransaction",{"remoteStartId":3,"idToken":{"idToken":"ab","type":"eMAID"}}]`)
	s.pass(t, step, `station "CP01" answers RequestStartTransaction {"status": "Accepted"}`, step)
	s.fail(t, step, "idToken is")
}

// An error shows no credential, also when it stands alone or when the story kept
// it (constitution principle X).
func Test_mismatch_hidesOneCredential(t *testing.T) {
	t.Parallel()

	const (
		profile = `{"configurationSlot":1,"connectionData":{"ocppInterface":"Wired0","ocppTransport":"JSON",` +
			`"messageTimeout":30,"ocppCsmsUrl":"wss://x","securityProfile":2,"basicAuthPassword":"%"}}`
		expect = `the CSMS sends SetNetworkProfile {"connectionData": {"basicAuthPassword": "<new-password>"}}` +
			` to station "CP01" within 1 second`
	)

	s := newScript21()
	s.csms(t, `[2,"c1","SetNetworkProfile",`+strings.Replace(profile, "%", "OperatorChosen_Secret1", 1)+`]`)
	s.csms(t, `[2,"c2","SetNetworkProfile",`+strings.Replace(profile, "%", "OperatorChosen_Secret2", 1)+`]`)
	s.pass(t, expect, `station "CP01" answers SetNetworkProfile {"status": "Accepted"}`)
	hides(t, s.step(t, expect), "OperatorChosen")

	s = newScript()
	s.csms(t, `[2,"c1","RequestStartTransaction",{"remoteStartId":1,"idToken":{"idToken":"SECRET1","type":"Central"}}]`)
	hides(t, s.step(t, `the CSMS sends RequestStartTransaction {"idToken": {"idToken": "04A1B2C3"}}`+
		` to station "CP01" within 1 second`), "SECRET")

	s = newScript()
	s.setRunValue(t, "token", `{"idToken": "SECRET2", "type": "Central"}`)
	s.csms(t, `[2,"c1","RequestStartTransaction",{"remoteStartId":1,"idToken":{"idToken":"SECRET1","type":"Central"}}]`)
	hides(t, s.step(t, `the CSMS sends RequestStartTransaction {"idToken": "<token>"}`+
		` to station "CP01" within 1 second`), "SECRET")
}

// hides checks that err is there and does not show secret.
func hides(t *testing.T, err error, secret string) {
	t.Helper()

	if err == nil || !strings.Contains(err.Error(), "does not match") || strings.Contains(err.Error(), secret) {
		t.Errorf("error %v, want a mismatch without %s", err, secret)
	}
}

// A CALL that a CSMS never sends breaks the rule about messages, and not the
// requirement of the step.
func Test_csmsSends_requirementOfAWrongCall(t *testing.T) {
	t.Parallel()

	for call, want := range map[string]string{
		`"Heartbeat",{}`:    "Part 4 section 4.1.7",
		`"Foo",{}`:          "Part 4 section 4.1.7",
		`"SetVariables",{}`: "Part 4 section 4.1.7",
	} {
		s := newScript()
		s.csms(t, `[2,"c1",`+call+`]`)

		if got := api.BrokenRequirements(s.step(t, expectReset)); !slices.Equal(got, []string{want}) {
			t.Errorf("%s: requirements %v, want %s", call, got, want)
		}
	}
}

// A station names the file that it uploads, and adds the name to a location that
// ends with a slash (OCPP 2.1 Part 2, N01.FR.19 and N01.FR.21).
func Test_stationUploads_namesTheFile(t *testing.T) {
	t.Parallel()

	const header = `form-data; name="uploadedfile"; filename="diagnostics.log"`

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, err := io.Copy(io.Discard, request.Body)
		if err != nil || request.Header.Get("Content-Disposition") != header ||
			request.URL.Path != "/logs/diagnostics.log" {
			writer.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	for _, location := range []string{"/logs/", "/logs/diagnostics.log"} {
		s := newScript21()
		withLocation(t, s, server.URL+location)
		s.pass(t, uploads+` and gets HTTP status "200"`)
	}
}

// The answer about a transaction says whether it is ongoing (E14.FR.01 to
// E14.FR.03).
func Test_unexpectedCall_transactionStatus(t *testing.T) {
	t.Parallel()

	const (
		event = `station "CP01" sends TransactionEvent {"eventType": "%", "timestamp": "<now>",` +
			` "triggerReason": "CablePluggedIn", "seqNo": 0, "transactionInfo": {"transactionId": "tx"}}`
		ask    = `[2,"q%","GetTransactionStatus",{"transactionId":"TX"}]`
		answer = `[3,"q%",{"messagesInQueue":false,"ongoingIndicator":`
	)

	s := newScript()

	for number, test := range []struct{ event, want string }{{"", "false"}, {"Started", "true"}, {"Ended", "false"}} {
		if test.event != "" {
			s.pass(t, strings.Replace(event, "%", test.event, 1))
		}

		id := strconv.Itoa(number)
		s.csms(t, strings.Replace(ask, "%", id, 1))
		s.csms(t, `[2,"r`+id+`","Reset",{"type":"OnIdle"}]`)
		s.pass(t, expectReset)

		want := strings.Replace(answer, "%", id, 1) + test.want + `}]`
		if got := s.sent(t); !sameJSON(t, got, want) {
			t.Errorf("sent %s, want %s", got, want)
		}
	}
}

// An error code that OCPP does not have, and a value that is no hash data, are
// mistakes of the story.
func Test_storyMistakes_inCodesAndHashData(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.csms(t, callReset)
	s.pass(t, expectReset)

	if err := s.step(t, `station "CP01" answers Reset with error "Foo"`); !errors.Is(err, api.ErrSetup) {
		t.Errorf("answer: error %v, want ErrSetup", err)
	}

	s = newScript()
	s.pass(t, sendHeartbeat)
	s.csms(t, `[4,"octane-heartbeat-hegozy2b7k-1","SecurityError","",{}]`)

	err := s.step(t, `the CSMS answers with error "SecurtyError" within 1 second`)
	if !errors.Is(err, api.ErrSetup) {
		t.Errorf("expected answer: error %v, want ErrSetup", err)
	}

	s = newScript()
	s.pass(t, `station "CP01" sends GetCertificateStatus {"ocspRequestData": {"hashAlgorithm": "SHA256",`+
		` "issuerNameHash": "1e", "issuerKeyHash": "2f", "serialNumber": "3a", "responderURL": "http://x"}}`)
	s.answer(t, `{"status":"Accepted","ocspResult":"AA=="}`)

	err = s.step(t, `the CSMS answers {"ocspResult": "<ocsp-response:nothing>"} within 1 second`)
	if !errors.Is(err, api.ErrSetup) {
		t.Errorf("hash data: error %v, want ErrSetup", err)
	}
}

// A CALLRESULTERROR has the id of the answer that the CSMS refuses, so the id is
// right (OCPP 2.1 Part 4, section 4.1.4).
func Test_csmsAnswers_aCallResultError(t *testing.T) {
	t.Parallel()

	s := newScript21()
	s.csms(t, callReset)
	s.pass(t, expectReset, `station "CP01" answers Reset {"status": "Accepted"}`, sendHeartbeat)
	s.csms(t, `[5,"c1","FormatViolation","no status",{}]`)

	err := s.step(t, `the CSMS answers within 1 second`)
	if err == nil || !strings.Contains(err.Error(), "FormatViolation: no status") {
		t.Errorf("error %v, want the error code", err)
	}

	if got := api.BrokenRequirements(err); len(got) != 0 {
		t.Errorf("requirements %v, want none", got)
	}
}

// The CSMS gives its current time (G02.FR.03 and the BootNotificationResponse). The
// clock of the test is at 03:04:05.
func Test_match_currentTime(t *testing.T) {
	t.Parallel()

	for currentTime, want := range map[string]string{
		"2026-01-02T03:00:00Z":      "",
		"2026-01-02T04:09:00+01:00": "",
		"2026-01-02T02:59:00Z":      "more than 5m0s",
		"2001-01-01T00:00:00Z":      "more than 5m0s",
	} {
		s := newScript()
		s.pass(t, sendHeartbeat)
		s.answer(t, `{"currentTime":"`+currentTime+`"}`)

		const step = `the CSMS answers {"currentTime": "<now>"} within 1 second`
		if want == "" {
			s.pass(t, step)
		} else {
			s.fail(t, step, want)
		}
	}
}
