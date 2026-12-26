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
	registerFleetKeywords()
	registerIDTokenKeywords(api.OCPP201)
	registerIDTokenKeywords(api.OCPP21)

	for _, version := range []api.OCPPVersion{api.OCPP16, api.OCPP201, api.OCPP21} {
		registerConnectionKeywords(version)
		registerSecurityKeywords(version)
		registerRenewalKeywords(version)
		registerOperatorKeywords(version)
	}
}

// The patterns of the steps about security.
const (
	withProfile = " with security profile {profile:int}"

	patternConnectWithProfile = "station {station:string} connects to the CSMS" + withProfile
	patternTryToConnect       = "station {station:string} tries to connect to the CSMS" + withProfile
	patternCertificate        = "the CSMS presents a valid server certificate"
	patternSuite              = "the CSMS supports cipher suite {suite:string}"
	patternOldTLS             = "the CSMS refuses TLS versions older than 1.2"
)

// anyVersion makes a keyword one for every OCPP version.
const anyVersion api.OCPPVersion = 0

// handshakeRequirement returns the section about the answer of the CSMS to the
// opening handshake.
func handshakeRequirement(version api.OCPPVersion) string {
	switch version {
	case api.OCPP201:
		return "Part 4 section 3.2"
	case api.OCPP21:
		return "Part 4 section 3.3"
	case api.OCPP16:
		return "OCPP-J 1.6 section 3.2"
	default:
		return ""
	}
}

// registerConnectionKeywords adds the keywords that connect a station of
// version, check its connection and negotiate the subprotocol.
func registerConnectionKeywords(version api.OCPPVersion) {
	for pattern, keyword := range map[string]api.Func{
		"station {station:string} connects to the CSMS":                                  connectToCSMS(version),
		"the OCPP-J handshake completes within {timeout:duration}":                       handshakeCompletes,
		"station {station:string} is in the connected state":                             assertConnectedState,
		"station {station:string} offers subprotocols {subprotocols:string} to the CSMS": offerSubprotocols,
		"the CSMS accepts none of the offered subprotocols":                              csmsAcceptsNoSubprotocol,
		"the CSMS selects subprotocol {subprotocol:string}":                              csmsSelectsSubprotocol,
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: version,
			Func:        keyword,
			Requirement: handshakeRequirement(version),
		})
	}
}

// securityRequirements returns the requirement of each step about security, for
// the steps where it does not depend on the story. The numbers of OCPP 2.x are
// not those of the OCPP 1.6 Security Whitepaper.
func securityRequirements(version api.OCPPVersion) map[string]string {
	certificate, oldTLS, suite := "A00.FR.307", "A00.FR.313", "A00.FR.318"
	if version == api.OCPP16 {
		certificate, oldTLS, suite = "A00.FR.306", "A00.FR.312", "A00.FR.317"
	}

	return map[string]string{
		patternConnectWithProfile: handshakeRequirement(version),
		patternCertificate:        certificate,
		patternSuite:              suite,
		patternOldTLS:             oldTLS,

		// The numbers for profile 3 are the same in each version.
		patternSuite + withProfile:  "A00.FR.421",
		patternOldTLS + withProfile: "A00.FR.416",
	}
}

func registerSecurityKeywords(version api.OCPPVersion) {
	requirements := securityRequirements(version)

	for pattern, keyword := range map[string]api.Func{
		patternConnectWithProfile:                                       connectWithProfile(version),
		patternTryToConnect:                                             tryToConnect(version, credentialCurrent),
		patternTryToConnect + " and no password":                        tryToConnect(version, credentialNone),
		patternTryToConnect + " and a wrong password":                   tryToConnect(version, credentialWrong),
		patternTryToConnect + " and a wrong username":                   tryToConnect(version, credentialWrongUser),
		patternTryToConnect + " and no certificate":                     tryToConnect(version, credentialNone),
		patternTryToConnect + " and an unknown certificate":             tryToConnect(version, credentialUnknown),
		patternTryToConnect + " and an expired certificate":             tryToConnect(version, credentialExpired),
		patternTryToConnect + " and the certificate of another station": tryToConnect(version, credentialOther),
		"the CSMS refuses the connection":                               csmsRefusesConnection,
		patternCertificate:                                              csmsPresentsValidCertificate,
		patternSuite:                                                    csmsSupportsCipherSuite(tlsProfile),
		patternSuite + withProfile:                                      csmsSupportsCipherSuite(namedProfile),
		patternOldTLS:                                                   csmsRefusesOldTLS(tlsProfile),
		patternOldTLS + withProfile:                                     csmsRefusesOldTLS(namedProfile),
	} {
		registry.Register(api.Keyword{
			Pattern:     pattern,
			Layer:       api.LayerDomain,
			OCPPVersion: version,
			Func:        keyword,
			Requirement: requirements[pattern],
		})
	}
}
