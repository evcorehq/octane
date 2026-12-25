// SPDX-License-Identifier: MIT

// Package ocpp201 provides the OCPP 2.0.1 domain-layer keywords for OCTANE
// conformance stories (ADR 0029).
//
// OCPP 2.0.1 has 64 messages. The keywords do not name them one by one: a
// story writes the Payload as the specification does, in JSON.
//
//	station "CP01" sends Heartbeat
//	station "CP01" sends BootNotification {"reason": "PowerUp", "chargingStation": {...}}
//	the CSMS answers {"status": "Accepted"} within 30 seconds
//	the CSMS answers with error "SecurityError" within 30 seconds
//
//	the operator asks the CSMS to send Reset {"type": "OnIdle"} to station "CP01"
//	the CSMS sends Reset {"type": "OnIdle"} to station "CP01" within 30 seconds
//	station "CP01" answers Reset {"status": "Accepted"}
//	station "CP01" stores the new password
//
// Register them with [Register], once at program startup, next to
// lifecycle.Register, which has the steps that every OCPP version shares.
//
// # Checks
//
// Every Payload goes through ocpp201j, which checks it against the message of
// ocpp201messages (ADR 0020): what the station sends, before it is sent, and
// what the CSMS sends, before the story compares it. A Payload that breaks the
// message definition fails the step.
//
// A Payload that the story expects names only the fields that matter. An
// object may have more fields than the story names. Each element of a list
// that the story names must match another element of the list on the wire, in
// any order.
//
// # Values
//
// A string of a Payload that holds only a name in angle brackets stands for a
// value:
//
//	"<now>"         the time of the clock of the run; "<now+60s>" and
//	                "<now-60s>" are later and earlier
//	"<any>"         only in an expected Payload: the field is there
//	"<none>"        only in an expected Payload: the field is not there
//	"<a|b>"         only in an expected Payload: one of the strings a and b
//	"<new-password>"  the second password of the run; in an expected Payload
//	                the password that the CSMS sent
//	"<certificate>" a root certificate of OCTANE, in PEM form
//	"<other name>"  a value that the story keeps under this name
//
// A kept value gets its value where the story names it first. In a Payload
// that the station sends it is then a new identifier, for example of a
// transaction. In an expected Payload it is what the CSMS sent, for example a
// requestId. Every later place has the same value.
//
// A CALL of the CSMS that arrives while a step waits for the answer to the
// station's own CALL is kept for the next step that expects a CALL of the CSMS
// (OCPP 2.0.1 Part 4, section 4.1.1).
package ocpp201
