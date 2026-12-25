// SPDX-License-Identifier: MIT

package ocpp201

import (
	"encoding/json"
	"fmt"

	ocpp201json "github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/authorize"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/cancelreservation"
	"github.com/evcorehq/ocpp201messages/certificatesigned"
	"github.com/evcorehq/ocpp201messages/changeavailability"
	"github.com/evcorehq/ocpp201messages/clearcache"
	"github.com/evcorehq/ocpp201messages/clearchargingprofile"
	"github.com/evcorehq/ocpp201messages/cleardisplaymessage"
	"github.com/evcorehq/ocpp201messages/clearedcharginglimit"
	"github.com/evcorehq/ocpp201messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp201messages/costupdated"
	"github.com/evcorehq/ocpp201messages/customerinformation"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	"github.com/evcorehq/ocpp201messages/deletecertificate"
	"github.com/evcorehq/ocpp201messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp201messages/get15118evcertificate"
	"github.com/evcorehq/ocpp201messages/getbasereport"
	"github.com/evcorehq/ocpp201messages/getcertificatestatus"
	"github.com/evcorehq/ocpp201messages/getchargingprofiles"
	"github.com/evcorehq/ocpp201messages/getcompositeschedule"
	"github.com/evcorehq/ocpp201messages/getdisplaymessages"
	"github.com/evcorehq/ocpp201messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp201messages/getlocallistversion"
	"github.com/evcorehq/ocpp201messages/getlog"
	"github.com/evcorehq/ocpp201messages/getmonitoringreport"
	"github.com/evcorehq/ocpp201messages/getreport"
	"github.com/evcorehq/ocpp201messages/gettransactionstatus"
	"github.com/evcorehq/ocpp201messages/getvariables"
	"github.com/evcorehq/ocpp201messages/heartbeat"
	"github.com/evcorehq/ocpp201messages/installcertificate"
	"github.com/evcorehq/ocpp201messages/logstatusnotification"
	"github.com/evcorehq/ocpp201messages/metervalues"
	"github.com/evcorehq/ocpp201messages/notifycharginglimit"
	"github.com/evcorehq/ocpp201messages/notifycustomerinformation"
	"github.com/evcorehq/ocpp201messages/notifydisplaymessages"
	"github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp201messages/notifyevchargingschedule"
	"github.com/evcorehq/ocpp201messages/notifyevent"
	"github.com/evcorehq/ocpp201messages/notifymonitoringreport"
	"github.com/evcorehq/ocpp201messages/notifyreport"
	"github.com/evcorehq/ocpp201messages/publishfirmware"
	"github.com/evcorehq/ocpp201messages/publishfirmwarestatusnotification"
	"github.com/evcorehq/ocpp201messages/reportchargingprofiles"
	"github.com/evcorehq/ocpp201messages/requeststarttransaction"
	"github.com/evcorehq/ocpp201messages/requeststoptransaction"
	"github.com/evcorehq/ocpp201messages/reservationstatusupdate"
	"github.com/evcorehq/ocpp201messages/reservenow"
	"github.com/evcorehq/ocpp201messages/reset"
	"github.com/evcorehq/ocpp201messages/securityeventnotification"
	"github.com/evcorehq/ocpp201messages/sendlocallist"
	"github.com/evcorehq/ocpp201messages/setchargingprofile"
	"github.com/evcorehq/ocpp201messages/setdisplaymessage"
	"github.com/evcorehq/ocpp201messages/setmonitoringbase"
	"github.com/evcorehq/ocpp201messages/setmonitoringlevel"
	"github.com/evcorehq/ocpp201messages/setnetworkprofile"
	"github.com/evcorehq/ocpp201messages/setvariablemonitoring"
	"github.com/evcorehq/ocpp201messages/setvariables"
	"github.com/evcorehq/ocpp201messages/signcertificate"
	"github.com/evcorehq/ocpp201messages/statusnotification"
	"github.com/evcorehq/ocpp201messages/transactionevent"
	"github.com/evcorehq/ocpp201messages/triggermessage"
	"github.com/evcorehq/ocpp201messages/unlockconnector"
	"github.com/evcorehq/ocpp201messages/unpublishfirmware"
	"github.com/evcorehq/ocpp201messages/updatefirmware"

	"github.com/evcorehq/octane/pkg/keywords/ocpp2"
)

// message returns the checks of the Action with the request Q and the
// response S.
func message[Q ocpp201json.RequestPayload, S ocpp201json.ResponsePayload]() ocpp2.Message {
	return ocpp2.Message{Request: checkRequest[Q], Response: checkResponse[S]}
}

