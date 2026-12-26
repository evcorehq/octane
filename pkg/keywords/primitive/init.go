// SPDX-License-Identifier: MIT

package primitive

import (
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Register adds every primitive keyword to the global registry.
// Call this once from main (or from Execute in the CLI entry point) before
// running any stories.
func Register() {
	for _, one := range []struct {
		pattern string
		run     api.Func
	}{
		{"open a WebSocket to {url:string} as station {station:string}", openWebSocket},
		{"open a WebSocket to {url:string} as station {station:string} with subprotocol {subprotocol:string}", openWebSocketWithSubprotocol},
		{"close station {station:string}", closeStation},
		{"expect any frame on station {station:string} within {timeout:duration}", expectAnyFrame},
		{"expect a frame of type {messageType:int} on station {station:string} within {timeout:duration}", expectFrameOfType},
		{"send raw frame {frame:any} on station {station:string}", sendRawFrame},
		{"send raw bytes {bytes:string} on station {station:string}", sendRawBytes},
		{"the connection on station {station:string} is open", assertConnectionOpen},
		{"the connection on station {station:string} is closed", assertConnectionClosed},
		{"wait {duration:duration}", waitDuration},
	} {
		registry.Register(api.Keyword{Pattern: one.pattern, Layer: api.LayerPrimitive, Func: one.run})
	}
}
