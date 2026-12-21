// SPDX-License-Identifier: MIT

package transport

// Subprotocol returns the subprotocol the CSMS selected in its
// Sec-WebSocket-Protocol response header (OCPP-J 1.6 section 3.2), or
// "" when the CSMS sent none.
func (h *Handle) Subprotocol() string {
	return h.conn.Subprotocol()
}