// checkRequest is the check of the request Q.
func checkRequest[Q ocpp201json.RequestPayload](payload json.RawMessage) (json.RawMessage, error) {
	value, err := ocpp201json.DecodeRequest[Q](payload)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	return ocpp201json.EncodeRequest(value) //nolint:wrapcheck // the callers name the message
}

// checkResponse is the check of the response S.
func checkResponse[S ocpp201json.ResponsePayload](payload json.RawMessage) (json.RawMessage, error) {
	value, err := ocpp201json.DecodeResponse[S](payload)
	if err != nil {
		return nil, fmt.Errorf("response: %w", err)
	}

	return ocpp201json.EncodeResponse(value) //nolint:wrapcheck // the callers name the message
}

// messages returns every message of OCPP 2.0.1 (Part 2, section 1). The types
// and the rules come from ocpp201messages (ADR 0020, ADR 0029).
func messages() map[string]ocpp2.Message {
	return map[string]ocpp2.Message{
		ocpp201json.ActionAuthorize.String():                         message[authorize.Request, authorize.Response](),
		ocpp201json.ActionBootNotification.String():                  message[bootnotification.Request, bootnotification.Response](),
		ocpp201json.ActionCancelReservation.String():                 message[cancelreservation.Request, cancelreservation.Response](),
		ocpp201json.ActionCertificateSigned.String():                 message[certificatesigned.Request, certificatesigned.Response](),
		ocpp201json.ActionChangeAvailability.String():                message[changeavailability.Request, changeavailability.Response](),
		ocpp201json.ActionClearCache.String():                        message[clearcache.Request, clearcache.Response](),
		ocpp201json.ActionClearChargingProfile.String():              message[clearchargingprofile.Request, clearchargingprofile.Response](),
		ocpp201json.ActionClearDisplayMessage.String():               message[cleardisplaymessage.Request, cleardisplaymessage.Response](),
		ocpp201json.ActionClearVariableMonitoring.String():           message[clearvariablemonitoring.Request, clearvariablemonitoring.Response](),
		ocpp201json.ActionClearedChargingLimit.String():              message[clearedcharginglimit.Request, clearedcharginglimit.Response](),
		ocpp201json.ActionCostUpdated.String():                       message[costupdated.Request, costupdated.Response](),
		ocpp201json.ActionCustomerInformation.String():               message[customerinformation.Request, customerinformation.Response](),
		ocpp201json.ActionDataTransfer.String():                      message[datatransfer.Request, datatransfer.Response](),
		ocpp201json.ActionDeleteCertificate.String():                 message[deletecertificate.Request, deletecertificate.Response](),
		ocpp201json.ActionFirmwareStatusNotification.String():        message[firmwarestatusnotification.Request, firmwarestatusnotification.Response](),
		ocpp201json.ActionGet15118EVCertificate.String():             message[get15118evcertificate.Request, get15118evcertificate.Response](),
		ocpp201json.ActionGetBaseReport.String():                     message[getbasereport.Request, getbasereport.Response](),
		ocpp201json.ActionGetCertificateStatus.String():              message[getcertificatestatus.Request, getcertificatestatus.Response](),
		ocpp201json.ActionGetChargingProfiles.String():               message[getchargingprofiles.Request, getchargingprofiles.Response](),
		ocpp201json.ActionGetCompositeSchedule.String():              message[getcompositeschedule.Request, getcompositeschedule.Response](),
		ocpp201json.ActionGetDisplayMessages.String():                message[getdisplaymessages.Request, getdisplaymessages.Response](),
		ocpp201json.ActionGetInstalledCertificateIds.String():        message[getinstalledcertificateids.Request, getinstalledcertificateids.Response](),
		ocpp201json.ActionGetLocalListVersion.String():               message[getlocallistversion.Request, getlocallistversion.Response](),
		ocpp201json.ActionGetLog.String():                            message[getlog.Request, getlog.Response](),
		ocpp201json.ActionGetMonitoringReport.String():               message[getmonitoringreport.Request, getmonitoringreport.Response](),
		ocpp201json.ActionGetReport.String():                         message[getreport.Request, getreport.Response](),
		ocpp201json.ActionGetTransactionStatus.String():              message[gettransactionstatus.Request, gettransactionstatus.Response](),
		ocpp201json.ActionGetVariables.String():                      message[getvariables.Request, getvariables.Response](),
		ocpp201json.ActionHeartbeat.String():                         message[heartbeat.Request, heartbeat.Response](),
		ocpp201json.ActionInstallCertificate.String():                message[installcertificate.Request, installcertificate.Response](),
		ocpp201json.ActionLogStatusNotification.String():             message[logstatusnotification.Request, logstatusnotification.Response](),
		ocpp201json.ActionMeterValues.String():                       message[metervalues.Request, metervalues.Response](),
		ocpp201json.ActionNotifyChargingLimit.String():               message[notifycharginglimit.Request, notifycharginglimit.Response](),
		ocpp201json.ActionNotifyCustomerInformation.String():         message[notifycustomerinformation.Request, notifycustomerinformation.Response](),
		ocpp201json.ActionNotifyDisplayMessages.String():             message[notifydisplaymessages.Request, notifydisplaymessages.Response](),
		ocpp201json.ActionNotifyEVChargingNeeds.String():             message[notifyevchargingneeds.Request, notifyevchargingneeds.Response](),
		ocpp201json.ActionNotifyEVChargingSchedule.String():          message[notifyevchargingschedule.Request, notifyevchargingschedule.Response](),
		ocpp201json.ActionNotifyEvent.String():                       message[notifyevent.Request, notifyevent.Response](),
		ocpp201json.ActionNotifyMonitoringReport.String():            message[notifymonitoringreport.Request, notifymonitoringreport.Response](),
		ocpp201json.ActionNotifyReport.String():                      message[notifyreport.Request, notifyreport.Response](),
		ocpp201json.ActionPublishFirmware.String():                   message[publishfirmware.Request, publishfirmware.Response](),
		ocpp201json.ActionPublishFirmwareStatusNotification.String(): message[publishfirmwarestatusnotification.Request, publishfirmwarestatusnotification.Response](),
		ocpp201json.ActionReportChargingProfiles.String():            message[reportchargingprofiles.Request, reportchargingprofiles.Response](),
		ocpp201json.ActionRequestStartTransaction.String():           message[requeststarttransaction.Request, requeststarttransaction.Response](),
		ocpp201json.ActionRequestStopTransaction.String():            message[requeststoptransaction.Request, requeststoptransaction.Response](),
		ocpp201json.ActionReservationStatusUpdate.String():           message[reservationstatusupdate.Request, reservationstatusupdate.Response](),
		ocpp201json.ActionReserveNow.String():                        message[reservenow.Request, reservenow.Response](),
		ocpp201json.ActionReset.String():                             message[reset.Request, reset.Response](),
		ocpp201json.ActionSecurityEventNotification.String():         message[securityeventnotification.Request, securityeventnotification.Response](),
		ocpp201json.ActionSendLocalList.String():                     message[sendlocallist.Request, sendlocallist.Response](),
		ocpp201json.ActionSetChargingProfile.String():                message[setchargingprofile.Request, setchargingprofile.Response](),
		ocpp201json.ActionSetDisplayMessage.String():                 message[setdisplaymessage.Request, setdisplaymessage.Response](),
		ocpp201json.ActionSetMonitoringBase.String():                 message[setmonitoringbase.Request, setmonitoringbase.Response](),
		ocpp201json.ActionSetMonitoringLevel.String():                message[setmonitoringlevel.Request, setmonitoringlevel.Response](),
		ocpp201json.ActionSetNetworkProfile.String():                 message[setnetworkprofile.Request, setnetworkprofile.Response](),
		ocpp201json.ActionSetVariableMonitoring.String():             message[setvariablemonitoring.Request, setvariablemonitoring.Response](),
		ocpp201json.ActionSetVariables.String():                      message[setvariables.Request, setvariables.Response](),
		ocpp201json.ActionSignCertificate.String():                   message[signcertificate.Request, signcertificate.Response](),
		ocpp201json.ActionStatusNotification.String():                message[statusnotification.Request, statusnotification.Response](),
		ocpp201json.ActionTransactionEvent.String():                  message[transactionevent.Request, transactionevent.Response](),
		ocpp201json.ActionTriggerMessage.String():                    message[triggermessage.Request, triggermessage.Response](),
		ocpp201json.ActionUnlockConnector.String():                   message[unlockconnector.Request, unlockconnector.Response](),
		ocpp201json.ActionUnpublishFirmware.String():                 message[unpublishfirmware.Request, unpublishfirmware.Response](),
		ocpp201json.ActionUpdateFirmware.String():                    message[updatefirmware.Request, updatefirmware.Response](),
	}
}
