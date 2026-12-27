// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"strings"
	"testing"
)

const callGetVariables = `[2,"c1","GetVariables",{"getVariableData":[` +
	`{"component":{"name":"OCPPCommCtrlr"},"variable":{"name":"HeartbeatInterval"}},` +
	`{"component":{"name":"AuthCtrlr"},"variable":{"name":"Enabled"},"attributeType":"Target"}]}]`

// An expected payload names only what matters. The elements of a list match in
// any order.
func Test_expectedPayload(t *testing.T) {
	t.Parallel()

	const auth, comm = `{"component": {"name": "AuthCtrlr"}}`, `{"component": {"name": "OCPPCommCtrlr"}}`

	for payload, want := range map[string]string{
		`{"getVariableData": [` + auth + `]}`:                                            "",
		`{"getVariableData": [` + auth + `, ` + comm + `]}`:                              "",
		`{"getVariableData": "<any>", "customData": "<none>"}`:                           "",
		`{"getVariableData": [{"attributeType": "<Actual|Target>"}]}`:                    "",
		`{"getVariableData": [{"variable": {"name": "Enabled", "instance": "<none>"}}]}`: "",
		`{"getVariableData": [` + auth + `, ` + auth + `]}`:                              "number 2 of the story",
		`{"getVariableData": "<none>"}`:                                                  "want no field",
		`{"getVariableData": {}}`:                                                        "want an object",
		`{"getVariableData": [{"attributeType": "<Actual|MinSet>"}]}`:                    "no element",
		`{"getVariableData": [[]]}`:                                                      "no element",
		`{"getVariableData": true}`:                                                      "want true",
		`{"getVariableData": 1}`:                                                         "want 1",
	} {
		s := newScript()
		s.csms(t, callGetVariables)

		text := `the CSMS sends GetVariables ` + payload + ` to station "CP01" within 1 second`
		if want == "" {
			s.pass(t, text)
		} else {
			s.fail(t, text, want)
		}
	}
}

// Numbers are equal when their values are.
func Test_expectedPayload_numbers(t *testing.T) {
	t.Parallel()

	for payload, want := range map[string]string{
		`{"totalCost": 1.50}`: "",
		`{"totalCost": 1.6}`:  "totalCost is 1.5, want 1.6",
	} {
		s := newScript()
		s.csms(t, `[2,"c1","CostUpdated",{"totalCost":1.5,"transactionId":"T1"}]`)

		text := `the CSMS sends CostUpdated ` + payload + ` to station "CP01" within 1 second`
		if want == "" {
			s.pass(t, text)
		} else {
			s.fail(t, text, want)
		}
	}
}

// A story keeps the values it names: identifiers of the station, and values
// that the CSMS sent.
func Test_keptValues(t *testing.T) {
	t.Parallel()

	const event = `station "CP01" sends TransactionEvent {"eventType": "Started", "timestamp": "<now>",
		"triggerReason": "CablePluggedIn", "seqNo": 0, "transactionInfo": {"transactionId": "<tx>"}}`

	s := newScript()
	s.pass(t, event)

	first := s.sent(t)
	if !strings.Contains(first, `"transactionId":"tx-`) {
		t.Fatalf("sent %s, want a new transactionId", first)
	}

	s.pass(t, event)

	if second := s.sent(t); strings.ReplaceAll(second, "-hegozy2b7k-2", "-hegozy2b7k-1") != first {
		t.Errorf("sent %s, want the transactionId of %s", second, first)
	}

	s.csms(t, `[2,"c1","GetBaseReport",{"requestId":42,"reportBase":"FullInventory"}]`)
	s.csms(t, `[2,"c2","GetBaseReport",{"requestId":43,"reportBase":"FullInventory"}]`)
	s.pass(t,
		`the CSMS sends GetBaseReport {"requestId": "<report>"} to station "CP01" within 1 second`,
		`station "CP01" sends NotifyReport {"requestId": "<report>", "generatedAt": "<now+1m>", "seqNo": 0}`,
	)

	if got := s.sent(t); !strings.Contains(got, `"requestId":42`) {
		t.Errorf("sent %s, want requestId 42", got)
	}

	s.fail(t,
		`the CSMS sends GetBaseReport {"requestId": "<report>"} to station "CP01" within 1 second`,
		"requestId is 43, want 42",
	)
}

// A kept number is equal to one with the same value.
func Test_keptValues_numbers(t *testing.T) {
	t.Parallel()

	s := newScript()

	for _, cost := range []string{"1.50", "1.5", "2"} {
		s.csms(t, `[2,"`+cost+`","CostUpdated",{"totalCost":`+cost+`,"transactionId":"T1"}]`)
	}

	const expect = `the CSMS sends CostUpdated {"totalCost": "<cost>"} to station "CP01" within 1 second`

	s.pass(t, expect, expect)
	s.fail(t, expect, "totalCost is 2, want 1.5")
}

// An element of a list that does not match leaves no value behind.
func Test_keptValues_ofMatchingElement(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.csms(t, callGetVariables)
	s.pass(t,
		`the CSMS sends GetVariables {"getVariableData": [{"component": {"name": "<component>"},`+
			` "variable": {"name": "Enabled"}}]} to station "CP01" within 1 second`,
		`station "CP01" sends Authorize {"idToken": {"idToken": "<component>", "type": "Central"}}`,
	)

	if got := s.sent(t); !strings.Contains(got, `"idToken":"AuthCtrlr"`) {
		t.Errorf("sent %s, want the component of the matching element", got)
	}
}

// Only a time in the form of the documentation is one.
func Test_bracketNames(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, `station "CP01" sends Authorize {"idToken": {"idToken": "<nowhere>", "type": "Central"}}`)

	if got := s.sent(t); !strings.Contains(got, `"idToken":"nowhere-`) {
		t.Errorf("sent %s, want a new identifier", got)
	}

	s.pass(t, `station "CP01" sends Authorize {"idToken": {"idToken": "", "type": "NoAuthorization"}}`)
}
