// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	staysOnline  = `station "CP01" stays online for 20 milliseconds`
	askProfiles  = `[2,"q1","GetChargingProfiles",{"requestId":7,"chargingProfile":{"chargingLimitSource":["CSO"]}}]`
	noProfiles   = `[3,"q1",{"status":"NoProfiles"}]`
	hasProfiles  = `[3,"q1",{"status":"Accepted"}]`
	bootAccepted = `{"currentTime":"2026-01-02T03:04:05Z","interval":60,"status":"Accepted"}`
)

// txProfile returns a TxProfile of the transaction tx.
func txProfile(id, level int) string {
	return fmt.Sprintf(`{"chargingProfileKind":"Relative","chargingProfilePurpose":"TxProfile",`+
		`"chargingSchedule":[{"chargingRateUnit":"A","chargingSchedulePeriod":[{"limit":6,"startPeriod":0}],"id":1}],`+
		`"id":%d,"stackLevel":%d,"transactionId":"tx"}`, id, level)
}

// defaultProfile returns a TxDefaultProfile.
func defaultProfile(id int) string {
	text := strings.Replace(txProfile(id, 0), `"TxProfile"`, `"TxDefaultProfile"`, 1)

	return strings.Replace(text, `,"transactionId":"tx"`, "", 1)
}

// setProfileOn lets the station answer a SetChargingProfile with status.
func (s script) setProfileOn(t *testing.T, evse int, profile, status string) {
	t.Helper()

	s.csms(t, fmt.Sprintf(`[2,"s-%d-%d","SetChargingProfile",{"evseId":%d,"chargingProfile":%s}]`,
		evse, len(s.station.SentFrames()), evse, profile))
	s.pass(t,
		`the CSMS sends SetChargingProfile to station "CP01" within 1 second`,
		`station "CP01" answers SetChargingProfile {"status": "`+status+`"}`,
	)
}

// messageID returns the id of the message number count of the station.
func messageID(action string, count int) string {
	nowMicro := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC).UnixMicro()

	return fmt.Sprintf("octane-%s-%s-%d", action, strconv.FormatInt(nowMicro, 36), count)
}

func reportID(count int) string { return messageID("reportchargin", count) }

func report(count int, body string) string {
	return `[2,"` + reportID(count) + `","ReportChargingProfiles",{` + body + `,"requestId":7}]`
}

func reportOf(evse int, profiles ...string) string {
	return fmt.Sprintf(`"chargingLimitSource":"CSO","chargingProfile":[%s],"evseId":%d`,
		strings.Join(profiles, ","), evse)
}

// callsOf returns the number of CALLs that the station sent.
func callsOf(s script) int {
	count := 0

	for _, frame := range s.station.SentFrames() {
		if id, ok := frame[1].(string); ok && strings.HasPrefix(id, "octane-") {
			count++
		}
	}

	return count
}

// answered returns what the station sent after its first skip messages.
func answered(t *testing.T, s script, skip int) []string {
	t.Helper()

	return sentTexts(t, s)[skip:]
}

