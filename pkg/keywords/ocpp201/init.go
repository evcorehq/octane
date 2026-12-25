// SPDX-License-Identifier: MIT

package ocpp201

import (
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// The parts of the keyword patterns. Each pattern exists with a Payload and
// without one: then the Payload is an empty object.
const (
	patternStationSends   = "station {station:string} sends {action:string}"
	patternStationAnswers = "station {station:string} answers {action:string}"
	patternOperatorAsks   = "the operator asks the CSMS to send {action:string}"
	patternCSMSSends      = "the CSMS sends {action:string}"
	patternCSMSAnswers    = "the CSMS answers"

	patternStoresPassword = "station {station:string} stores the new password"

	withPayload   = " {payload:any}"
	toStation     = " to station {station:string}"
	withinTimeout = " within {timeout:duration}"
	withError     = " with error {code:string}"
)

// Register adds every OCPP 2.0.1 keyword to the global registry. Call it once,
// before any story runs.
func Register() {
	for pattern, keyword := range map[string]api.Func{
		patternStationSends:                                        stationSends,
		patternStationSends + withPayload:                          stationSends,
		patternCSMSAnswers + withinTimeout:                         csmsAnswers,
		patternCSMSAnswers + withPayload + withinTimeout:           csmsAnswers,
		patternCSMSAnswers + withError + withinTimeout:             csmsAnswersWithError,
		patternOperatorAsks + toStation:                            operatorAsks,
		patternOperatorAsks + withPayload + toStation:              operatorAsks,
		patternCSMSSends + toStation + withinTimeout:               csmsSends,
		patternCSMSSends + withPayload + toStation + withinTimeout: csmsSends,
		patternStoresPassword:                                      stationStoresNewPassword,
		patternStationAnswers:                                      stationAnswers,
		patternStationAnswers + withPayload:                        stationAnswers,
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: api.OCPP201,
			Func:        keyword,
		})
	}
}
