// SPDX-License-Identifier: MIT

// Package lifecycle provides OCPP 1.6 domain-layer keywords that manage
// the WebSocket connection lifecycle between a simulated charging station
// and the CSMS under test.
//
// These keywords implement the step patterns used in helper stories that
// establish a known connection state before conformance test scenarios run:
//
//   - station {station:string} connects to the CSMS
//   - the OCPP-J handshake completes within {timeout:duration}
//   - station {station:string} is in the connected state
//
// Three more keywords check the subprotocol negotiation of the opening
// handshake (OCPP-J 1.6 sections 3.1.2 and 3.2):
//
//   - station {station:string} offers subprotocols {subprotocols:string} to the CSMS
//   - the CSMS accepts none of the offered subprotocols
//   - the CSMS selects subprotocol {subprotocol:string}
//
// The CSMS WebSocket URL is sourced from [api.State.CSMSBaseURL]; run
// with --csms-endpoint (or set csmsEndpoint in octane.yml) to configure it.
// Per-station URLs are constructed as baseURL + "/" + stationHandle.
//
// Register this package's keywords by calling [Register] before
// running any stories that use lifecycle steps.
package lifecycle
