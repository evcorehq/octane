// SPDX-License-Identifier: MIT

// Package compare compares two OCTANE JSON run reports (octane.json).
//
// Use it to check that two CSMSes, or two versions of one CSMS, behave the
// same on the wire for the same stories. Two reports match when, for every
// story (test id and scope key):
//
//   - the story is in both reports;
//   - the story has the same status;
//   - the wire traces hold the same message sequence: the same message
//     type and action at each position;
//   - each CALLRESULT answers the same CALL, and each CALLERROR and
//     CALLRESULTERROR carries the same error code;
//   - the payloads are equal once free values are removed.
//
// Free values are the values a CSMS may choose freely, so they differ from
// run to run and between CSMSes:
//
//   - message ids (OCPP-J 1.6, section 4.1.4). Compare replaces each id by
//     its order of first use in the trace, so it still checks which
//     CALLRESULT answers which CALL;
//   - timestamps: every string that is an RFC 3339 date-time;
//   - transaction ids. The Central System picks the transactionId, and the
//     same value must come back in later messages (OCPP 1.6 sections 5.12,
//     6.35). Compare replaces each value by its order of first use in the
//     trace, so a message with the wrong transaction id still differs;
//   - the field interval, and any field named in [Options.IgnoreFields].
//     Compare checks that the field is present in both payloads, not its
//     value;
//   - the error description and error details of a CALLERROR, which
//     OCPP-J 1.6, section 4.2.3, leaves to the implementation.
//
// Compare reads every frame with the OCPP-J module of the OCPP version of the
// story (ADR 0020). A frame that is not a valid OCPP-J message is compared byte
// for byte.
//
// A report written with --no-trace-on-pass has no trace for passed stories.
// Compare then checks the status only, and reports a difference when one
// report has a trace for a story and the other has not.
package compare
