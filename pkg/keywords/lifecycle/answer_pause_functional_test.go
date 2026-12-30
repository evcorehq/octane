// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// A CSMS needs a moment to read an answer before the operator asks for the next
// command (ADR 0036).
func Test_AskCommand_afterAnswer(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		state := mock.NewMockState()
		state.RegisterStation(stationHandle, mock.NewMockStation())
		state.SetClock(clock.Real())

		control := &mock.Controller{}
		state.SetControl(control)

		ask := func(ctx context.Context) (time.Duration, error) {
			state.SetNow(time.Now())
			begin := time.Now()

			err := lifecycle.AskCommand(ctx, state, lifecycle.Command{
				Station: stationHandle,
				Version: api.OCPP16,
				Action:  "ClearCache",
				Payload: json.RawMessage(`{}`),
				Shown:   `{}`,
			})

			return time.Since(begin), err
		}

		if took, err := ask(t.Context()); err != nil || took != 0 {
			t.Errorf("no answer before: %v, %v; want no pause", took, err)
		}

		state.SetNow(time.Now())
		lifecycle.Answered(state, stationHandle)
		time.Sleep(300 * time.Millisecond)

		if took, err := ask(t.Context()); err != nil || took != 700*time.Millisecond {
			t.Errorf("an answer 300 ms before: %v, %v; want 700ms", took, err)
		}

		if took, err := ask(t.Context()); err != nil || took != 0 {
			t.Errorf("the next command: %v, %v; want no pause", took, err)
		}

		lifecycle.Answered(state, stationHandle)

		ended, cancel := context.WithCancel(t.Context())
		cancel()

		if _, err := ask(ended); !errors.Is(err, context.Canceled) {
			t.Errorf("the run ends in the pause: %v", err)
		}

		if took, err := ask(t.Context()); err != nil || took != time.Second {
			t.Errorf("the Teardown after it: %v, %v; want 1s", took, err)
		}

		if calls := control.Calls(); len(calls) != 4 {
			t.Errorf("the operator asked %d times, want 4", len(calls))
		}
	})
}
