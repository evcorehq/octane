// SPDX-License-Identifier: MIT

package primitive

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// errFrameNotSlice is returned when the frame argument is not a JSON array.
var errFrameNotSlice = errors.New("frame must be a JSON array")

// sendRawFrame implements the primitive keyword:
//
//	send raw frame {frame:any} on station {station:string}
//
// In a story the frame is JSON text, for example
// [2, "msg-001", "Heartbeat", {}]; it is sent unchanged with
// [api.Station.SendText]. A []any value (the decoded form of an OCPP-J
// array, ADR 0006) is sent with [api.Station.Send]. Anything else, or text
// that is not a JSON array, returns an error that wraps errFrameNotSlice.
func sendRawFrame(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")
	raw := args.Any("frame")

	var send func(api.Station) error

	switch frame := raw.(type) {
	case []any:
		send = func(sta api.Station) error { return sta.Send(ctx, frame) }
	case string:
		text := []byte(frame)
		if !isJSONArray(text) {
			return fmt.Errorf("primitive: send raw frame on station %q: %w, got %q", handle, errFrameNotSlice, frame)
		}

		send = func(sta api.Station) error { return sta.SendText(ctx, text) }
	default:
		return fmt.Errorf(
			"primitive: send raw frame on station %q: %w, got %T",
			handle,
			errFrameNotSlice,
			raw,
		)
	}

	sta, err := state.Station(handle)
	if err != nil {
		return fmt.Errorf(
			"primitive: send raw frame on station %q: %w",
			handle,
			err,
		)
	}

	sendErr := send(sta)
	if sendErr != nil {
		return fmt.Errorf(
			"primitive: send raw frame on station %q: %w",
			handle,
			sendErr,
		)
	}

	state.Logf("station %q: sent raw frame", handle)

	return nil
}

// sendRawBytes implements the primitive keyword:
//
//	send raw bytes {bytes:string} on station {station:string}
//
// The bytes argument is a hex-encoded string (e.g. "deadbeef"). It is
// decoded from hex, then parsed as a JSON array into a []any value, and
// sent via [api.Station.Send]. This allows story authors to construct
// deliberately malformed or extension OCPP-J frames for negative-path
// conformance testing (spec 004 OQ1).
//
// An error is returned if:
//   - the hex string is invalid,
//   - the decoded bytes do not parse as a JSON array, or
//   - the underlying send fails.
func sendRawBytes(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")
	hexStr := args.String("bytes")

	decoded, err := hex.DecodeString(hexStr)
	if err != nil {
		return fmt.Errorf(
			"primitive: send raw bytes on station %q: "+
				"invalid hex string: %w",
			handle,
			err,
		)
	}

	var frame []any

	jsonErr := json.Unmarshal(decoded, &frame)
	if jsonErr != nil {
		return fmt.Errorf(
			"primitive: send raw bytes on station %q: "+
				"decoded bytes are not a JSON array: %w",
			handle,
			jsonErr,
		)
	}

	sta, stErr := state.Station(handle)
	if stErr != nil {
		return fmt.Errorf(
			"primitive: send raw bytes on station %q: %w",
			handle,
			stErr,
		)
	}

	sendErr := sta.Send(ctx, frame)
	if sendErr != nil {
		return fmt.Errorf(
			"primitive: send raw bytes on station %q: %w",
			handle,
			sendErr,
		)
	}

	state.Logf(
		"station %q: sent raw bytes (%d bytes, %d frame elements)",
		handle,
		len(decoded),
		len(frame),
	)

	return nil
}

// isJSONArray reports whether text is valid JSON whose value is an array.
func isJSONArray(text []byte) bool {
	return json.Valid(text) && bytes.HasPrefix(bytes.TrimSpace(text), []byte("["))
}
