// SPDX-License-Identifier: MIT

package primitive

import (
	"context"
	"crypto/tls"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/transport"
)

// openWebSocket implements the primitive keyword:
//
//	open a WebSocket to {url:string} as station {station:string}
//
// It dials the given WebSocket URL with no subprotocol preference and
// registers the resulting [transport.Station] in the runtime state under
// the given station handle name.
func openWebSocket(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	rawURL := args.String("url")
	handle := args.String("station")

	return dial(ctx, state, rawURL, handle, transport.DialOptions{})
}

// openWebSocketWithSubprotocol implements the primitive keyword:
//
//	open a WebSocket to {url:string} as station {station:string}
//	with subprotocol {subprotocol:string}
//
// It dials the given WebSocket URL offering a single subprotocol and
// registers the resulting [transport.Station] in the runtime state under
// the given station handle name.
func openWebSocketWithSubprotocol(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	rawURL := args.String("url")
	handle := args.String("station")
	subprotocol := args.String("subprotocol")

	opts := transport.DialOptions{
		Subprotocols: []string{subprotocol},
	}

	return dial(ctx, state, rawURL, handle, opts)
}

// dial performs the shared WebSocket dial logic for both open keywords.
// On success it registers the station in state under handle.
func dial(
	ctx context.Context,
	state api.State,
	rawURL string,
	handle string,
	opts transport.DialOptions,
) error {
	opts.TLSConfig = &tls.Config{RootCAs: state.Security().RootCAs, MinVersion: tls.VersionTLS12}

	sta, err := transport.Dial(ctx, rawURL, opts)
	if err != nil {
		return fmt.Errorf(
			"primitive: open WebSocket %q as %q: %w",
			rawURL,
			handle,
			err,
		)
	}

	state.RegisterStation(handle, sta)
	state.Logf("station %q connected to %s", handle, rawURL)

	return nil
}
