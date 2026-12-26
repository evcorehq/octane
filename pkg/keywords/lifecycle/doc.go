// SPDX-License-Identifier: MIT

// Package lifecycle provides the domain-layer keywords that every OCPP version
// shares: they manage the WebSocket connection between a simulated charging
// station and the CSMS under test, and the operator steps.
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
// These keywords connect with a security profile of the OCPP 1.6 Security
// Whitepaper, section 2, and check what the CSMS refuses and what it offers
// over TLS (ADR 0027). They take the endpoints, the CAs and the password from
// [api.State.Security]:
//
//   - station {station:string} connects to the CSMS with security profile {profile:int}
//   - station {station:string} tries to connect to the CSMS with security profile {profile:int}
//   - station {station:string} tries to connect to the CSMS with security profile {profile:int} and no password
//   - station {station:string} tries to connect to the CSMS with security profile {profile:int} and a wrong password
//   - the CSMS refuses the connection
//   - the CSMS presents a valid server certificate
//   - the CSMS supports cipher suite {suite:string}
//   - the CSMS refuses TLS versions older than 1.2
//
// The CSMS WebSocket URL is sourced from [api.State.CSMSBaseURL]; run
// with --csms-endpoint (or set csmsEndpoint in octane.yml) to configure it.
// Per-station URLs are constructed as baseURL + "/" + stationHandle.
//
// Register this package's keywords by calling [Register] before
// running any stories that use lifecycle steps.
package lifecycle
