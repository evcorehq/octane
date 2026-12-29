// SPDX-License-Identifier: MIT

package ocpp2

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
	patternReadyToAnswer  = "station {station:string} is ready to answer {action:string} {payload:any}"
	patternSendsNothing   = "the CSMS sends nothing to station {station:string} for {duration:duration}"
	patternStaysOnline    = "station {station:string} stays online for {duration:duration}"
	patternRunValue       = "the run has the value {name:string}"
	patternAsked          = "the CSMS has asked the OCSP responder of {location:string} about {certificates:string}"
	patternOpens          = "a driver of station {station:string} opens {location:string}"
	patternUploads        = "station {station:string} uploads a file to {location:string}"
	anonymously           = " without credentials"
	andGetsStatus         = " and gets HTTP status {status:string}"

	withPayload   = " {payload:any}"
	toStation     = " to station {station:string}"
	withinTimeout = " within {timeout:duration}"
	withError     = " with error {code:string}"
)

// Register adds the keywords of the version of protocol to the global registry.
// Call it once for each version, before any story runs.
func Register(protocol Protocol) {
	k := keywords{protocol: protocol}

	// The requirement of a payload, a command or a silence depends on the story,
	// so the step names it (ADR 0042).
	requirements := map[string]string{
		patternCSMSAnswers + withinTimeout:             sectionResult,
		patternCSMSAnswers + withError + withinTimeout: requirementCallErrors,
	}

	for pattern, keyword := range map[string]api.Func{
		patternStationSends:                                        k.stationSends,
		patternStationSends + withPayload:                          k.stationSends,
		patternCSMSAnswers + withinTimeout:                         k.csmsAnswers,
		patternCSMSAnswers + withPayload + withinTimeout:           k.csmsAnswers,
		patternCSMSAnswers + withError + withinTimeout:             k.csmsAnswersWithError,
		patternOperatorAsks + toStation:                            k.operatorAsks,
		patternOperatorAsks + withPayload + toStation:              k.operatorAsks,
		patternCSMSSends + toStation + withinTimeout:               k.csmsSends,
		patternCSMSSends + withPayload + toStation + withinTimeout: k.csmsSends,
		patternStoresPassword:                                      stationStoresNewPassword,
		patternStationAnswers:                                      k.stationAnswers,
		patternStationAnswers + withPayload:                        k.stationAnswers,
		patternStationAnswers + withError:                          k.stationAnswersWithError,
		patternReadyToAnswer:                                       k.stationReadyToAnswer,
		patternSendsNothing:                                        k.csmsSendsNothing,
		patternStaysOnline:                                         k.stationStaysOnline,
		patternRunValue:                                            runHasValue,
		patternAsked:                                               csmsAskedResponder,
		patternOpens + andGetsStatus:                               driverOpens,
		patternUploads + andGetsStatus:                             stationUploads(keepUser),
		patternUploads + anonymously + andGetsStatus:               stationUploads(dropUser),
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: protocol.Version,
			Func:        keyword,
			Requirement: requirements[pattern],
		})
	}

	if protocol.Version == api.OCPP21 {
		registerOperator21()
	}
}
