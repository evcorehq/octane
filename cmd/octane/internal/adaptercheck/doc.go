// SPDX-License-Identifier: MIT

// Package adaptercheck tests whether a control adapter keeps the control
// contract (docs/control-contract/openapi.yaml, ADR 0035).
//
// [Run] sends each operation of the contract, for a station and an id token of
// its own, and requests that the contract forbids. It reads only the answers of
// the adapter. It cannot see what the CSMS stored, and it says nothing about the
// conformance of the CSMS.
package adaptercheck
