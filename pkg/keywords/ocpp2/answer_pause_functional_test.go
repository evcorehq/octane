// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/engine/clock"
)

// The station gives the CSMS a second to read its answer, before it sends the
// report that belongs to it (ADR 0036).
func Test_stationSends_afterAnswer(t *testing.T) {
	t.Parallel()

	s := newScript()
	clk := &quickClock{Clock: clock.Real()}
	s.state.SetClock(clk)

	s.pass(t, `station "CP01" sends Heartbeat`)

	if clk.slept != 0 {
		t.Errorf("the station waited %v without an answer before", clk.slept)
	}

	s.csms(t, `[2,"1","ClearCache",{}]`)
	s.pass(t,
		`the CSMS sends ClearCache to station "CP01" within 5 seconds`,
		`station "CP01" answers ClearCache {"status": "Accepted"}`,
		`station "CP01" sends Heartbeat`,
	)

	if clk.slept != time.Second {
		t.Errorf("the station waited %v after its answer, want 1s", clk.slept)
	}

	s.csms(t, `[2,"2","ClearCache",{}]`)
	s.pass(t,
		`the CSMS sends ClearCache to station "CP01" within 5 seconds`,
		`station "CP01" answers ClearCache with error "NotSupported"`,
		`station "CP01" sends Heartbeat`,
	)

	if clk.slept != 2*time.Second {
		t.Errorf("the station waited %v after its answer and its error, want 2s", clk.slept)
	}
}
