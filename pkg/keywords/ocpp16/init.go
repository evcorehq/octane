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
	register(api.Keyword{
		Pattern:     "station {station:string} sends BootNotification with reason {reason:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendBootNotification,
	})

	register(api.Keyword{
		Pattern:     "the CSMS responds with status {status:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsRespondsWithStatus,
		Requirement: requirementBoot,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} is in the registered state",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationIsInRegisteredState,
		Requirement: requirementBoot,
	})

	register(api.Keyword{
		Pattern:     "the response includes a heartbeatInterval between {min:int} and {max:int}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        responseIncludesHeartbeatInterval,
		Requirement: requirementBoot,
	})

	register(api.Keyword{
		Pattern:     "the response includes a currentTime in ISO-8601 format",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        responseIncludesCurrentTime,
		Requirement: requirementBoot,
	})
}

func registerStatusKeywords() {
	register(api.Keyword{
		Pattern: "station {station:string} sends StatusNotification for connector" +
			" {connectorId:int} with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendStatusNotification,
	})

	register(api.Keyword{
		Pattern:     "the CSMS acknowledges the status within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsAcknowledgesStatus,
		Requirement: requirementStatus,
	})

	register(api.Keyword{
		Pattern:     "connector {connectorId:int} of station {station:string} is in state {state:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        connectorIsInState,
	})
}

func registerHeartbeatKeywords() {
	register(api.Keyword{
		Pattern:     "station {station:string} sends Heartbeat",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendHeartbeat,
	})

	register(api.Keyword{
		Pattern:     "the CSMS responds to the Heartbeat within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsRespondsToHeartbeat,
	})

	register(api.Keyword{
		Pattern:     "the Heartbeat response includes a currentTime in ISO-8601 format",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        heartbeatResponseIncludesCurrentTime,
		Requirement: "OCPP 1.6 section 4.6",
	})
}

func registerAuthorizeKeywords() {
	register(api.Keyword{
		Pattern:     "station {station:string} sends Authorize with idTag {idTag:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendAuthorize,
	})

	register(api.Keyword{
		Pattern: "the CSMS responds to Authorize with idTagInfo.status" +
			" {status:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsRespondsToAuthorize,
	})
}

func registerTransactionKeywords() {
	register(api.Keyword{
		Pattern: "station {station:string} starts a transaction on connector" +
			" {connectorId:int} with idTag {idTag:string} and meterStart {meterStart:int}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendStartTransaction,
	})

	register(api.Keyword{
		Pattern: "the CSMS responds to StartTransaction with idTagInfo.status" +
			" {status:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsRespondsToStartTransaction,
	})

	register(api.Keyword{
		Pattern:     "the StartTransaction response assigns a positive transactionId",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        startTransactionAssignsPositiveTransactionID,
		Requirement: "OCPP 1.6 section 4.8",
	})
}

func registerReserveKeywords() {
	register(api.Keyword{
		Pattern: "the CSMS sends ReserveNow with connectorId {connectorId:int}" +
			" and idTag {idTag:string} to station {station:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesReserveNow,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds with ReserveNow.conf status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsWithReserveNow,
	})

	register(api.Keyword{
		Pattern:     "the CSMS accepts the response without error within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsAcceptsReserveResponse,
		Requirement: requirementReserve,
	})
}

func registerStopTransactionKeywords() {
	register(api.Keyword{
		Pattern: "station {station:string} stops transaction {transactionId:int}" +
			" with meterStop {meterStop:int} and reason {reason:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendStopTransaction,
	})

	register(api.Keyword{
		Pattern:     "the CSMS accepts StopTransaction within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsAcceptsStopTransaction,
	})
}

func registerMeterValuesKeywords() {
	register(api.Keyword{
		Pattern: "station {station:string} sends MeterValues for connector" +
			" {connectorId:int} with sampled value {value:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        sendMeterValues,
	})

	register(api.Keyword{
		Pattern:     "the CSMS acknowledges MeterValues within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsAcknowledgesMeterValues,
	})
}

func registerRemoteStartKeywords() {
	register(api.Keyword{
		Pattern: "the CSMS sends RemoteStartTransaction with connectorId {connectorId:int}" +
			" and idTag {idTag:string} to station {station:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesRemoteStart,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to RemoteStartTransaction with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToRemoteStart,
	})
}

func registerRemoteStopKeywords() {
	register(api.Keyword{
		Pattern: "the CSMS sends RemoteStopTransaction with transactionId {transactionId:int}" +
			csmsSendsSuffix,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesRemoteStop,
	})

	register(api.Keyword{
		Pattern:     "the CSMS sends RemoteStopTransaction for the running transaction" + csmsSendsSuffix,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsSendsRemoteStopForRunningTransaction,
	})

	register(api.Keyword{
		Pattern: "the operator asks the CSMS to send RemoteStopTransaction for the running transaction" +
			" to station {station:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        operatorAsksRemoteStopForRunningTransaction,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to RemoteStopTransaction with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToRemoteStop,
	})
}

func registerResetKeywords() {
	register(api.Keyword{
		Pattern: "the CSMS sends Reset with type {resetType:string}" +
			csmsSendsSuffix,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesReset,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to Reset with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToReset,
	})
}

func registerUnlockKeywords() {
	register(api.Keyword{
		Pattern: "the CSMS sends UnlockConnector with connectorId {connectorId:int}" +
			csmsSendsSuffix,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesUnlockConnector,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to UnlockConnector with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToUnlockConnector,
	})
}

func registerAvailabilityKeywords() {
	register(api.Keyword{
		Pattern: "the CSMS sends ChangeAvailability with connectorId {connectorId:int}" +
			" and type {availType:string} to station {station:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesChangeAvailability,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to ChangeAvailability with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToChangeAvailability,
	})
}

func registerGetConfigurationKeywords() {
	register(api.Keyword{
		Pattern:     "the CSMS sends GetConfiguration to station {station:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesGetConfiguration,
	})

	register(api.Keyword{
		Pattern:     "the CSMS sends GetConfiguration with no key" + csmsSendsSuffix,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsSendsGetConfigurationWithNoKey,
	})

	register(api.Keyword{
		Pattern:     "the CSMS sends GetConfiguration with key {key:string}" + csmsSendsSuffix,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsSendsGetConfigurationWithKey,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to GetConfiguration with key {key:string} and value {value:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToGetConfigurationWithKeyValue,
	})

	register(api.Keyword{
		Pattern: "station {station:string} responds to GetConfiguration" +
			" with {count:int} configuration keys",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsWithGetConfiguration,
	})
}

func registerChangeConfigurationKeywords() {
	register(api.Keyword{
		Pattern: "the CSMS sends ChangeConfiguration with key {key:string}" +
			" and value {value:string} to station {station:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesChangeConfiguration,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to ChangeConfiguration with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToChangeConfiguration,
	})
}

func registerClearCacheKeywords() {
	register(api.Keyword{
		Pattern:     "the CSMS sends ClearCache to station {station:string} within {timeout:duration}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesClearCache,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to ClearCache with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToClearCache,
	})
}

func registerCancelReservationKeywords() {
	register(api.Keyword{
		Pattern: "the CSMS sends CancelReservation with reservationId {reservationId:int}" +
			csmsSendsSuffix,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        csmsEnqueuesCancelReservation,
	})

	register(api.Keyword{
		Pattern:     "station {station:string} responds to CancelReservation with status {status:string}",
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        stationRespondsToCancelReservation,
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
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		register(keyword)
	}
}
