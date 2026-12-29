// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	driverCard   = `{"idToken":"A1","type":"Central"}`
	testTariff   = `{"tariffId":"t","currency":"EUR"}`
	testVariable = `"component":{"name":"OCPPCommCtrlr"},"variable":{"name":"HeartbeatInterval"}`
	testHash     = `{"hashAlgorithm":"SHA256","issuerNameHash":"a","issuerKeyHash":"b","serialNumber":"1"}`
	testSchedule = `{"id":1,"chargingRateUnit":"A","chargingSchedulePeriod":[{"startPeriod":0,"limit":6}]}`
	testProfile  = `{"id":1,"stackLevel":0,"chargingProfilePurpose":"TxDefaultProfile",` +
		`"chargingProfileKind":"Relative","chargingSchedule":[` + testSchedule + `]}`
	rejected = `{"status":"Rejected"}`
)

// unexpectedCall is a CALL that no step expects, and the answer of the station.
type unexpectedCall struct{ action, request, answer string }

// unexpectedCalls returns every CALL that a CSMS can send to a station of OCPP
// 2.0.1 and 2.1.
func unexpectedCalls() []unexpectedCall {
	return []unexpectedCall{
		{"CancelReservation", `{"reservationId":1}`, rejected},
		{"CertificateSigned", `{"certificateChain":"pem"}`, rejected},
		{"ChangeAvailability", `{"operationalStatus":"Inoperative"}`, rejected},
		{"ClearCache", `{}`, rejected},
		{"ClearChargingProfile", `{"chargingProfileId":1}`, `{"status":"Unknown"}`},
		{"ClearDisplayMessage", `{"id":1}`, `{"status":"Unknown"}`},
		{
			"ClearVariableMonitoring", `{"id":[1,2]}`,
			`{"clearMonitoringResult":[{"id":1,"status":"NotFound"},{"id":2,"status":"NotFound"}]}`,
		},
		{"CostUpdated", `{"totalCost":1.5,"transactionId":"tx"}`, `{}`},
		{"CustomerInformation", `{"requestId":1,"report":true,"clear":false,"customerIdentifier":"c"}`, rejected},
		{"DataTransfer", `{"vendorId":"v"}`, `{"status":"UnknownVendorId"}`},
		{"DeleteCertificate", `{"certificateHashData":` + testHash + `}`, `{"status":"NotFound"}`},
		{"GetBaseReport", `{"requestId":1,"reportBase":"FullInventory"}`, rejected},
		{"GetChargingProfiles", `{"requestId":1,"chargingProfile":{"stackLevel":0}}`, `{"status":"NoProfiles"}`},
		{"GetCompositeSchedule", `{"duration":60,"evseId":1}`, rejected},
		{"GetDisplayMessages", `{"requestId":1}`, `{"status":"Unknown"}`},
		{"GetInstalledCertificateIds", `{}`, `{"status":"NotFound"}`},
		{"GetLocalListVersion", `{}`, `{"versionNumber":0}`},
		{"GetLog", `{"logType":"SecurityLog","requestId":1,"log":{"remoteLocation":"https://example.com"}}`, rejected},
		{"GetMonitoringReport", `{"requestId":1}`, `{"status":"EmptyResultSet"}`},
		{"GetReport", `{"requestId":1}`, `{"status":"EmptyResultSet"}`},
		{"GetTransactionStatus", `{}`, `{"messagesInQueue":false}`},
		{
			"GetVariables",
			`{"getVariableData":[{"attributeType":"Target",` + testVariable + `},{` + testVariable + `}]}`,
			`{"getVariableResult":[` +
				`{"attributeStatus":"UnknownVariable","attributeType":"Target",` + testVariable + `},` +
				`{"attributeStatus":"UnknownVariable",` + testVariable + `}]}`,
		},
		{"InstallCertificate", `{"certificateType":"CSMSRootCertificate","certificate":"pem"}`, rejected},
		{"PublishFirmware", `{"location":"https://example.com","checksum":"c","requestId":1}`, rejected},
		{"RequestStartTransaction", `{"remoteStartId":1,"idToken":` + driverCard + `}`, rejected},
		{"RequestStopTransaction", `{"transactionId":"tx"}`, rejected},
		{"ReserveNow", `{"id":1,"expiryDateTime":"2026-01-02T04:00:00Z","idToken":` + driverCard + `}`, rejected},
		{"Reset", `{"type":"Immediate"}`, rejected},
		{"SendLocalList", `{"versionNumber":1,"updateType":"Full"}`, `{"status":"Failed"}`},
		{"SetChargingProfile", `{"evseId":1,"chargingProfile":` + testProfile + `}`, rejected},
		{
			"SetDisplayMessage",
			`{"message":{"id":1,"priority":"NormalCycle","message":{"format":"UTF8","content":"hi"}}}`, rejected,
		},
		{"SetMonitoringBase", `{"monitoringBase":"All"}`, rejected},
		{"SetMonitoringLevel", `{"severity":5}`, rejected},
		{
			"SetNetworkProfile",
			`{"configurationSlot":1,"connectionData":{"ocppVersion":"OCPP20","ocppTransport":"JSON",` +
				`"ocppCsmsUrl":"wss://example.com","messageTimeout":30,"securityProfile":2,"ocppInterface":"Wired0"}}`,
			rejected,
		},
		{
			"SetVariableMonitoring",
			`{"setMonitoringData":[{"value":1,"type":"Delta","severity":5,` + testVariable + `}]}`,
			`{"setMonitoringResult":[{"severity":5,"status":"Rejected","type":"Delta",` + testVariable + `}]}`,
		},
		{
			"SetVariables", `{"setVariableData":[{"attributeValue":"60",` + testVariable + `}]}`,
			`{"setVariableResult":[{"attributeStatus":"Rejected",` + testVariable + `}]}`,
		},
		{"TriggerMessage", `{"requestedMessage":"Heartbeat"}`, rejected},
		{"UnlockConnector", `{"evseId":1,"connectorId":1}`, `{"status":"UnknownConnector"}`},
		{"UnpublishFirmware", `{"checksum":"c"}`, `{"status":"NoFirmware"}`},
		{
			"UpdateFirmware",
			`{"requestId":1,"firmware":{"location":"https://example.com","retrieveDateTime":"2026-01-02T04:00:00Z"}}`,
			rejected,
		},
	}
}

