// SPDX-License-Identifier: MIT

// Package score rates a CSMS from the results of its runs (ADR 0034, ADR 0045).
//
// [Calculate] gives each OCPP version one score from 0 to 1000. It goes from
// the stories to their use cases, from there to the areas of the
// specification, and from there to the version. A weak area costs more than
// in a plain mean, and an area that the CSMS does not have counts as 0. A
// second number says how well the areas work that it has. [Rank] says which of two CSMSs has the higher score, or
// that they tie.
//
// The package reads no files and asks for no random numbers of its own: the
// same results always give the same score.
package score
