// SPDX-License-Identifier: MIT

package primitive

import (
	"context"
	"fmt"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// TimeoutError is returned by the expect keywords when no matching frame
// arrives within the specified timeout. It carries the station handle, the
// configured timeout, and the time at which the deadline was computed (per
// the deterministic clock injected via [api.State.Now]).
//
// Use errors.As to inspect the fields:
//
//	var te *primitive.TimeoutError
//	if errors.As(err, &te) {
//	    fmt.Println("station:", te.Station)
//	    fmt.Println("timeout:", te.Timeout)
//	}
type TimeoutError struct {
	// Station is the handle name of the station that produced no frame.
	Station string

	// Timeout is the duration that was configured for the expect step.
	Timeout time.Duration

	// Deadline is the time.Time at which the context deadline was set,
	// derived from state.Now().Add(Timeout). In deterministic-clock mode
	// this reflects the simulated wall-clock value, not real wall-clock time
	// (constitution principle IV).
	Deadline time.Time
}

// Error implements the error interface.
func (e *TimeoutError) Error() string {
	return fmt.Sprintf(
		"primitive: expect on station %q timed out after %s (deadline: %s)",
		e.Station,
		e.Timeout,
		e.Deadline.Format(time.RFC3339Nano),
	)
}

// expectAnyFrame implements the primitive keyword:
//
//	expect any frame on station {station:string} within {timeout:duration}
//
// It derives a deadline from state.Now().Add(timeout) — never from
// time.Now() — so that deterministic-clock scenarios never advance real wall
// time (constitution principle IV). The keyword blocks until a frame arrives
// or the deadline elapses. On success the received frame is logged; on
// timeout [*TimeoutError] is returned.
func expectAnyFrame(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")

	frame, err := expectFrame(ctx, state, handle, "any frame", args.Duration("timeout"),
		func([]any) bool { return true })
	if err != nil {
		return err
	}

	// Stash the received frame under "last_frame:<handle>" so that
	// subsequent steps can inspect the frame content without needing
	// a direct reference to the Station handle.
	state.Stash("last_frame:"+handle, frame)

	state.Logf("station %q: received frame (%d elements)", handle, len(frame))

	return nil
}

// expectFrameOfType implements the primitive keyword:
//
//	expect a frame of type {messageType:int} on station {station:string}
//	within {timeout:duration}
//
// It reads frames under one deadline until the first element of a frame is
// messageType, and discards the others. On success it logs the frame. On
// timeout [*TimeoutError] is returned.
func expectFrameOfType(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	messageType := args.Int("messageType")
	handle := args.String("station")

	frame, err := expectFrame(
		ctx,
		state,
		handle,
		fmt.Sprintf("frame of type %d", messageType),
		args.Duration("timeout"),
		func(frame []any) bool {
			if len(frame) == 0 {
				return false
			}

			got, ok := frame[0].(float64)

			return ok && int(got) == messageType
		},
	)
	if err != nil {
		return err
	}

	state.Logf("station %q: received frame of type %d (%d elements)", handle, messageType, len(frame))

	return nil
}

// expectFrame reads frames from the station until wanted accepts one, for at
// most timeout on the clock of the run. what names the frame in the errors.
func expectFrame(
	ctx context.Context,
	state api.State,
	handle, what string,
	timeout time.Duration,
	wanted func(frame []any) bool,
) ([]any, error) {
	sta, err := state.Station(handle)
	if err != nil {
		return nil, fmt.Errorf("primitive: expect %s on station %q: %w", what, handle, err)
	}

	deadline := state.Now().Add(timeout)

	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	for {
		frame, err := sta.Expect(ctx)

		switch {
		case err != nil && ctx.Err() != nil:
			return nil, &TimeoutError{Station: handle, Timeout: timeout, Deadline: deadline}
		case err != nil:
			return nil, fmt.Errorf("primitive: expect %s on station %q: %w", what, handle, err)
		case wanted(frame):
			return frame, nil
		default:
		}
	}
}
