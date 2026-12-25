// SPDX-License-Identifier: MIT

package ocpp21

import (
	"encoding/json"
	"fmt"

	ocpp21json "github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/adjustperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/afrrsignal"
	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/batteryswap"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/cancelreservation"
	"github.com/evcorehq/ocpp21messages/certificatesigned"
	"github.com/evcorehq/ocpp21messages/changeavailability"
	"github.com/evcorehq/ocpp21messages/changetransactiontariff"
	"github.com/evcorehq/ocpp21messages/clearcache"
	"github.com/evcorehq/ocpp21messages/clearchargingprofile"
	"github.com/evcorehq/ocpp21messages/cleardercontrol"
	"github.com/evcorehq/ocpp21messages/cleardisplaymessage"
	"github.com/evcorehq/ocpp21messages/clearedcharginglimit"
	"github.com/evcorehq/ocpp21messages/cleartariffs"
	"github.com/evcorehq/ocpp21messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/closeperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/costupdated"
	"github.com/evcorehq/ocpp21messages/customerinformation"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/deletecertificate"
	"github.com/evcorehq/ocpp21messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/getbasereport"
	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
	"github.com/evcorehq/ocpp21messages/getchargingprofiles"
	"github.com/evcorehq/ocpp21messages/getcompositeschedule"
	"github.com/evcorehq/ocpp21messages/getdercontrol"
	"github.com/evcorehq/ocpp21messages/getdisplaymessages"
	"github.com/evcorehq/ocpp21messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp21messages/getlocallistversion"
	"github.com/evcorehq/ocpp21messages/getlog"
	"github.com/evcorehq/ocpp21messages/getmonitoringreport"
	"github.com/evcorehq/ocpp21messages/getperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/getreport"
	"github.com/evcorehq/ocpp21messages/gettariffs"
	"github.com/evcorehq/ocpp21messages/gettransactionstatus"
	"github.com/evcorehq/ocpp21messages/getvariables"
	"github.com/evcorehq/ocpp21messages/heartbeat"
	"github.com/evcorehq/ocpp21messages/installcertificate"
	"github.com/evcorehq/ocpp21messages/logstatusnotification"
	"github.com/evcorehq/ocpp21messages/metervalues"
	"github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer"
	"github.com/evcorehq/ocpp21messages/notifycharginglimit"
	"github.com/evcorehq/ocpp21messages/notifycustomerinformation"
	"github.com/evcorehq/ocpp21messages/notifyderalarm"
	"github.com/evcorehq/ocpp21messages/notifyderstartstop"
	"github.com/evcorehq/ocpp21messages/notifydisplaymessages"
	"github.com/evcorehq/ocpp21messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp21messages/notifyevchargingschedule"
	"github.com/evcorehq/ocpp21messages/notifyevent"
	"github.com/evcorehq/ocpp21messages/notifymonitoringreport"
	"github.com/evcorehq/ocpp21messages/notifyperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/notifyprioritycharging"
	"github.com/evcorehq/ocpp21messages/notifyreport"
	"github.com/evcorehq/ocpp21messages/notifysettlement"
	"github.com/evcorehq/ocpp21messages/notifywebpaymentstarted"
	"github.com/evcorehq/ocpp21messages/openperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/publishfirmware"
	"github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification"
	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
	"github.com/evcorehq/ocpp21messages/reportchargingprofiles"
	"github.com/evcorehq/ocpp21messages/reportdercontrol"
	"github.com/evcorehq/ocpp21messages/requestbatteryswap"
	"github.com/evcorehq/ocpp21messages/requeststarttransaction"
	"github.com/evcorehq/ocpp21messages/requeststoptransaction"
	"github.com/evcorehq/ocpp21messages/reservationstatusupdate"
	"github.com/evcorehq/ocpp21messages/reservenow"
	"github.com/evcorehq/ocpp21messages/reset"
	"github.com/evcorehq/ocpp21messages/securityeventnotification"
	"github.com/evcorehq/ocpp21messages/sendlocallist"
	"github.com/evcorehq/ocpp21messages/setchargingprofile"
	"github.com/evcorehq/ocpp21messages/setdefaulttariff"
	"github.com/evcorehq/ocpp21messages/setdercontrol"
	"github.com/evcorehq/ocpp21messages/setdisplaymessage"
	"github.com/evcorehq/ocpp21messages/setmonitoringbase"
	"github.com/evcorehq/ocpp21messages/setmonitoringlevel"
	"github.com/evcorehq/ocpp21messages/setnetworkprofile"
	"github.com/evcorehq/ocpp21messages/setvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/setvariables"
	"github.com/evcorehq/ocpp21messages/signcertificate"
	"github.com/evcorehq/ocpp21messages/statusnotification"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	"github.com/evcorehq/ocpp21messages/triggermessage"
	"github.com/evcorehq/ocpp21messages/unlockconnector"
	"github.com/evcorehq/ocpp21messages/unpublishfirmware"
	"github.com/evcorehq/ocpp21messages/updatedynamicschedule"
	"github.com/evcorehq/ocpp21messages/updatefirmware"
	"github.com/evcorehq/ocpp21messages/useprioritycharging"
	"github.com/evcorehq/ocpp21messages/vatnumbervalidation"

	"github.com/evcorehq/octane/pkg/keywords/ocpp2"
)

