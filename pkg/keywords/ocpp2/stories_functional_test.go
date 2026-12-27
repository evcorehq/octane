// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// versionsOf returns the OCPP 2.x versions that a story declares.
func versionsOf(parsed *ast.Story) []api.OCPPVersion {
	var versions []api.OCPPVersion

	for _, version := range []api.OCPPVersion{api.OCPP201, api.OCPP21} {
		if slices.Contains(parsed.Meta.Tags, version.Subprotocol()) {
			versions = append(versions, version)
		}
	}

	return versions
}

// Test_stories plays every shipped OCPP 2.x story, in each version that it
// declares, against a CSMS that sends what the operator asks for. So each step
// has a keyword, and each payload that the station sends is a message of the
// version.
func Test_stories(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob("../../../scenarios/v2*/*.story")
	if err != nil || len(paths) == 0 {
		t.Fatalf("stories = %v, %v", paths, err)
	}

	for _, path := range paths {
		parsed := parseStory(t, path)

		versions := versionsOf(parsed)
		if len(versions) == 0 {
			t.Errorf("%s: no tag of an OCPP 2.x version", path)
		}

		for _, version := range versions {
			t.Run(parsed.Meta.ID+"/"+version.String(), func(t *testing.T) {
				t.Parallel()

				play(t, parsed, version)
			})
		}
	}
}

// The patterns of the steps where a station answers start with patternAnswers.
const (
	patternAnswers  = "station {station:string} answers {action"
	patternRunValue = "the run has the value {name:string}"
)

const (
	hashData = `{"hashAlgorithm": "SHA256", "issuerNameHash": "00", "issuerKeyHash": "00", "serialNumber": "1",` +
		` "responderURL": "http://localhost/ocsp"}`
	schedule = `{"id": 1, "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6}]}`
)

// runValues are the values of the run that the stories need.
var runValues = map[string]string{
	"contract-hash-data":         "[" + hashData + "]",
	"revoked-contract-hash-data": "[" + hashData + "]",
	"sub-ca-hash-data":           hashData,
	"contract-certificate-chain": `"-----BEGIN CERTIFICATE-----"`,
	"ocsp-requests-location":     `"http://localhost/ocsp/requests"`,
	"vat-number":                 `"NL123456789B01"`,
	"http-log-location":          `"http://localhost/logs"`,
	"https-log-location":         `"https://localhost/logs"`,
}

// ownValues are values in the messages that the CSMS sends without the
// operator, by the names that the stories give them.
var ownValues = map[string]string{
	"schedule":        schedule,
	"second-schedule": schedule,
	"third-schedule":  schedule,
	"fourth-schedule": schedule,
	"operation-mode":  `"CentralSetpoint"`,
	"remote-start":    "1",
	"profile":         "2100000007",
	"level":           "0",
}

// play runs the steps of a story that send a message.
func play(t *testing.T, parsed *ast.Story, version api.OCPPVersion) {
	t.Helper()

	s, _ := renewalScript(t)
	s.version = version
	security := s.state.Security()
	security.StationPassword = runPassword
	s.state.SetSecurity(security)

	for name, value := range runValues {
		s.state.SetRunValue(name, json.RawMessage(value))
	}

	// sent holds the Actions that the CSMS sent. The CSMS sends some, such as
	// CertificateSigned, without the operator.
	sent := map[string]bool{}

	for _, step := range steps(parsed) {
		match, err := registry.Resolve(step.Text, version)
		if err != nil {
			t.Errorf("%s:%d: %q: %v", parsed.Path, step.Position.Line, step.Text, err)

			continue
		}

		switch pattern := match.Keyword.Pattern; {
		case strings.HasPrefix(pattern, "the CSMS sends {action"):
			action := match.Args.String("action")
			if sent[action] = s.csmsObeys(t, action, step.Text); !sent[action] {
				s.keepOwnValues(t, step.Text)

				continue
			}
		case !strings.HasPrefix(pattern, "station {station:string} sends {action") &&
			!strings.HasPrefix(pattern, patternAnswers) &&
			pattern != patternRunValue &&
			!strings.HasPrefix(pattern, "the operator asks the CSMS to send {action"):
			continue
		default:
		}

		if strings.HasPrefix(match.Keyword.Pattern, patternAnswers) && !sent[match.Args.String("action")] {
			continue
		}

		if err := match.Keyword.Func(t.Context(), s.state, match.Args); err != nil {
			t.Errorf("%s:%d: %v", parsed.Path, step.Position.Line, err)
		}
	}
}

// csmsObeys queues the CALL of action that the operator asked for, and that step
// expects. It reports false when the operator did not ask for it.
func (s script) csmsObeys(t *testing.T, action, step string) bool {
	t.Helper()

	id := rand.Text()

	for _, call := range slices.Backward(s.control.Calls()) {
		if call.Operation == "SendCommand" && call.Args[1] == action {
			payload := call.Args[2]

			// The operator asks to clear both monitors, and the station takes one at a time.
			switch {
			case strings.Contains(step, `["<first>"`):
				payload = `{"id": [71]}`
			case strings.Contains(step, `["<second!first>"`):
				payload = `{"id": [72]}`
			default:
			}

			s.csms(t, `[2,"`+id+`","`+action+`",`+payload+`]`)

			return true
		}
	}

	return false
}

// keepOwnValues gives the story the values that it names in step, a message that
// the CSMS sends without the operator.
func (s script) keepOwnValues(t *testing.T, step string) {
	t.Helper()

	for name, value := range ownValues {
		if strings.Contains(step, `"<`+name+`>"`) {
			s.state.SetRunValue(name, json.RawMessage(value))
			s.pass(t, `the run has the value "`+name+`"`)
		}
	}
}

func parseStory(t *testing.T, path string) *ast.Story {
	t.Helper()

	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	parsed, err := story.Parse(path, src)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	return parsed
}

func steps(parsed *ast.Story) []ast.Step {
	all := slices.Concat(parsed.Background, parsed.Setup)
	for _, scenario := range parsed.Scenarios {
		all = append(all, scenario.Steps...)
	}

	return append(all, parsed.Teardown...)
}
