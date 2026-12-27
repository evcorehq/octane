// SPDX-License-Identifier: MIT

package ocpp16

import (
	"fmt"
	"slices"
	"strings"

	ocpp16json "github.com/evcorehq/ocpp16j"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// The sections of OCPP-J 1.6 about the frames of messages.
const (
	sectionMessageID = "OCPP-J 1.6 section 4.1.4"
	sectionFrame     = "OCPP-J 1.6 section 4.2"
	sectionCallError = "OCPP-J 1.6 section 4.2.3"
)

// The sections about an operation that more than one keyword checks.
const (
	requirementBoot      = "OCPP 1.6 section 4.2"
	requirementStatus    = "OCPP 1.6 section 4.9"
	requirementReserve   = "OCPP 1.6 section 5.13"
	requirementLocalList = "OCPP 1.6 section 5.15"
	requirementProfile   = "OCPP 1.6 section 5.16"
)

// csmsPrefix starts the pattern of each keyword that checks a message of the
// CSMS.
const csmsPrefix = "the CSMS "

// registerKeyword adds keyword to the global registry as an OCPP 1.6 domain
// keyword. A keyword that checks a message
// of the CSMS gets the requirement of the operation in its pattern, unless it
// names one itself.
func registerKeyword(keyword api.Keyword) {
	keyword.Layer = api.LayerDomain
	keyword.OCPPVersion = api.OCPP16

	if what, ok := strings.CutPrefix(keyword.Pattern, csmsPrefix); ok && keyword.Requirement == "" {
		keyword.Requirement = operationRequirement(strings.Fields(what))
	}

	registry.Register(keyword)
}

// operationRequirement returns the requirement of the operation that words name.
//
// The core specification gives its requirements no ids, so the reference is the
// section of the operation: chapter 4 when the Charge Point starts it, and
// chapter 5 when the Central System does. The Security Whitepaper has ids. A use
// case stands for an operation that no requirement of its own covers.
func operationRequirement(words []string) string {
	requirements := map[string]string{
		"Authorize":                     "OCPP 1.6 section 4.1",
		"DiagnosticsStatusNotification": "OCPP 1.6 section 4.4",
		"FirmwareStatusNotification":    "OCPP 1.6 section 4.5",
		"Heartbeat":                     "OCPP 1.6 section 4.6",
		"MeterValues":                   "OCPP 1.6 section 4.7",
		"StartTransaction":              "OCPP 1.6 section 4.8",
		"StopTransaction":               "OCPP 1.6 section 4.10",
		"DataTransfer":                  "OCPP 1.6 section 4.3",

		"CancelReservation":      "OCPP 1.6 section 5.1",
		"ChangeAvailability":     "OCPP 1.6 section 5.2",
		"ChangeConfiguration":    "OCPP 1.6 section 5.3",
		"ClearCache":             "OCPP 1.6 section 5.4",
		"ClearChargingProfile":   "OCPP 1.6 section 5.5",
		"GetCompositeSchedule":   "OCPP 1.6 section 5.7",
		"GetConfiguration":       "OCPP 1.6 section 5.8",
		"GetDiagnostics":         "OCPP 1.6 section 5.9",
		"GetLocalListVersion":    "OCPP 1.6 section 5.10",
		"RemoteStartTransaction": "OCPP 1.6 section 5.11",
		"RemoteStopTransaction":  "OCPP 1.6 section 5.12",
		"ReserveNow":             requirementReserve,
		"Reset":                  "OCPP 1.6 section 5.14",
		"SendLocalList":          requirementLocalList,
		"SetChargingProfile":     requirementProfile,
		"TriggerMessage":         "OCPP 1.6 section 5.17",
		"UnlockConnector":        "OCPP 1.6 section 5.18",

		"CertificateSigned":                "A02",
		"DeleteCertificate":                "M04.FR.07",
		"ExtendedTriggerMessage":           "A02",
		"GetInstalledCertificateIds":       "M03",
		"GetLog":                           "N01",
		"InstallCertificate":               "M05",
		"LogStatusNotification":            "N01",
		"SecurityEventNotification":        "A04.FR.03",
		"SignCertificate":                  "A02.FR.11",
		"SignedFirmwareStatusNotification": "L01",
		"SignedUpdateFirmware":             "L01.FR.11",
	}

	for _, word := range words {
		if requirement, ok := requirements[word]; ok {
			return requirement
		}
	}

	return ""
}

// The messages in the order of the specification. Each one has a section for
// its request and then one for its confirmation.
const (
	coreMessages = "Authorize BootNotification CancelReservation ChangeAvailability ChangeConfiguration" +
		" ClearCache ClearChargingProfile DataTransfer DiagnosticsStatusNotification" +
		" FirmwareStatusNotification GetCompositeSchedule GetConfiguration GetDiagnostics" +
		" GetLocalListVersion Heartbeat MeterValues RemoteStartTransaction RemoteStopTransaction" +
		" ReserveNow Reset SendLocalList SetChargingProfile StartTransaction StatusNotification" +
		" StopTransaction TriggerMessage UnlockConnector UpdateFirmware"

	securityMessages = "CertificateSigned DeleteCertificate ExtendedTriggerMessage" +
		" GetInstalledCertificateIds GetLog InstallCertificate LogStatusNotification" +
		" SecurityEventNotification SignCertificate SignedFirmwareStatusNotification SignedUpdateFirmware"
)

// brokenRequest names the section that defines the request of action, because
// err says that the request of the CSMS does not follow it.
func brokenRequest(action ocpp16json.Action, err error) error {
	return brokenMessage(action, 0, err)
}

// brokenConfirmation is like [brokenRequest], for the confirmation of action.
func brokenConfirmation(action ocpp16json.Action, err error) error {
	return brokenMessage(action, 1, err)
}

// brokenMessage names the section of a message of action: the one of its
// request plus offset.
func brokenMessage(action ocpp16json.Action, offset int, err error) error {
	const messagesPerAction = 2

	for chapter, messages := range map[string]string{
		"OCPP 1.6 section 6":            coreMessages,
		"Security Whitepaper section 5": securityMessages,
	} {
		index := slices.Index(strings.Fields(messages), string(action))
		if index < 0 {
			continue
		}

		section := index*messagesPerAction + 1 + offset

		return &api.RequirementError{Requirement: fmt.Sprintf("%s.%d", chapter, section), Err: err}
	}

	return err
}
