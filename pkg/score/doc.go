// SPDX-License-Identifier: MIT

// Package score rates a CSMS from the results of its runs (ADR 0034, ADR 0045).
//
// An area of the specification passes when every one of its stories passed in every
// run. [Calculate] gives a CSMS one score from 0 to 1000: the share of the areas
// of OCPP 1.6, 2.0.1 and 2.1 that passed. A story that was skipped, or that no run
// has, did not pass. So only a CSMS that passes every story gets 1000.
//
// [Rank] says which of two CSMSs passes more, or that they tie.
//
// The package reads no files: the same results always give the same score.
package score
