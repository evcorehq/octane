// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// The parts of the messages below.
const (
	accepted    = `"idTokenInfo":{"status":"Accepted"}`
	profileHead = `{"evseId":1,"chargingProfile":{"id":7,"stackLevel":0,"chargingProfilePurpose":"TxProfile",` +
		`"transactionId":"tx","chargingProfileKind":`
	watts        = `{"id":1,"chargingRateUnit":"W","chargingSchedulePeriod":[{"startPeriod":0,"limit":3000}]}`
	twoPeriods   = `{"id":2,"chargingRateUnit":"W","chargingSchedulePeriod":[{"startPeriod":0,"limit":3000},{"startPeriod":60,"limit":2000}]}`
	droop        = `{"isDefault":true,"controlId":"freqdroop_1","controlType":"FreqDroop","freqDroop":{"priority":6,` + droopValues
	droopValues  = `"overFreq":50.5,"underFreq":49.5,"overDroop":0.05,"underDroop":0.05,"responseTime":10`
	enterService = `{"isDefault":true,"controlId":"enterservice_1","controlType":"EnterService","enterService":` +
		`{"priority":1,"highVoltage":250,"lowVoltage":210,"highFreq":50.5,"lowFreq":49.5}`
	resumed = `{"evseId":1,"chargingProfile":{"id":5141,"stackLevel":0,"chargingProfilePurpose":"TxProfile",` +
		`"chargingProfileKind":"Relative","transactionId":"tx","chargingSchedule":[{"id":1,"chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":[{"startPeriod":0,"limit":8}]}]}}`
	dynamic = `{"evseId":1,"chargingProfile":{"id":5114,"stackLevel":0,"chargingProfilePurpose":"TxDefaultProfile",` +
		`"chargingProfileKind":"Dynamic","dynUpdateInterval":30,"dynUpdateTime":"2026-01-02T03:04:05Z",` +
		`"chargingSchedule":[{"id":1,"chargingRateUnit":"A","chargingSchedulePeriod":[{"startPeriod":0,"limit":10}`
	tariff = `{` + accepted + `,"tariff":{"tariffId":"driver-1","currency":"EUR",` +
		`"energy":{"prices":[{"priceKwh":0.25}],"taxRates":[{"type":"VAT","tax":20}]},` +
		`"idleTime":{"prices":[{"priceMinute":0.1}],"taxRates":[{"type":"VAT","tax":20}]},` +
		`"fixedFee":{"prices":[{"priceFixed":0.5}],"taxRates":[{"type":"VAT","tax":20}]}`
)

// The actions of the messages below.
const (
	setProfile    = "SetChargingProfile"
	setDER        = "SetDERControl"
	clearMonitors = "ClearVariableMonitoring"
	transaction   = "TransactionEvent"
)