// A station that accepted charging profiles reports those that the CSMS asks for.
func Test_chargingProfiles_reported(t *testing.T) {
	t.Parallel()

	first, second, other := txProfile(1, 0), txProfile(2, 1), defaultProfile(3)

	for name, test := range map[string]struct {
		question string
		want     []string
	}{
		"all": {
			`{"chargingProfile":{"chargingLimitSource":["CSO"]},"requestId":7}`,
			[]string{
				hasProfiles,
				report(1, reportOf(1, first, second)),
				report(2, reportOf(2, other)),
			},
		},
		"of an EVSE": {
			`{"chargingProfile":{"chargingLimitSource":["CSO"]},"evseId":2,"requestId":7}`,
			[]string{hasProfiles, report(1, reportOf(2, other))},
		},
		"with an id": {
			`{"chargingProfile":{"chargingProfileId":[2,9]},"requestId":7}`,
			[]string{hasProfiles, report(1, reportOf(1, second))},
		},
		"of a purpose": {
			`{"chargingProfile":{"chargingProfilePurpose":"TxDefaultProfile"},"requestId":7}`,
			[]string{hasProfiles, report(1, reportOf(2, other))},
		},
		"of a stack level": {
			`{"chargingProfile":{"stackLevel":1},"requestId":7}`,
			[]string{hasProfiles, report(1, reportOf(1, second))},
		},
		"of another source": {
			`{"chargingProfile":{"chargingLimitSource":["EMS"]},"requestId":7}`,
			[]string{noProfiles},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := newScript()
			s.setProfileOn(t, 1, first, "Accepted")
			s.setProfileOn(t, 1, second, "Accepted")
			s.setProfileOn(t, 2, other, "Accepted")
			s.csms(t, `[2,"q1","GetChargingProfiles",`+test.question+`]`)

			for count := range len(test.want) - 1 {
				s.csms(t, `[3,"`+reportID(count+1)+`",{}]`)
			}

			s.pass(t, staysOnline)

			want := slices.Clone(test.want)
			if name == "all" {
				want[1] = strings.Replace(want[1], `"requestId":7`, `"requestId":7,"tbc":true`, 1)
			}

			if got := answered(t, s, 3); !slices.Equal(got, want) {
				t.Errorf("sent\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// The station has only the profiles that it accepted and that did not end.
func Test_chargingProfiles_ended(t *testing.T) {
	t.Parallel()

	clearing := func(request string) func(*testing.T, script) {
		return func(t *testing.T, s script) {
			t.Helper()
			s.csms(t, `[2,"clear","ClearChargingProfile",`+request+`]`)
			s.pass(t, `the CSMS sends ClearChargingProfile to station "CP01" within 1 second`,
				`station "CP01" answers ClearChargingProfile {"status": "Accepted"}`)
		}
	}
	boots := func(reason string) func(*testing.T, script) {
		return func(t *testing.T, s script) {
			t.Helper()
			s.pass(t, `station "CP01" sends BootNotification {"reason": "`+reason+
				`", "chargingStation": {"model": "M", "vendorName": "V"}}`)
			s.csms(t, `[3,"`+messageID("bootnotificat", 1)+`",`+bootAccepted+`]`)
			s.pass(t, `the CSMS answers within 1 second`)
		}
	}
	event := func(kind, transaction string) func(*testing.T, script) {
		return func(t *testing.T, s script) {
			t.Helper()
			s.pass(t, `station "CP01" sends TransactionEvent {"eventType": "`+kind+`", "timestamp": "<now>", `+
				`"triggerReason": "EVCommunicationLost", "seqNo": 6, "transactionInfo": {"transactionId": "`+transaction+`"}}`)
			s.csms(t, `[3,"`+messageID("transactionev", 1)+`",{}]`)
			s.pass(t, `the CSMS answers within 1 second`)
		}
	}

	for name, test := range map[string]struct {
		version api.OCPPVersion
		status  string
		then    func(*testing.T, script)
		kept    bool
	}{
		"rejected":                  {api.OCPP21, "Rejected", nil, false},
		"cleared by its id":         {api.OCPP21, "Accepted", clearing(`{"chargingProfileId":1}`), false},
		"another one cleared":       {api.OCPP21, "Accepted", clearing(`{"chargingProfileId":2}`), true},
		"cleared by a criterion":    {api.OCPP21, "Accepted", clearing(`{"chargingProfileCriteria":{"evseId":1}}`), false},
		"boot of OCPP 2.1":          {api.OCPP21, "Accepted", boots("PowerUp"), false},
		"no boot of OCPP 2.1":       {api.OCPP21, "Accepted", boots("Triggered"), true},
		"boot of OCPP 2.0.1":        {api.OCPP201, "Accepted", boots("PowerUp"), true},
		"transaction ended":         {api.OCPP201, "Accepted", event("Ended", "TX"), false},
		"transaction goes on":       {api.OCPP201, "Accepted", event("Updated", "tx"), true},
		"another transaction ended": {api.OCPP201, "Accepted", event("Ended", "tx2"), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := newScript()
			s.version = test.version
			s.setProfileOn(t, 1, txProfile(1, 0), test.status)

			if test.then != nil {
				test.then(t, s)
			}

			before := len(s.station.SentFrames())

			s.csms(t, askProfiles)

			if test.kept {
				s.csms(t, `[3,"`+reportID(1+callsOf(s))+`",{}]`)
			}

			want := noProfiles
			if test.kept {
				want = hasProfiles
			}

			s.pass(t, staysOnline)

			if got := answered(t, s, before); len(got) == 0 || got[0] != want {
				t.Errorf("sent %v, want first %s", got, want)
			}
		})
	}
}

// A profile replaces the one with the same id.
func Test_chargingProfiles_replaced(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.setProfileOn(t, 1, txProfile(1, 0), "Accepted")
	s.setProfileOn(t, 1, txProfile(1, 3), "Accepted")
	s.csms(t, askProfiles)
	s.csms(t, `[3,"`+reportID(1)+`",{}]`)
	s.pass(t, staysOnline)

	want := []string{hasProfiles, report(1, reportOf(1, txProfile(1, 3)))}
	if got := answered(t, s, 2); !slices.Equal(got, want) {
		t.Errorf("sent %v, want %v", got, want)
	}
}

// The station answers what comes before the answer to its report, and the next step
// still gets the CALL that it waits for.
func Test_chargingProfiles_callBeforeAnswer(t *testing.T) {
	t.Parallel()

	for name, first := range map[string][]string{
		"during a step": nil,
		"kept before":   {sendHeartbeat},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := newScript()
			s.setProfileOn(t, 1, txProfile(1, 0), "Accepted")
			s.pass(t, first...)
			s.csms(t, askProfiles)

			count := 1

			if len(first) > 0 {
				s.csms(t, answerTime)
				s.pass(t, `the CSMS answers within 1 second`)

				count++
			}

			s.csms(t, callLocalList)
			s.csms(t, `[3,"`+reportID(count)+`",{}]`)
			s.pass(t, staysOnline)

			if got := s.sent(t); got != answerLocalList {
				t.Errorf("sent %s, want %s", got, answerLocalList)
			}

			s.csms(t, callReset)
			s.pass(t, expectReset)
		})
	}
}

// The CSMS can refuse a report that no step expects, but it has to answer it.
func Test_chargingProfiles_answerToReport(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ answer, want string }{
		"refused":          {`[4,"` + reportID(1) + `","NotImplemented","",{}]`, ""},
		"not valid":        {`[3,"` + reportID(1) + `",{"other":1}]`, "answer to ReportChargingProfiles"},
		"other message id": {`[3,"other",{}]`, "answer to ReportChargingProfiles"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := newScript()
			s.setProfileOn(t, 1, txProfile(1, 0), "Accepted")
			s.csms(t, askProfiles)
			s.csms(t, test.answer)

			if test.want == "" {
				s.pass(t, staysOnline)
			} else {
				s.fail(t, staysOnline, test.want)
			}
		})
	}
}

