// SPDX-License-Identifier: MIT

package ocpp16

import (
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsSendsSuffix is the target-and-deadline tail shared by CSMS-initiated
// request patterns.
const csmsSendsSuffix = " to station {station:string} within {timeout:duration}"

// Register adds every OCPP 1.6 domain keyword to the global registry.
// Call this once from the CLI entry point (Execute) before running any stories.
func Register() {
	registerControlKeywords()
	registerBootKeywords()
	registerStatusKeywords()
	registerHeartbeatKeywords()
	registerAuthorizeKeywords()
	registerTransactionKeywords()
	registerReserveKeywords()
	registerStopTransactionKeywords()
	registerMeterValuesKeywords()
	registerRemoteStartKeywords()
	registerRemoteStopKeywords()
	registerResetKeywords()
	registerUnlockKeywords()
	registerAvailabilityKeywords()
	registerGetConfigurationKeywords()
	registerChangeConfigurationKeywords()
	registerClearCacheKeywords()
	registerCancelReservationKeywords()
	registerReservationKeywords()
	registerLocalListKeywords()
	registerDiagnosticsKeywords()
	registerTriggerMessageKeywords()
	registerStatusErrorKeywords()
	registerDataTransferKeywords()
	registerCertificateKeywords()
	registerCertificateRenewalKeywords()
	registerSecurityLogKeywords()
	registerSignedFirmwareKeywords()
	registerSecurityEventKeywords()
	registerPasswordKeywords()
	registerChargingProfileKeywords()
	registerClearChargingProfileKeywords()
	registerCompositeScheduleKeywords()
}

func registerBootKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "station {station:string} sends BootNotification with reason {reason:string}",
		Func:    sendBootNotification,
	})

	registerKeyword(api.Keyword{
		Pattern:     "the CSMS responds with status {status:string} within {timeout:duration}",
		Func:        csmsRespondsWithStatus,
		Requirement: requirementBoot,
	})

	registerKeyword(api.Keyword{
		Pattern:     "station {station:string} is in the registered state",
		Func:        stationIsInRegisteredState,
		Requirement: requirementBoot,
	})

	registerKeyword(api.Keyword{
		Pattern:     "the response includes a heartbeatInterval between {min:int} and {max:int}",
		Func:        responseIncludesHeartbeatInterval,
		Requirement: requirementBoot,
	})

	registerKeyword(api.Keyword{
		Pattern:     "the response includes a currentTime in ISO-8601 format",
		Func:        responseIncludesCurrentTime,
		Requirement: requirementBoot,
	})
}

func registerStatusKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "station {station:string} sends StatusNotification for connector" +
			" {connectorId:int} with status {status:string}",
		Func: sendStatusNotification,
	})

	registerKeyword(api.Keyword{
		Pattern:     "the CSMS acknowledges the status within {timeout:duration}",
		Func:        csmsAcknowledgesStatus,
		Requirement: requirementStatus,
	})

	registerKeyword(api.Keyword{
		Pattern: "connector {connectorId:int} of station {station:string} is in state {state:string}",
		Func:    connectorIsInState,
	})
}

func registerHeartbeatKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "station {station:string} sends Heartbeat",
		Func:    sendHeartbeat,
	})

	registerKeyword(api.Keyword{
		Pattern: "the CSMS responds to the Heartbeat within {timeout:duration}",
		Func:    csmsRespondsToHeartbeat,
	})

	registerKeyword(api.Keyword{
		Pattern:     "the Heartbeat response includes a currentTime in ISO-8601 format",
		Func:        heartbeatResponseIncludesCurrentTime,
		Requirement: "OCPP 1.6 section 4.6",
	})
}

func registerAuthorizeKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "station {station:string} sends Authorize with idTag {idTag:string}",
		Func:    sendAuthorize,
	})

	registerKeyword(api.Keyword{
		Pattern: "the CSMS responds to Authorize with idTagInfo.status" +
			" {status:string} within {timeout:duration}",
		Func: csmsRespondsToAuthorize,
	})
}

func registerTransactionKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "station {station:string} starts a transaction on connector" +
			" {connectorId:int} with idTag {idTag:string} and meterStart {meterStart:int}",
		Func: sendStartTransaction,
	})

	registerKeyword(api.Keyword{
		Pattern: "the CSMS responds to StartTransaction with idTagInfo.status" +
			" {status:string} within {timeout:duration}",
		Func: csmsRespondsToStartTransaction,
	})

	registerKeyword(api.Keyword{
		Pattern:     "the StartTransaction response assigns a positive transactionId",
		Func:        startTransactionAssignsPositiveTransactionID,
		Requirement: "OCPP 1.6 section 4.8",
	})
}

func registerReserveKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends ReserveNow with connectorId {connectorId:int}" +
			" and idTag {idTag:string} to station {station:string} within {timeout:duration}",
		Func: csmsEnqueuesReserveNow,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds with ReserveNow.conf status {status:string}",
		Func:    stationRespondsWithReserveNow,
	})

	registerKeyword(api.Keyword{
		Pattern:     "the CSMS accepts the response without error within {timeout:duration}",
		Func:        csmsAcceptsReserveResponse,
		Requirement: requirementReserve,
	})
}

func registerStopTransactionKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "station {station:string} stops transaction {transactionId:int}" +
			" with meterStop {meterStop:int} and reason {reason:string}",
		Func: sendStopTransaction,
	})

	registerKeyword(api.Keyword{
		Pattern: "the CSMS accepts StopTransaction within {timeout:duration}",
		Func:    csmsAcceptsStopTransaction,
	})
}

func registerMeterValuesKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "station {station:string} sends MeterValues for connector" +
			" {connectorId:int} with sampled value {value:string}",
		Func: sendMeterValues,
	})

	registerKeyword(api.Keyword{
		Pattern: "the CSMS acknowledges MeterValues within {timeout:duration}",
		Func:    csmsAcknowledgesMeterValues,
	})
}

func registerRemoteStartKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends RemoteStartTransaction with connectorId {connectorId:int}" +
			" and idTag {idTag:string} to station {station:string} within {timeout:duration}",
		Func: csmsEnqueuesRemoteStart,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to RemoteStartTransaction with status {status:string}",
		Func:    stationRespondsToRemoteStart,
	})
}

func registerRemoteStopKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends RemoteStopTransaction with transactionId {transactionId:int}" +
			csmsSendsSuffix,
		Func: csmsEnqueuesRemoteStop,
	})

	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends RemoteStopTransaction for the running transaction" + csmsSendsSuffix,
		Func:    csmsSendsRemoteStopForRunningTransaction,
	})

	registerKeyword(api.Keyword{
		Pattern: "the operator asks the CSMS to send RemoteStopTransaction for the running transaction" +
			" to station {station:string}",
		Func: operatorAsksRemoteStopForRunningTransaction,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to RemoteStopTransaction with status {status:string}",
		Func:    stationRespondsToRemoteStop,
	})
}

func registerResetKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends Reset with type {resetType:string}" +
			csmsSendsSuffix,
		Func: csmsEnqueuesReset,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to Reset with status {status:string}",
		Func:    stationRespondsToReset,
	})
}

func registerUnlockKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends UnlockConnector with connectorId {connectorId:int}" +
			csmsSendsSuffix,
		Func: csmsEnqueuesUnlockConnector,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to UnlockConnector with status {status:string}",
		Func:    stationRespondsToUnlockConnector,
	})
}

func registerAvailabilityKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends ChangeAvailability with connectorId {connectorId:int}" +
			" and type {availType:string} to station {station:string} within {timeout:duration}",
		Func: csmsEnqueuesChangeAvailability,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to ChangeAvailability with status {status:string}",
		Func:    stationRespondsToChangeAvailability,
	})
}

func registerGetConfigurationKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends GetConfiguration to station {station:string} within {timeout:duration}",
		Func:    csmsEnqueuesGetConfiguration,
	})

	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends GetConfiguration with no key" + csmsSendsSuffix,
		Func:    csmsSendsGetConfigurationWithNoKey,
	})

	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends GetConfiguration with key {key:string}" + csmsSendsSuffix,
		Func:    csmsSendsGetConfigurationWithKey,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to GetConfiguration with key {key:string} and value {value:string}",
		Func:    stationRespondsToGetConfigurationWithKeyValue,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to GetConfiguration" +
			" with {count:int} configuration keys",
		Func: stationRespondsWithGetConfiguration,
	})
}

func registerChangeConfigurationKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends ChangeConfiguration with key {key:string}" +
			" and value {value:string} to station {station:string} within {timeout:duration}",
		Func: csmsEnqueuesChangeConfiguration,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to ChangeConfiguration with status {status:string}",
		Func:    stationRespondsToChangeConfiguration,
	})
}

func registerClearCacheKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends ClearCache to station {station:string} within {timeout:duration}",
		Func:    csmsEnqueuesClearCache,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to ClearCache with status {status:string}",
		Func:    stationRespondsToClearCache,
	})
}

func registerCancelReservationKeywords() {
	registerKeyword(api.Keyword{
		Pattern: "the CSMS sends CancelReservation with reservationId {reservationId:int}" +
			csmsSendsSuffix,
		Func: csmsEnqueuesCancelReservation,
	})

	registerKeyword(api.Keyword{
		Pattern: "station {station:string} responds to CancelReservation with status {status:string}",
		Func:    stationRespondsToCancelReservation,
	})
}

func registerReservationKeywords() {
	const operatorReserves = "the operator asks the CSMS to reserve connector {connectorId:int}" +
		" of station {station:string} for idTag {idTag:string}"

	const lengthSuffix = " with reservationId {reservationId:int} for {duration:duration}"

	for _, keyword := range []api.Keyword{
		{Pattern: operatorReserves + lengthSuffix, Func: operatorAsksReservation},
		{
			Pattern: operatorReserves + " and parentIdTag {parentIdTag:string}" + lengthSuffix,
			Func:    operatorAsksReservation,
		},
		{
			Pattern: "the CSMS sends ReserveNow with connectorId {connectorId:int} and idTag {idTag:string}" +
				" and parentIdTag {parentIdTag:string}" + csmsSendsSuffix,
			Func: csmsEnqueuesReserveNow,
		},
		{
			Pattern: "the reservation of station {station:string} expires within {timeout:duration}",
			Func:    reservationExpires,
		},
		{
			Pattern: "the operator asks the CSMS to send CancelReservation for the reservation" +
				" to station {station:string}",
			Func: operatorCancelsReservation,
		},
		{
			Pattern: "the CSMS sends CancelReservation for the reservation" + csmsSendsSuffix,
			Func:    csmsCancelsReservation,
		},
		{
			Pattern: "station {station:string} starts a transaction on connector {connectorId:int}" +
				" with idTag {idTag:string} and meterStart {meterStart:int} for the reservation",
			Func: startReservedTransaction,
		},
	} {
		registerKeyword(keyword)
	}
}