// A step of a shipped story passes with each message that OCPP allows, and fails
// with one that breaks the requirement in its brackets.
func Test_stories_verdicts(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		story, step string
		// action is the CALL of the CSMS, or the CALL that payload answers.
		action, payload string
		want            string
	}{
		"energy limit": {
			"v21/transactionlimit_energy_csms", `{"maxEnergy": 10000, "maxCost"`, transaction,
			`{` + accepted + `,"transactionLimit":{"maxEnergy":10000}}`, "",
		},
		"energy limit and another": {
			"v21/transactionlimit_energy_csms", `{"maxEnergy": 10000, "maxCost"`, transaction,
			`{` + accepted + `,"transactionLimit":{"maxEnergy":10000,"maxTime":60}}`, "maxTime",
		},
		"cost limit and a state of charge": {
			"v21/transactionlimit_cost_csms", `{"maxCost": 10, "maxEnergy"`, transaction,
			`{` + accepted + `,"totalCost":0,"transactionLimit":{"maxCost":10,"maxSoC":80}}`, "maxSoC",
		},
		"balance of a card and a time": {
			"v21/prepaid_balance_accepted", `{"maxCost": 25`, transaction,
			`{"idTokenInfo":{"status":"Accepted","cacheExpiryDateTime":"2026-01-02T03:04:05Z"},` +
				`"transactionLimit":{"maxCost":25,"maxTime":60}}`, "maxTime",
		},
		"default control":                {"v21/dercontrol_set_reported", `sends SetDERControl {"isDefault": true, "controlId": "freqdroop_1"`, setDER, droop + `}}`, ""},
		"default control with a time":    {"v21/dercontrol_set_reported", `sends SetDERControl {"isDefault": true, "controlId": "freqdroop_1"`, setDER, droop + `,"duration":900}}`, "duration"},
		"default control with a second":  {"v21/dercontrol_set_reported", `sends SetDERControl {"isDefault": true, "controlId": "enterservice_1"`, setDER, enterService + `,"gradient":{"priority":1,"gradient":1,"softGradient":1}}`, "gradient"},
		"enter service":                  {"v21/dercontrol_set_reported", `sends SetDERControl {"isDefault": true, "controlId": "enterservice_1"`, setDER, enterService + `}`, ""},
		"same profile after a resume":    {"v21/chargingprofile_resume_powerfailure", `[E17.FR.15]`, setProfile, resumed, ""},
		"another profile after a resume": {"v21/chargingprofile_resume_powerfailure", `[E17.FR.15]`, setProfile, strings.Replace(resumed, `"limit":8`, `"limit":32`, 1), "limit"},
		"dynamic profile":                {"v21/chargingprofile_dynamic_pulled", `"dynUpdateTime": "<any>"`, setProfile, dynamic + `]}]}}`, ""},
		"dynamic profile, two periods":   {"v21/chargingprofile_dynamic_pulled", `"dynUpdateTime": "<any>"`, setProfile, dynamic + `,{"startPeriod":60,"limit":10}]}]}}`, "chargingSchedulePeriod"},
		"dynamic profile, two schedules": {"v21/chargingprofile_dynamic_pulled", `"dynUpdateTime": "<any>"`, setProfile, dynamic + `]},` + watts + `]}}`, "chargingSchedule"},
		"tariff of a driver":             {"v21/tariff_driver_received", `"validFrom": "<none>"`, "Authorize", tariff + `}}`, ""},
		"tariff of a driver with a start": {
			"v21/tariff_driver_received", `"validFrom": "<none>"`, "Authorize", tariff + `,"validFrom":"2026-01-01T00:00:00Z"}}`, "validFrom",
		},
		"dynamic control mode, two periods":   {"v21/evneeds_dynamiccontrol_accepted", `[K19.FR.07]`, setProfile, profileHead + `"Absolute","chargingSchedule":[` + twoPeriods + `]}}`, ""},
		"dynamic control mode, two schedules": {"v21/evneeds_dynamiccontrol_accepted", `[K19.FR.07]`, setProfile, profileHead + `"Absolute","chargingSchedule":[` + watts + `,` + twoPeriods + `]}}`, "chargingSchedule"},
		"first profile without a setpoint":    {"v21/v2x_centralsetpoint_accepted", `[K18.FR.07]`, setProfile, profileHead + `"Absolute","chargingSchedule":[` + watts + `]}}`, ""},
		"new profile with two schedules":      {"v21/evschedule_exceeding_renegotiated", `[K15.FR.13]`, setProfile, profileHead + `"Absolute","chargingSchedule":[` + watts + `,` + twoPeriods + `]}}`, ""},
		"one monitor, the last one first":     {"v201/variablemonitor_clear_split", `"<first>", "<none>"`, clearMonitors, `{"id":[72]}`, ""},
		"both monitors in one request":        {"v201/variablemonitor_clear_split", `"<first>", "<none>"`, clearMonitors, `{"id":[71,72]}`, "id"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			step := stepOf(t, test.story, test.step)

			s := newScript21()
			if strings.HasPrefix(test.story, "v201") {
				s.version = api.OCPP201
			}

			if strings.Contains(step, `"<transaction>"`) {
				s.setRunValue(t, "transaction", `"tx"`)
			}

			s.sendForVerdict(t, test.action, test.payload)

			if test.want == "" {
				s.pass(t, step)
			} else {
				s.fail(t, step, test.want)
			}
		})
	}
}

// stepOf returns the text of the only step of a shipped story that has text and
// expects a message of the CSMS.
func stepOf(t *testing.T, story, text string) string {
	t.Helper()

	var found []string

	for _, step := range steps(parseStory(t, filepath.Join("../../../scenarios", story+".story"))) {
		if strings.HasPrefix(step.Text, "the CSMS ") &&
			strings.Contains(step.Text+" ["+strings.Join(step.Requirements, ", ")+"]", text) {
			found = append(found, step.Text)
		}
	}

	if len(found) != 1 {
		t.Fatalf("%s: %d steps have %s, want 1", story, len(found), text)
	}

	return found[0]
}

// sendForVerdict queues payload as a CALL of the CSMS, or as its answer to a CALL
// of the station.
func (s script) sendForVerdict(t *testing.T, action, payload string) {
	t.Helper()

	message := map[string]string{
		"Authorize": `station "CP01" sends Authorize {"idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}}`,
		transaction: `station "CP01" sends TransactionEvent {"eventType": "Started", "timestamp": "<now>",
			"triggerReason": "CablePluggedIn", "seqNo": 0, "transactionInfo": {"transactionId": "tx"}}`,
	}[action]
	if message == "" {
		s.csms(t, `[2,"c1","`+action+`",`+payload+`]`)

		return
	}

	s.pass(t, message)
	s.answer(t, payload)
}
