// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"fmt"
	"path/filepath"
	"regexp"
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
	priority = `{"evseId":1,"chargingProfile":{"id":5109,"stackLevel":0,"chargingProfilePurpose":"PriorityCharging",` +
		`"chargingProfileKind":"Relative","chargingSchedule":[{"id":1,"chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":[{"startPeriod":0,"limit":32}]`
	allowed   = `{` + accepted + `,"certificateStatus":"Accepted","allowedEnergyTransfer":[`
	threshold = `{"setVariableData":[{"component":{"name":"OCPPCommCtrlr"},"variable":{"name":"OfflineThreshold"},` +
		`"attributeValue":"123"`
)

// removedToken returns a differential list with one id token, and more in its
// entry.
func removedToken(version int, more string) string {
	return fmt.Sprintf(`{"versionNumber":%d,"updateType":"Differential","localAuthorizationList":`+
		`[{"idToken":{"idToken":"04A1B2C3","type":"ISO14443"}%s}]}`, version, more)
}

// The actions of the messages below.
const (
	setProfile    = "SetChargingProfile"
	setDER        = "SetDERControl"
	clearMonitors = "ClearVariableMonitoring"
	transaction   = "TransactionEvent"
	sendList      = "SendLocalList"
	sendVariables = "SetVariables"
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
		"new profile with two schedules":      {"v201/evschedule_exceeding_renegotiated", `[K15.FR.13]`, setProfile, profileHead + `"Absolute","chargingSchedule":[` + watts + `,` + twoPeriods + `]}}`, ""},
		"one monitor, the last one first":     {"v201/variablemonitor_clear_split", `"<first>", "<none>"`, clearMonitors, `{"id":[72]}`, ""},
		"both monitors in one request":        {"v201/variablemonitor_clear_split", `"<first>", "<none>"`, clearMonitors, `{"id":[71,72]}`, "id"},
		"id token removed":                    {"v201/localauthlist_differential_removed", `[D01]`, sendList, removedToken(8, ``), ""},
		"id token kept":                       {"v201/localauthlist_differential_removed", `[D01]`, sendList, removedToken(8, `,`+accepted), "localAuthorizationList"},
		"id token kept, 2.1":                  {"v21/localauthlist_differential_removed_ocpp21", `[D01]`, sendList, removedToken(108, `,`+accepted), "localAuthorizationList"},
		"customer token kept":                 {"v201/customerinformation_clear_localauthlist", `[N10.FR.02]`, sendList, removedToken(5, `,`+accepted), "localAuthorizationList"},
		"customer token kept, 2.1":            {"v21/customerinformation_clear_localauthlist_ocpp21", `[N10.FR.02]`, sendList, removedToken(105, `,`+accepted), "localAuthorizationList"},
		"priority profile":                    {"v21/chargingprofile_priority_accepted", `[K01.FR.72, K01.FR.73]`, setProfile, priority + `}]}}`, ""},
		"priority profile with a duration":    {"v21/chargingprofile_priority_accepted", `[K01.FR.72, K01.FR.73]`, setProfile, priority + `,"duration":3600}]}}`, "duration"},
		"charging only, two periods":          {"v21/v2x_chargingonly_upgraded", `[Q02.FR.01, Q02.FR.02]`, setProfile, profileHead + `"Absolute","chargingSchedule":[` + watts + `,` + twoPeriods + `]}}`, ""},
		"charging only, then a setpoint": {
			"v21/v2x_chargingonly_upgraded", `[Q02.FR.01, Q02.FR.02]`, setProfile, profileHead + `"Absolute","chargingSchedule":[{"id":1,` +
				`"chargingRateUnit":"W","chargingSchedulePeriod":[{"startPeriod":0,"limit":3000},` +
				`{"startPeriod":60,"operationMode":"CentralSetpoint","setpoint":-5000}]}]}}`, "chargingSchedule",
		},
		"energy transfer of the account": {"v21/v2x_needs_notallowed", `[C07.FR.14, Q01.FR.01]`, "Authorize", allowed + `"AC_three_phase"]}`, ""},
		"more energy transfer":           {"v21/v2x_needs_notallowed", `[C07.FR.14, Q01.FR.01]`, "Authorize", allowed + `"AC_three_phase","AC_BPT"]}`, "allowedEnergyTransfer"},
		"balance once":                   {"v21/prepaid_balance_accepted", `[E01.FR.12, C17.FR.03]`, transaction, `{` + accepted + `}`, ""},
		"balance again":                  {"v21/prepaid_balance_accepted", `[E01.FR.12, C17.FR.03]`, transaction, `{` + accepted + `,"transactionLimit":{"maxCost":25}}`, "transactionLimit"},
		"cost of the CSMS":               {"v21/transactionlimit_cost_csms", `[I02.FR.01]`, "CostUpdated", `{"totalCost":0.42,"transactionId":"tx"}`, ""},
		"log request of the CSMS": {
			"v21/log_datacollector_uploaded", `[N01]`, "GetLog",
			`{"logType":"DataCollectorLog","requestId":17,"log":{"remoteLocation":"ftp://files.example.com/logs/"}}`, "",
		},
		"message of the CSMS": {
			"v21/displaymessage_language_notsupported", `[O01]`, "SetDisplayMessage",
			`{"message":{"id":17,"priority":"NormalCycle","message":{"format":"UTF8","language":"nl","content":"Welkom"}}}`, "",
		},
		"message of the CSMS, two languages": {
			"v21/displaymessage_languages_accepted", `[O01]`, "SetDisplayMessage",
			`{"message":{"id":17,"priority":"NormalCycle","message":{"format":"UTF8","language":"en","content":"Welcome"},` +
				`"messageExtra":[{"format":"UTF8","language":"nl","content":"Welkom"}]}}`, "",
		},
		"variable set":         {"v201/variables_set_single_accepted", `[B05]`, sendVariables, threshold + `}]}`, ""},
		"actual value set":     {"v201/variables_set_single_accepted", `[B05]`, sendVariables, threshold + `,"attributeType":"Actual"}]}`, ""},
		"maximum set":          {"v201/variables_set_single_accepted", `[B05]`, sendVariables, threshold + `,"attributeType":"MaxSet"}]}`, "setVariableData"},
		"reset of the station": {"v201/securityprofile_upgrade_accepted", `[B11]`, "Reset", `{"type":"OnIdle"}`, ""},
		"reset of one EVSE":    {"v201/securityprofile_upgrade_accepted", `[B11]`, "Reset", `{"type":"OnIdle","evseId":1}`, "evseId"},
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

// The CSMS has one profile with a stack level for a transaction (OCPP 2.1 Part 2,
// K01.FR.39), so the operator changes the one that the CSMS sent before (K02.FR.03).
func Test_stories_changeTheProfileOfTheCSMS(t *testing.T) {
	t.Parallel()

	const operator = "the operator asks the CSMS to send SetChargingProfile"

	for _, story := range []string{
		"v201/evneeds_renegotiated_again", "v201/evschedule_renegotiated_csms",
		"v21/evschedule_renegotiated_csms_iso20", "v21/v2x_centralsetpoint_accepted",
		"v21/v2x_idle_evsesleep", "v21/v2x_localfrequency_transaction",
	} {
		s := newScript21()
		s.setRunValue(t, "transaction", `"tx"`)

		changes := 0

		for _, step := range steps(parseStory(t, "../../../scenarios/"+story+".story")) {
			if changes == 0 && strings.HasPrefix(step.Text, "the CSMS sends SetChargingProfile") {
				s.csms(
					t,
					`[2,"c1","SetChargingProfile",`+strings.Replace(
						profileHead,
						`"id":7,"stackLevel":0`,
						`"id":2100000007,"stackLevel":3`,
						1,
					)+
						`"Absolute","chargingSchedule":[`+watts+`]}}]`,
				)
				s.pass(t, step.Text)

				continue
			}

			if !strings.HasPrefix(step.Text, operator) {
				continue
			}

			changes++

			s.pass(t, step.Text)

			calls := s.control.Calls()
			if payload := calls[len(calls)-1].Args[2]; !strings.Contains(payload, `"id":2100000007`) ||
				!strings.Contains(payload, `"stackLevel":3`) {
				t.Errorf("%s: the operator asks for %s, want the profile of the CSMS", story, payload)
			}
		}

		if changes == 0 {
			t.Errorf("%s: the operator changes no profile", story)
		}
	}
}

// A CSMS clears each monitor with a request of its own (N06.FR.04).
func Test_stories_clearEachMonitor(t *testing.T) {
	t.Parallel()

	const story = "v201/variablemonitor_clear_split"

	for second, want := range map[string]string{"72": "", "71": "id"} {
		s := newScript()
		s.csms(t, `[2,"c1","ClearVariableMonitoring",{"id":[71]}]`)
		s.pass(t, stepOf(t, story, `"<first>", "<none>"`))
		s.csms(t, `[2,"c2","ClearVariableMonitoring",{"id":[`+second+`]}]`)

		step := stepOf(t, story, `"<second!first>", "<none>"`)
		if want == "" {
			s.pass(t, step)
		} else {
			s.fail(t, step, want)
		}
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

// A CSMS may refuse a command with an id token that it does not know, so a story
// gives it each id token before the operator uses it.
func Test_stories_provisionTheirIDTokens(t *testing.T) {
	t.Parallel()

	const operator = "the operator asks the CSMS to send "

	token := regexp.MustCompile(`"idToken": "([^"<]+)", "type": "(?:ISO14443|Central|eMAID)"`)

	paths, err := filepath.Glob("../../../scenarios/v2*/*.story")
	if err != nil || len(paths) == 0 {
		t.Fatalf("stories = %v, %v", paths, err)
	}

	for _, path := range paths {
		var known strings.Builder

		for _, step := range steps(parseStory(t, path)) {
			if strings.HasPrefix(step.Text, "the operator has provisioned id token") {
				known.WriteString(step.Text)
			}

			if !strings.HasPrefix(step.Text, operator) {
				continue
			}

			for _, used := range token.FindAllStringSubmatch(step.Text, -1) {
				if !strings.Contains(known.String(), `id token "`+used[1]+`"`) {
					t.Errorf("%s:%d: nothing provisions the id token %s", path, step.Position.Line, used[1])
				}
			}
		}
	}
}

// A CSMS may close the connection after it rejected a station (Part 2, B03), so
// the station sends nothing after that answer.
func Test_stories_sendNothingAfterRejected(t *testing.T) {
	t.Parallel()

	rejected := false

	for _, step := range steps(parseStory(t, "../../../scenarios/v201/chargingstation_boot_messages_refused.story")) {
		if rejected && strings.HasPrefix(step.Text, `station "CP01" sends`) {
			t.Errorf("the station sends after the answer Rejected: %s", step.Text)
		}

		rejected = rejected || strings.HasPrefix(step.Text, `the CSMS answers {"status": "Rejected"}`)
	}

	if !rejected {
		t.Error("the CSMS never rejects the station")
	}
}

// A high maximum would forbid the CSMS every profile id of the other stories
// (OCPP 2.1 Part 2, K01.FR.80), so the story sets a low one at its end.
func Test_stories_leaveLowProfileIDs(t *testing.T) {
	t.Parallel()

	last := ""

	for _, step := range steps(parseStory(t, "../../../scenarios/v21/chargingprofile_externalconstraints_id.story")) {
		if strings.HasPrefix(step.Text, "the CSMS sends SetVariables") {
			last = step.Text
		}
	}

	if !strings.Contains(last, `"attributeValue": "10"`) {
		t.Errorf("the last maximum is in %s, want 10", last)
	}
}