// unexpectedCalls21 returns the CALLs that only OCPP 2.1 has.
func unexpectedCalls21() []unexpectedCall {
	return []unexpectedCall{
		{"AFRRSignal", `{"timestamp":"2026-01-02T04:00:00Z","signal":1}`, rejected},
		{"AdjustPeriodicEventStream", `{"id":1,"params":{"interval":5}}`, rejected},
		{"ChangeTransactionTariff", `{"transactionId":"tx","tariff":` + testTariff + `}`, rejected},
		{"ClearDERControl", `{"isDefault":true}`, `{"status":"NotFound"}`},
		{"ClearTariffs", `{}`, `{"clearTariffsResult":[{"status":"NoTariff"}]}`},
		{"GetDERControl", `{"requestId":1}`, `{"status":"NotFound"}`},
		{"GetPeriodicEventStream", `{}`, `{}`},
		{"GetTariffs", `{"evseId":0}`, `{"status":"NoTariff"}`},
		{"NotifyAllowedEnergyTransfer", `{"transactionId":"tx","allowedEnergyTransfer":["DC"]}`, rejected},
		{"NotifyWebPaymentStarted", `{"evseId":1,"timeout":60}`, `{}`},
		{"RequestBatterySwap", `{"requestId":1,"idToken":` + driverCard + `}`, rejected},
		{
			"SetDERControl",
			`{"isDefault":true,"controlId":"c","controlType":"Gradients",` +
				`"gradient":{"priority":1,"gradient":1,"softGradient":1}}`, rejected,
		},
		{"SetDefaultTariff", `{"evseId":0,"tariff":` + testTariff + `}`, rejected},
		{"UpdateDynamicSchedule", `{"chargingProfileId":1,"scheduleUpdate":{"limit":6}}`, rejected},
		{"UsePriorityCharging", `{"transactionId":"tx","activate":true}`, `{"status":"NoProfile"}`},
	}
}

// The station answers every CALL that a CSMS can send with a valid response, and
// the step still gets the CALL that it waits for.
func Test_unexpectedCall_answered(t *testing.T) {
	t.Parallel()

	for _, version := range []api.OCPPVersion{api.OCPP201, api.OCPP21} {
		calls := unexpectedCalls()
		if version == api.OCPP21 {
			calls = append(calls, unexpectedCalls21()...)
		}

		for _, call := range calls {
			t.Run(version.String()+"/"+call.action, func(t *testing.T) {
				t.Parallel()

				s := newScript()
				s.version = version
				s.csms(t, `[2,"c1","`+call.action+`",`+call.request+`]`)

				expected, payload := "GetTransactionStatus", `{}`
				if call.action == expected {
					expected, payload = "Reset", `{"type":"OnIdle"}`
				}

				s.csms(t, `[2,"c2","`+expected+`",`+payload+`]`)
				s.pass(t, `the CSMS sends `+expected+` to station "CP01" within 1 second`)

				if got, want := s.sent(t), `[3,"c1",`+call.answer+`]`; !sameJSON(t, got, want) {
					t.Errorf("sent %s, want %s", got, want)
				}

				// This step refuses an answer that is not a valid response.
				s.pass(t, `station "CP01" is ready to answer `+call.action+` `+call.answer)
			})
		}
	}
}

// A CSMS also sets and reads variables for its own needs.
func Test_unexpectedCall_otherVariables(t *testing.T) {
	t.Parallel()

	const (
		wanted = `{"component":{"name":"AuthCtrlr"},"variable":{"name":"Enabled"}}`
		other  = `{"component":{"name":"OCPPCommCtrlr"},"variable":{"name":"HeartbeatInterval"}}`
		step   = `the CSMS sends GetVariables {"getVariableData": [` + wanted + `]} to station "CP01" within `
	)

	s := newScript()
	s.csms(t, `[2,"c1","GetVariables",{"getVariableData":[`+other+`]}]`)
	s.csms(t, `[2,"c2","GetVariables",{"getVariableData":[`+wanted+`]}]`)
	s.pass(t, step+`1 second`)

	if got := s.sent(t); !strings.Contains(got, `"c1"`) {
		t.Errorf("sent %s, want the answer to c1", got)
	}

	s.csms(t, `[2,"c3","GetVariables",{"getVariableData":[`+other+`]}]`)
	s.fail(t, step+`500 milliseconds`, "the CSMS sent only: GetVariables for other variables")
}