// The time of the step can end before the CSMS has answered the report. The CSMS
// still has to answer it.
//
//nolint:paralleltest // synctest has a clock of its own
func Test_chargingProfiles_noAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newScript()
		s.setProfileOn(t, 1, txProfile(1, 0), "Accepted")
		s.csms(t, askProfiles)
		s.fail(t, staysOnline, "no answer within 10s")
	})
}

// A station that is online keeps a command that an operator asked for.
func Test_stationStaysOnline(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, `the operator asks the CSMS to send Reset {"type": "OnIdle"} to station "CP01"`)
	s.csms(t, callReset)
	s.csms(t, callLocalList)
	s.pass(t, staysOnline)

	if got := sentTexts(t, s); !slices.Equal(got, []string{answerLocalList}) {
		t.Errorf("sent %v, want only the answer to GetLocalListVersion", got)
	}

	s.pass(t, expectReset)
	s.csms(t, `[2,"c9","GetLocalListVersion",{"other":1}]`)
	s.fail(t, staysOnline, "not valid")
	s.station.SetExpectError(errDown)
	s.fail(t, staysOnline, errDown.Error())
}

// The CALL that an operator asks for can come before the answer to a report. The
// station keeps it for the step that expects it.
func Test_operatorAsks_callDuringReport(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.setProfileOn(t, 1, txProfile(1, 0), "Accepted")
	s.csms(t, askProfiles)
	s.csms(t, callReset)
	s.csms(t, callLocalList)
	s.csms(t, `[3,"`+reportID(1)+`",{}]`)
	s.pass(t, askReset, staysOnline)

	if got := s.sent(t); got != answerLocalList {
		t.Errorf("sent %s, want %s", got, answerLocalList)
	}

	s.pass(t, expectReset)
}
