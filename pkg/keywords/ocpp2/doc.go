// SPDX-License-Identifier: MIT

// Package ocpp2 provides the domain-layer keywords of OCPP 2.0.1 and OCPP 2.1
// for OCTANE conformance stories (ADR 0029, ADR 0030, ADR 0031, ADR 0040).
//
// The keywords do not name the messages one by one: a story writes the Payload
// as the specification does, in JSON.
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
//	station "CP01" answers Reset with error "NotSupported"
//	the CSMS sends nothing to station "CP01" for 5 seconds
//	station "CP01" stays online for 5 seconds
//
// Some steps are about HTTP, one gives the story a value of the run, and one
// checks what the CSMS asked an OCSP responder (ADR 0040):
//
//	station "CP01" uploads a file to "<location>" and gets HTTP status "2xx"
//	a driver of station "CP01" opens "<receipt>" and gets HTTP status "200"
//	the run has the value "contract-hash-data"
//	the CSMS has asked the OCSP responder of "<ocsp-requests-location>" about "<contract-hash-data>"
//
// Only OCPP 2.1 has these steps, for what happens outside OCPP:
//
//	the operator limits the transaction of station "CP01" to {"maxCost": 5}
//	the operator turns charging profiles off for station "CP01"
//	a driver pays at the payment terminal for station "CP01" with {"evseId": 1}
//	a driver scans the QR code of station "CP01" with {"evseId": 1}
//
// The packages ocpp201 and ocpp21 register them, each with the [Protocol] of its
// version. Package lifecycle has the steps that every OCPP version shares.
//
// A message without a response, such as NotifyPeriodicEventStream of OCPP 2.1,
// goes in a SEND. The CSMS does not answer it.
//
// # Checks
//
// Every Payload goes through the first-party modules of the version, which check
// it against the message definition (ADR 0020): what the station sends, before it is sent, and
// what the CSMS sends, before the story compares it. A Payload that breaks the
// message definition fails the step.
//
// A Payload that the story expects names only the fields that matter. An
// object may have more fields than the story names. Each element of a list
// that the story names must match another element of the list on the wire, in
// any order. When the last element that the story names is "<none>", the list on
// the wire has no other elements. In ["<each>", {...}] every element of the list
// on the wire must match the one element after "<each>".
//
// # Values
//
// A string of a Payload that holds only a name in angle brackets stands for a
// value:
//
//	"<now>"         the time of the clock of the run; "<now+60s>" and
//	                "<now-60s>" are later and earlier; in an expected Payload
//	                "<now>" is a time at most five minutes from it
//	"<any>"         only in an expected Payload: the field is there
//	"<none>"        only in an expected Payload: the field is not there
//	"<a|b>"         only in an expected Payload: one of the strings a and b;
//	                "<none|a>" is a, or no field
//	"<new-password>"  the second password of the run; in an expected Payload
//	                the password that the CSMS sent
//	"<certificate>" a root certificate of OCTANE, in PEM form
//	"<iso15118-2-installation-request>", "<iso15118-2-update-request>" and
//	"<iso15118-20-installation-request>"
//	                only in a Payload of the station: a recorded request of an
//	                EV, in EXI and base64
//	"<exi-message>" only in an expected Payload: a message in EXI and base64
//	"<ocsp-response:name>"  only in an expected Payload: an OCSP response, in
//	                DER and base64, about a certificate of the value name
//	"<other name>"  a value that the story keeps under this name
//	"<second!first>"  only in an expected Payload: a value that the story keeps
//	                as second, and that is not the one that it keeps as first
//
// A kept value gets its value where the story names it first. In a Payload
// that the station sends it is then a new identifier, for example of a
// transaction. In an expected Payload it is what the CSMS sent, for example a
// requestId. Every later place has the same value.
//
// A CALL of the CSMS that arrives while a step waits for the answer to the
// station's own CALL is kept for the next step that expects a CALL of the CSMS
// (Part 4, section 4.1.1). When an operator asks for a command, the station first
// answers the CALLs that it kept (ADR 0036).
//
// The station remembers the charging profiles that it accepted. When the CSMS asks for
// them and no step expects it, the station reports them. A station that stays online
// for some time answers all that the CSMS sends by itself.
package ocpp2
