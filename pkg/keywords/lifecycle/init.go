// SPDX-License-Identifier: MIT

package lifecycle

import (
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Register adds every lifecycle keyword to the global registry.
// Call this once from the CLI entry point (Execute) before running any stories.
// It uses the same explicit-registration pattern as pkg/keywords/primitive.
func Register() {
	registerConnectionLifecycleKeywords()
	registerSubprotocolKeywords()
	registerSecurityKeywords()
}

func registerConnectionLifecycleKeywords() {
	registry.Register(api.Keyword{
		Pattern:     "station {station:string} connects to the CSMS",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        connectToCSMS,
	})

	registry.Register(api.Keyword{
		Pattern: "the OCPP-J handshake completes within" +
			" {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        handshakeCompletes,
	})

	registry.Register(api.Keyword{
		Pattern:     "station {station:string} is in the connected state",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        assertConnectedState,
	})
}

func registerSubprotocolKeywords() {
	registry.Register(api.Keyword{
		Pattern: "station {station:string} offers subprotocols" +
			" {subprotocols:string} to the CSMS",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        offerSubprotocols,
	})

	registry.Register(api.Keyword{
		Pattern:     "the CSMS accepts none of the offered subprotocols",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsAcceptsNoSubprotocol,
	})

	registry.Register(api.Keyword{
		Pattern:     "the CSMS selects subprotocol {subprotocol:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsSelectsSubprotocol,
	})
}

func registerSecurityKeywords() {
	const (
		patternSuite = "the CSMS supports cipher suite {suite:string}"
		patternOld   = "the CSMS refuses TLS versions older than 1.2"
		withProfile  = " with security profile {profile:int}"
	)

	const patternTryToConnect = "station {station:string} tries to connect to the CSMS" +
		" with security profile {profile:int}"

	for pattern, keyword := range map[string]api.Func{
		"station {station:string} connects to the CSMS with security profile {profile:int}": connectWithProfile,
		patternTryToConnect:                            tryToConnect(credentialCurrent),
		patternTryToConnect + " and no password":       tryToConnect(credentialNone),
		patternTryToConnect + " and a wrong password":  tryToConnect(credentialWrong),
		patternTryToConnect + " and no certificate":    tryToConnect(credentialNone),
		"the CSMS refuses the connection":              csmsRefusesConnection,
		"the CSMS presents a valid server certificate": csmsPresentsValidCertificate,
		patternSuite:               csmsSupportsCipherSuite(tlsProfile),
		patternSuite + withProfile: csmsSupportsCipherSuite(namedProfile),
		patternOld:                 csmsRefusesOldTLS(tlsProfile),
		patternOld + withProfile:   csmsRefusesOldTLS(namedProfile),
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: api.OCPP16,
			Func:        keyword,
		})
	}
}
