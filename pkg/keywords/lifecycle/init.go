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
	registerPreconditionKeywords()
	registerConnectionLifecycleKeywords()
	registerSubprotocolKeywords()
	registerFleetKeywords()
	registerIDTokenKeywords(api.OCPP201)
	registerIDTokenKeywords(api.OCPP21)

	for _, version := range []api.OCPPVersion{api.OCPP16, api.OCPP201, api.OCPP21} {
		registerConnectKeywords(version)
		registerSecurityKeywords(version)
		registerRenewalKeywords(version)
		registerOperatorKeywords(version)
	}
}

// anyVersion makes a keyword one for every OCPP version.
const anyVersion api.OCPPVersion = 0

// registerConnectKeywords adds the keyword that connects a station of version.
func registerConnectKeywords(version api.OCPPVersion) {
	registry.Register(api.Keyword{
		Pattern:     "station {station:string} connects to the CSMS",
		Layer:       api.LayerDomain,
		OCPPVersion: version,
		Func:        connectToCSMS(version),
	})
}

func registerConnectionLifecycleKeywords() {
	registry.Register(api.Keyword{
		Pattern: "the OCPP-J handshake completes within" +
			" {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: anyVersion,
		Func:        handshakeCompletes,
	})

	registry.Register(api.Keyword{
		Pattern:     "station {station:string} is in the connected state",
		Layer:       api.LayerDomain,
		OCPPVersion: anyVersion,
		Func:        assertConnectedState,
	})
}

func registerSubprotocolKeywords() {
	registry.Register(api.Keyword{
		Pattern: "station {station:string} offers subprotocols" +
			" {subprotocols:string} to the CSMS",
		Layer:       api.LayerDomain,
		OCPPVersion: anyVersion,
		Func:        offerSubprotocols,
	})

	registry.Register(api.Keyword{
		Pattern:     "the CSMS accepts none of the offered subprotocols",
		Layer:       api.LayerDomain,
		OCPPVersion: anyVersion,
		Func:        csmsAcceptsNoSubprotocol,
	})

	registry.Register(api.Keyword{
		Pattern:     "the CSMS selects subprotocol {subprotocol:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: anyVersion,
		Func:        csmsSelectsSubprotocol,
	})
}

func registerSecurityKeywords(version api.OCPPVersion) {
	const (
		patternSuite = "the CSMS supports cipher suite {suite:string}"
		patternOld   = "the CSMS refuses TLS versions older than 1.2"
		withProfile  = " with security profile {profile:int}"
	)

	const patternTryToConnect = "station {station:string} tries to connect to the CSMS" +
		" with security profile {profile:int}"

	for pattern, keyword := range map[string]api.Func{
		"station {station:string} connects to the CSMS with security profile {profile:int}": connectWithProfile(version),
		patternTryToConnect:                                             tryToConnect(version, credentialCurrent),
		patternTryToConnect + " and no password":                        tryToConnect(version, credentialNone),
		patternTryToConnect + " and a wrong password":                   tryToConnect(version, credentialWrong),
		patternTryToConnect + " and a wrong username":                   tryToConnect(version, credentialWrongUser),
		patternTryToConnect + " and no certificate":                     tryToConnect(version, credentialNone),
		patternTryToConnect + " and an unknown certificate":             tryToConnect(version, credentialUnknown),
		patternTryToConnect + " and an expired certificate":             tryToConnect(version, credentialExpired),
		patternTryToConnect + " and the certificate of another station": tryToConnect(version, credentialOther),
		"the CSMS refuses the connection":                               csmsRefusesConnection,
		"the CSMS presents a valid server certificate":                  csmsPresentsValidCertificate,
		patternSuite:               csmsSupportsCipherSuite(tlsProfile),
		patternSuite + withProfile: csmsSupportsCipherSuite(namedProfile),
		patternOld:                 csmsRefusesOldTLS(tlsProfile),
		patternOld + withProfile:   csmsRefusesOldTLS(namedProfile),
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: version,
			Func:        keyword,
		})
	}
}