// message returns the checks of the Action with the request Q and the
// response S.
func message[Q ocpp21json.RequestPayload, S ocpp21json.ResponsePayload]() ocpp2.Message {
	return ocpp2.Message{Request: checkRequest[Q], Response: checkResponse[S]}
}

// checkRequest is the check of the request Q.
func checkRequest[Q ocpp21json.RequestPayload](payload json.RawMessage) (json.RawMessage, error) {
	value, err := ocpp21json.DecodeRequest[Q](payload)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	return ocpp21json.EncodeRequest(value) //nolint:wrapcheck // the callers name the message
}

// checkResponse is the check of the response S.
func checkResponse[S ocpp21json.ResponsePayload](payload json.RawMessage) (json.RawMessage, error) {
	value, err := ocpp21json.DecodeResponse[S](payload)
	if err != nil {
		return nil, fmt.Errorf("response: %w", err)
	}

	return ocpp21json.EncodeResponse(value) //nolint:wrapcheck // the callers name the message
}

// messages returns every message of OCPP 2.1 (Part 2, section 1). The types and
// the rules come from ocpp21messages (ADR 0020, ADR 0030).
//
//nolint:funlen // one line for each message
func messages() map[string]ocpp2.Message {
	return map[string]ocpp2.Message{
		ocpp21json.ActionAdjustPeriodicEventStream.String():   message[adjustperiodiceventstream.Request, adjustperiodiceventstream.Response](),
		ocpp21json.ActionAFRRSignal.String():                  message[afrrsignal.Request, afrrsignal.Response](),
		ocpp21json.ActionAuthorize.String():                   message[authorize.Request, authorize.Response](),
		ocpp21json.ActionBatterySwap.String():                 message[batteryswap.Request, batteryswap.Response](),
		ocpp21json.ActionBootNotification.String():            message[bootnotification.Request, bootnotification.Response](),
		ocpp21json.ActionCancelReservation.String():           message[cancelreservation.Request, cancelreservation.Response](),
		ocpp21json.ActionCertificateSigned.String():           message[certificatesigned.Request, certificatesigned.Response](),
		ocpp21json.ActionChangeAvailability.String():          message[changeavailability.Request, changeavailability.Response](),
		ocpp21json.ActionChangeTransactionTariff.String():     message[changetransactiontariff.Request, changetransactiontariff.Response](),
		ocpp21json.ActionClearCache.String():                  message[clearcache.Request, clearcache.Response](),
		ocpp21json.ActionClearChargingProfile.String():        message[clearchargingprofile.Request, clearchargingprofile.Response](),
		ocpp21json.ActionClearDERControl.String():             message[cleardercontrol.Request, cleardercontrol.Response](),
		ocpp21json.ActionClearDisplayMessage.String():         message[cleardisplaymessage.Request, cleardisplaymessage.Response](),
		ocpp21json.ActionClearedChargingLimit.String():        message[clearedcharginglimit.Request, clearedcharginglimit.Response](),
		ocpp21json.ActionClearTariffs.String():                message[cleartariffs.Request, cleartariffs.Response](),
		ocpp21json.ActionClearVariableMonitoring.String():     message[clearvariablemonitoring.Request, clearvariablemonitoring.Response](),
		ocpp21json.ActionClosePeriodicEventStream.String():    message[closeperiodiceventstream.Request, closeperiodiceventstream.Response](),
		ocpp21json.ActionCostUpdated.String():                 message[costupdated.Request, costupdated.Response](),
		ocpp21json.ActionCustomerInformation.String():         message[customerinformation.Request, customerinformation.Response](),
		ocpp21json.ActionDataTransfer.String():                message[datatransfer.Request, datatransfer.Response](),
		ocpp21json.ActionDeleteCertificate.String():           message[deletecertificate.Request, deletecertificate.Response](),
		ocpp21json.ActionFirmwareStatusNotification.String():  message[firmwarestatusnotification.Request, firmwarestatusnotification.Response](),
		ocpp21json.ActionGet15118EVCertificate.String():       message[get15118evcertificate.Request, get15118evcertificate.Response](),
		ocpp21json.ActionGetBaseReport.String():               message[getbasereport.Request, getbasereport.Response](),
		ocpp21json.ActionGetCertificateChainStatus.String():   message[getcertificatechainstatus.Request, getcertificatechainstatus.Response](),
		ocpp21json.ActionGetCertificateStatus.String():        message[getcertificatestatus.Request, getcertificatestatus.Response](),
		ocpp21json.ActionGetChargingProfiles.String():         message[getchargingprofiles.Request, getchargingprofiles.Response](),
		ocpp21json.ActionGetCompositeSchedule.String():        message[getcompositeschedule.Request, getcompositeschedule.Response](),
		ocpp21json.ActionGetDERControl.String():               message[getdercontrol.Request, getdercontrol.Response](),
		ocpp21json.ActionGetDisplayMessages.String():          message[getdisplaymessages.Request, getdisplaymessages.Response](),
		ocpp21json.ActionGetInstalledCertificateIds.String():  message[getinstalledcertificateids.Request, getinstalledcertificateids.Response](),
		ocpp21json.ActionGetLocalListVersion.String():         message[getlocallistversion.Request, getlocallistversion.Response](),
		ocpp21json.ActionGetLog.String():                      message[getlog.Request, getlog.Response](),
		ocpp21json.ActionGetMonitoringReport.String():         message[getmonitoringreport.Request, getmonitoringreport.Response](),
		ocpp21json.ActionGetPeriodicEventStream.String():      message[getperiodiceventstream.Request, getperiodiceventstream.Response](),
		ocpp21json.ActionGetReport.String():                   message[getreport.Request, getreport.Response](),
		ocpp21json.ActionGetTariffs.String():                  message[gettariffs.Request, gettariffs.Response](),
		ocpp21json.ActionGetTransactionStatus.String():        message[gettransactionstatus.Request, gettransactionstatus.Response](),
		ocpp21json.ActionGetVariables.String():                message[getvariables.Request, getvariables.Response](),
		ocpp21json.ActionHeartbeat.String():                   message[heartbeat.Request, heartbeat.Response](),
		ocpp21json.ActionInstallCertificate.String():          message[installcertificate.Request, installcertificate.Response](),
		ocpp21json.ActionLogStatusNotification.String():       message[logstatusnotification.Request, logstatusnotification.Response](),
		ocpp21json.ActionMeterValues.String():                 message[metervalues.Request, metervalues.Response](),
		ocpp21json.ActionNotifyAllowedEnergyTransfer.String(): message[notifyallowedenergytransfer.Request, notifyallowedenergytransfer.Response](),
		ocpp21json.ActionNotifyChargingLimit.String():         message[notifycharginglimit.Request, notifycharginglimit.Response](),
		ocpp21json.ActionNotifyCustomerInformation.String():   message[notifycustomerinformation.Request, notifycustomerinformation.Response](),
		ocpp21json.ActionNotifyDERAlarm.String():              message[notifyderalarm.Request, notifyderalarm.Response](),
		ocpp21json.ActionNotifyDERStartStop.String():          message[notifyderstartstop.Request, notifyderstartstop.Response](),
		ocpp21json.ActionNotifyDisplayMessages.String():       message[notifydisplaymessages.Request, notifydisplaymessages.Response](),
		ocpp21json.ActionNotifyEVChargingNeeds.String():       message[notifyevchargingneeds.Request, notifyevchargingneeds.Response](),
		ocpp21json.ActionNotifyEVChargingSchedule.String():    message[notifyevchargingschedule.Request, notifyevchargingschedule.Response](),
		ocpp21json.ActionNotifyEvent.String():                 message[notifyevent.Request, notifyevent.Response](),
		ocpp21json.ActionNotifyMonitoringReport.String():      message[notifymonitoringreport.Request, notifymonitoringreport.Response](),
		ocpp21json.ActionNotifyPeriodicEventStream.String(): {
			Request: checkRequest[notifyperiodiceventstream.Request], Response: nil, // a SEND
		},
		ocpp21json.ActionNotifyPriorityCharging.String():            message[notifyprioritycharging.Request, notifyprioritycharging.Response](),
		ocpp21json.ActionNotifyReport.String():                      message[notifyreport.Request, notifyreport.Response](),
		ocpp21json.ActionNotifySettlement.String():                  message[notifysettlement.Request, notifysettlement.Response](),
		ocpp21json.ActionNotifyWebPaymentStarted.String():           message[notifywebpaymentstarted.Request, notifywebpaymentstarted.Response](),
		ocpp21json.ActionOpenPeriodicEventStream.String():           message[openperiodiceventstream.Request, openperiodiceventstream.Response](),
		ocpp21json.ActionPublishFirmware.String():                   message[publishfirmware.Request, publishfirmware.Response](),
		ocpp21json.ActionPublishFirmwareStatusNotification.String(): message[publishfirmwarestatusnotification.Request, publishfirmwarestatusnotification.Response](),
		ocpp21json.ActionPullDynamicScheduleUpdate.String():         message[pulldynamicscheduleupdate.Request, pulldynamicscheduleupdate.Response](),
		ocpp21json.ActionReportChargingProfiles.String():            message[reportchargingprofiles.Request, reportchargingprofiles.Response](),
		ocpp21json.ActionReportDERControl.String():                  message[reportdercontrol.Request, reportdercontrol.Response](),
		ocpp21json.ActionRequestBatterySwap.String():                message[requestbatteryswap.Request, requestbatteryswap.Response](),
		ocpp21json.ActionRequestStartTransaction.String():           message[requeststarttransaction.Request, requeststarttransaction.Response](),
		ocpp21json.ActionRequestStopTransaction.String():            message[requeststoptransaction.Request, requeststoptransaction.Response](),
		ocpp21json.ActionReservationStatusUpdate.String():           message[reservationstatusupdate.Request, reservationstatusupdate.Response](),
		ocpp21json.ActionReserveNow.String():                        message[reservenow.Request, reservenow.Response](),
		ocpp21json.ActionReset.String():                             message[reset.Request, reset.Response](),
		ocpp21json.ActionSecurityEventNotification.String():         message[securityeventnotification.Request, securityeventnotification.Response](),
		ocpp21json.ActionSendLocalList.String():                     message[sendlocallist.Request, sendlocallist.Response](),
		ocpp21json.ActionSetChargingProfile.String():                message[setchargingprofile.Request, setchargingprofile.Response](),
		ocpp21json.ActionSetDefaultTariff.String():                  message[setdefaulttariff.Request, setdefaulttariff.Response](),
		ocpp21json.ActionSetDERControl.String():                     message[setdercontrol.Request, setdercontrol.Response](),
		ocpp21json.ActionSetDisplayMessage.String():                 message[setdisplaymessage.Request, setdisplaymessage.Response](),
		ocpp21json.ActionSetMonitoringBase.String():                 message[setmonitoringbase.Request, setmonitoringbase.Response](),
		ocpp21json.ActionSetMonitoringLevel.String():                message[setmonitoringlevel.Request, setmonitoringlevel.Response](),
		ocpp21json.ActionSetNetworkProfile.String():                 message[setnetworkprofile.Request, setnetworkprofile.Response](),
		ocpp21json.ActionSetVariableMonitoring.String():             message[setvariablemonitoring.Request, setvariablemonitoring.Response](),
		ocpp21json.ActionSetVariables.String():                      message[setvariables.Request, setvariables.Response](),
		ocpp21json.ActionSignCertificate.String():                   message[signcertificate.Request, signcertificate.Response](),
		ocpp21json.ActionStatusNotification.String():                message[statusnotification.Request, statusnotification.Response](),
		ocpp21json.ActionTransactionEvent.String():                  message[transactionevent.Request, transactionevent.Response](),
		ocpp21json.ActionTriggerMessage.String():                    message[triggermessage.Request, triggermessage.Response](),
		ocpp21json.ActionUnlockConnector.String():                   message[unlockconnector.Request, unlockconnector.Response](),
		ocpp21json.ActionUnpublishFirmware.String():                 message[unpublishfirmware.Request, unpublishfirmware.Response](),
		ocpp21json.ActionUpdateDynamicSchedule.String():             message[updatedynamicschedule.Request, updatedynamicschedule.Response](),
		ocpp21json.ActionUpdateFirmware.String():                    message[updatefirmware.Request, updatefirmware.Response](),
		ocpp21json.ActionUsePriorityCharging.String():               message[useprioritycharging.Request, useprioritycharging.Response](),
		ocpp21json.ActionVatNumberValidation.String():               message[vatnumbervalidation.Request, vatnumbervalidation.Response](),
	}
}
