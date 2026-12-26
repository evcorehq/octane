// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package registry

import (
	"errors"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// The values of a step do not count: a mistake in the words finds the keyword,
// however long the values are.
func Test_registry_SuggestionIgnoresValues(t *testing.T) {
	resetGlobalRegistry(t)

	const (
		sends   = "station {station:string} sends {action:string} {payload:any}"
		answers = "the CSMS answers {payload:any} within {timeout:duration}"
		expires = "the reservation of station {station:string} expires within {timeout:duration}"
		wait    = "wait {duration:duration}"
	)

	for _, pattern := range []string{sends, answers, expires, wait} {
		registerPrimitive(pattern)
	}

	for step, want := range map[string]string{
		`station "CP01" send Heartbeat {}`: sends,
		`station "a station with a long name" sent BootNotification {"a": [1, 2, 3], "b": "a b c"}`: sends,
		`the CSMS answer {"status": "Accepted"} within 30 seconds`:                                  answers,
		`the CSMS answers {"status": "Accepted"} within`:                                            answers,
		`the reservations of station "CP01" expire within 2 minutes`:                                expires,
		`wiat 5 seconds`: wait,
		`wait`:           wait,
		// A short keyword is not near a step only because both are short.
		`foo 5s`: "",
		`the operator has a cup of coffee with station "CP01"`: "",
	} {
		_, err := Resolve(step, api.OCPP16)

		noMatch, ok := errors.AsType[*NoMatchError](err)
		if !ok {
			t.Errorf("%s: %v, want no match", step, err)

			continue
		}

		if noMatch.Closest != want {
			t.Errorf("%s: suggestion %q, want %q", step, noMatch.Closest, want)
		}
	}
}