// A CALL that can be the expected one is checked, also when the story names the
// variable with an expectation, or closes the list with a marker.
func Test_unexpectedCall_otherVariables_expectations(t *testing.T) {
	t.Parallel()

	const (
		enabled = `{"component":{"name":"AuthCtrlr"},"variable":{"name":"Enabled"}`
		other   = `[2,"c1","GetVariables",{"getVariableData":[{"component":{"name":"OCPPCommCtrlr"},` +
			`"variable":{"name":"HeartbeatInterval"}}]}]`
		step = `the CSMS sends GetVariables {"getVariableData": [%s]} to station "CP01" within 500 milliseconds`
	)

	target := `,"attributeType":"Target"}`

	s := newScript()
	s.csms(t, `[2,"c1","GetVariables",{"getVariableData":[`+enabled+`}]}]`)
	s.fail(t, fmt.Sprintf(step, `{"component":{"name":"<any>"},"variable":{"name":"Enabled"}`+target),
		"the payload does not match")

	s = newScript()
	s.csms(t, other)
	s.fail(t, fmt.Sprintf(step, enabled+`},"<any>","<none>"`), "the payload does not match")

	for _, list := range []string{enabled + `},"<none>"`, `"<each>",` + enabled + `}`} {
		s := newScript()
		s.csms(t, other)
		s.csms(t, `[2,"c2","GetVariables",{"getVariableData":[`+enabled+`}]}]`)
		s.pass(t, fmt.Sprintf(step, list))
	}
}

// The same variable of another EVSE is another variable.
func Test_unexpectedCall_otherVariables_evse(t *testing.T) {
	t.Parallel()

	const (
		call = `[2,"%s","GetVariables",{"getVariableData":[{"component":{"name":"%s","evse":{"id":%s}},` +
			`"variable":{"name":"Power"}}]}]`
		step = `the CSMS sends GetVariables {"getVariableData": [{"component": {"name": "EVSE", ` +
			`"evse": %s}, "variable": {"name": "Power"}%s}]} to station "CP01" within 1 second`
	)

	for evse, other := range map[string]string{
		`{"id": 1}`:       fmt.Sprintf(call, "c1", "EVSE", "2"),
		`{"id": "<any>"}`: fmt.Sprintf(call, "c1", "Connector", "1"),
		`"<any>"`:         fmt.Sprintf(call, "c1", "Connector", "1"),
	} {
		s := newScript()
		s.csms(t, other)
		s.csms(t, fmt.Sprintf(call, "c2", "EVSE", "1"))
		s.pass(t, fmt.Sprintf(step, evse, ""))

		if got := s.sent(t); !strings.Contains(got, `"c1"`) {
			t.Errorf("%s: sent %s, want the answer to c1", evse, got)
		}
	}

	// 1.0 is the same EVSE as 1, so this is the expected CALL with a fault.
	s := newScript()
	s.csms(t, fmt.Sprintf(call, "c1", "EVSE", "1"))
	s.fail(t, fmt.Sprintf(step, `{"id": 1.0}`, `, "attributeType": "Target"`), "the payload does not match")
}

// When the expected CALL does not come, the step names the ones that came.
func Test_unexpectedCall_namedInError(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.csms(t, `[2,"c1","ClearCache",{}]`)
	s.csms(t, callLocalList)
	s.fail(t, `the CSMS sends Reset to station "CP01" within 500 milliseconds`,
		"deadline exceeded; the CSMS sent only: ClearCache, GetLocalListVersion")
}

// The station answers no CALL that breaks OCPP: one with a wrong payload, one
// that only a station sends, and one that OCPP does not have.
func Test_unexpectedCall_notAllowed(t *testing.T) {
	t.Parallel()

	for call, want := range map[string]string{
		`"SetVariables",{}`: "answer to SetVariables: the CSMS sent a message that is not valid",
		`"Heartbeat",{}`:    "only a station sends Heartbeat",
		`"Reboot",{}`:       "Reboot",
	} {
		s := newScript()
		s.csms(t, `[2,"c1",`+call+`]`)
		s.fail(t, expectReset, want)

		if sent := s.station.SentFrames(); len(sent) != 0 {
			t.Errorf("%s: sent %v, want nothing", call, sent)
		}
	}
}

func sameJSON(t *testing.T, texts ...string) bool {
	t.Helper()

	written := make([]string, len(texts))

	for index, text := range texts {
		var value any
		if err := json.Unmarshal([]byte(text), &value); err != nil {
			t.Fatalf("%s: %v", text, err)
		}

		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}

		written[index] = string(data)
	}

	return written[0] == written[1]
}
