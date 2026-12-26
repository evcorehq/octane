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
// On success the received frame is logged, and stashed under
// "last_frame:<handle>". On timeout [*TimeoutError] is returned.
func expectAnyFrame(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")

	frame, err := expectFrame(ctx, state, args, "any frame", func([]any) bool { return true })
	if err != nil {
		return err
	}

	state.Stash("last_frame:"+handle, frame)

	state.Logf("station %q: received frame (%d elements)", handle, len(frame))

	return nil
}

// expectFrameOfType implements the primitive keyword:
//
//	expect a frame of type {messageType:int} on station {station:string}
//	within {timeout:duration}
//
// Frames with a different message-type code, the first element of the frame,
// are silently discarded. On success the matching frame is logged. On timeout
// [*TimeoutError] is returned.
func expectFrameOfType(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	messageType := args.Int("messageType")

	frame, err := expectFrame(ctx, state, args, fmt.Sprintf("frame of type %d", messageType),
		func(frame []any) bool {
			if len(frame) == 0 {
				return false
			}

			code, ok := frame[0].(float64)

			return ok && int(code) == messageType
		})
	if err != nil {
		return err
	}

	state.Logf(
		"station %q: received frame of type %d (%d elements)",
		args.String("station"),
		messageType,
		len(frame),
	)

	return nil
}

// expectFrame returns the next frame for which matches is true, on the station and
// within the timeout of args. It discards the frames before it. The parameter
// what names the frame in error messages.
//
// The deadline comes from [api.State.Now], never from [time.Now], and all the
// frames share it.
func expectFrame(
	ctx context.Context,
	state api.State,
	args api.Args,
	what string,
	matches func(frame []any) bool,
) ([]any, error) {
	handle := args.String("station")
	timeout := args.Duration("timeout")

	sta, err := state.Station(handle)
	if err != nil {
		return nil, fmt.Errorf("primitive: expect %s on station %q: %w", what, handle, err)
	}

	deadline := state.Now().Add(timeout)

	dctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	for {
		frame, err := sta.Expect(dctx)

		switch {
		case err == nil && matches(frame):
			return frame, nil
		case err == nil:
			// Discard the frame.
		case dctx.Err() != nil:
			return nil, &TimeoutError{Station: handle, Timeout: timeout, Deadline: deadline}
		default:
			return nil, fmt.Errorf("primitive: expect %s on station %q: %w", what, handle, err)
		}
	}
}
