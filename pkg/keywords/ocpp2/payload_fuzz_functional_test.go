// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// FuzzReadObject checks that a payload in a story is one JSON object and nothing
// more: a typing error in a story must not go unseen.
func FuzzReadObject(f *testing.F) {
	for _, seed := range []string{`{}`, `{"a": 1.50}`, `{"a":1}}`, `{}]`, `{} x`, `null`, `[]`, ``, `{"a":1e999}`} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var want map[string]json.RawMessage

		isObject := json.Unmarshal(data, &want) == nil && want != nil

		got, err := readObject(data)
		if (err == nil) != isObject {
			t.Fatalf("readObject(%q) = %v, %v; is it an object: %v", data, got, err, isObject)
		}

		if err != nil && (got != nil || !errors.Is(err, errInvalidPayload)) {
			t.Fatalf("readObject(%q) = %v, %v; want only an errInvalidPayload", data, got, err)
		}
	})
}

// FuzzMatchPayload compares any payload of a CSMS with any one of a story. It must
// end, and a payload without names in angle brackets matches itself.
func FuzzMatchPayload(f *testing.F) {
	for _, seed := range [][2]string{
		{`{"a":"<any>"}`, `{"a":1}`},
		{`{"a":["<x>","<none>"]}`, `{"a":[1]}`},
		{`{"a":{"b":"<A|B>"}}`, `{"a":{"b":"A"}}`},
		{`{"a":"<exi-message>","b":"<certificate>"}`, `{"a":"gA==","b":"-----BEGIN CERTIFICATE-----"}`},
		{`{"a":"<ocsp-response:h>"}`, `{"a":"MAMKAQE="}`},
		{`{"a":"<signed-certificate>"}`, `{"a":""}`},
		{`{"a":"<new-password>"}`, `{"a":"0123456789abcdef"}`},
		{`{"a":1.50}`, `{"a":1.5}`},
		{`{"a":1e999999999}`, `{"a":1e999999999}`},
		{`{"a":[null,true,[{}]]}`, `{"a":[[{}],true,null]}`},
		// A name that the story never kept is a fault of the story, not of the CSMS.
		{`{"a":"<two!one>"}`, `{"a":1}`},
	} {
		f.Add([]byte(seed[0]), []byte(seed[1]))
	}

	f.Fuzz(func(t *testing.T, story, csms []byte) {
		want, err := readObject(story)
		if err != nil {
			return
		}

		got, err := readObject(csms)
		if err != nil {
			return
		}

		err = match(mock.NewMockState(), "CP01", want, got)
		if err != nil && !errors.Is(err, errMismatch) && !errors.Is(err, errNotKept) {
			t.Fatalf("match error = %v, want an errMismatch or an errNotKept", err)
		}

		if err := match(mock.NewMockState(), "CP01", got, got); err != nil && !holdsName(got) {
			t.Fatalf("%s does not match itself: %v", csms, err)
		}
	})
}

// holdsName reports whether value holds a text in angle brackets.
func holdsName(value any) bool {
	switch value := value.(type) {
	case map[string]any:
		for _, field := range value {
			if holdsName(field) {
				return true
			}
		}
	case []any:
		for _, item := range value {
			if holdsName(item) {
				return true
			}
		}
	case string:
		_, ok := bracketed(value)

		return ok
	default:
	}

	return false
}

// FuzzHarmlessAnswer gives any request to the answer of a command that no step
// expects: it is a JSON object, or an error.
func FuzzHarmlessAnswer(f *testing.F) {
	f.Add("Reset", []byte(`{}`))
	f.Add("GetVariables", []byte(`{"getVariableData":[{"component":{"name":"a"}}]}`))
	f.Add("SetVariables", []byte(`{"setVariableData":[null]}`))
	f.Add("SetVariableMonitoring", []byte(`{"setMonitoringData":null}`))
	f.Add("ClearVariableMonitoring", []byte(`{"id":[1,"x"]}`))
	f.Add("Nothing", []byte(`[]`))

	f.Fuzz(func(t *testing.T, action string, request []byte) {
		answer, err := harmlessAnswer(action, request)
		if err != nil || answer == nil {
			return
		}

		if _, err := readObject(answer); err != nil {
			t.Fatalf("harmlessAnswer(%q, %q) = %s: %v", action, request, answer, err)
		}
	})
}

// FuzzEvidence checks texts of a CSMS that hold a certificate, an EXI message or
// an OCSP response. A refusal has the error of its kind.
func FuzzEvidence(f *testing.F) {
	f.Add("")
	f.Add("gJgC")
	f.Add("MAMKAQE=")
	f.Add("-----BEGIN CERTIFICATE-----\nMAA=\n-----END CERTIFICATE-----\n")

	f.Fuzz(func(t *testing.T, text string) {
		if certificate, err := parseCertificate(text); (certificate == nil) != errors.Is(err, errNoCertificate) {
			t.Fatalf("parseCertificate(%q) = %v, %v", text, certificate, err)
		}

		if err := checkEXI(text); err != nil && !errors.Is(err, errNotEXI) {
			t.Fatalf("checkEXI(%q) = %v", text, err)
		}

		hashData := map[string]any{fieldSerialNumber: "1f"}
		if err := checkOCSPResponse(text, hashData); err != nil &&
			!errors.Is(err, errNotOCSP) && !errors.Is(err, errOtherSubject) {
			t.Fatalf("checkOCSPResponse(%q) = %v", text, err)
		}

		if serials, err := serialNumbers(map[string]any{fieldSerialNumber: text}); err != nil &&
			(serials != nil || !errors.Is(err, errNotHashData)) {
			t.Fatalf("serialNumbers(%q) = %v, %v", text, serials, err)
		}
	})
}

// FuzzAsksOtherVariables compares the variables of any request with the ones of
// any story. A request never has other variables than itself, or than a story
// that takes any variable.
func FuzzAsksOtherVariables(f *testing.F) {
	const enabled = `{"component":{"name":"AuthCtrlr"},"variable":{"name":"Enabled"}}`

	for _, seed := range [][2]string{
		{`{"getVariableData":[` + enabled + `,"<none>"]}`, `{"getVariableData":[` + enabled + `]}`},
		{`{"setVariableData":["<each>",` + enabled + `]}`, `{"setVariableData":[{"component":{"name":"X"}}]}`},
		{`{"getVariableData":["<any>"]}`, `{"getVariableData":[{}]}`},
		{
			`{"getVariableData":[{"component":{"evse":{"id":1}}}]}`,
			`{"getVariableData":[{"component":{"evse":{"id":2}}}]}`,
		},
		{`{"getVariableData":[1,null,[]]}`, `{"getVariableData":"<any>"}`},
		{`{"getVariableData":[{"component":1}]}`, `{"getVariableData":[{"variable":{"name":2}}]}`},
	} {
		f.Add(seed[0], seed[1])
	}

	f.Fuzz(func(t *testing.T, story, csms string) {
		call := Frame{Payload: json.RawMessage(csms)}

		asksOtherVariables(api.NewArgs(map[string]any{"payload": story}), call)

		for _, same := range []string{csms, `{"getVariableData":["<any>"]}`} {
			if asksOtherVariables(api.NewArgs(map[string]any{"payload": same}), call) {
				t.Fatalf("%q asks for other variables than %q", csms, same)
			}
		}
	})
}
