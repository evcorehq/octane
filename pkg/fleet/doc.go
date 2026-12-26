// SPDX-License-Identifier: MIT

// Package fleet is the client for a fleet of virtual charging stations
// (ADR 0032).
//
// The program vevse of github.com/evcorehq/virtual-evse runs the stations and
// serves the API over gRPC. A story starts a fleet to test the CSMS while
// other stations charge. The result of the fleet never decides a story.
package fleet
