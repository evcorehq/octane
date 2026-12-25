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
)

// check reads a Payload as one message of the specification, and writes it
// again. It returns the violations of the message definition as an error.
type check func(payload json.RawMessage) (json.RawMessage, error)

// checks holds the checks of the two messages of one Action.
type checks struct {
	request  check
	response check
}

// message returns the checks of the Action with the request Q and the
// response S.
func message[Q ocpp201json.RequestPayload, S ocpp201json.ResponsePayload]() checks {
	return checks{
		request: func(payload json.RawMessage) (json.RawMessage, error) {
			value, err := ocpp201json.DecodeRequest[Q](payload)
			if err != nil {
				return nil, fmt.Errorf("request: %w", err)
			}

			return ocpp201json.EncodeRequest(value) //nolint:wrapcheck // the callers name the message
		},
		response: func(payload json.RawMessage) (json.RawMessage, error) {
			value, err := ocpp201json.DecodeResponse[S](payload)
			if err != nil {
				return nil, fmt.Errorf("response: %w", err)
			}

			return ocpp201json.EncodeResponse(value) //nolint:wrapcheck // the callers name the message
		},
	}
}

// catalog holds every message of OCPP 2.0.1 (Part 2, section 1). The types and
// the rules come from ocpp201messages (ADR 0020, ADR 0029).
//
//nolint:gochecknoglobals // a read-only table
var catalog = map[ocpp201json.Action]checks{
	ocpp201json.ActionAuthorize:                         message[authorize.Request, authorize.Response](),
	ocpp201json.ActionBootNotification:                  message[bootnotification.Request, bootnotification.Response](),
	ocpp201json.ActionCancelReservation:                 message[cancelreservation.Request, cancelreservation.Response](),
	ocpp201json.ActionCertificateSigned:                 message[certificatesigned.Request, certificatesigned.Response](),
	ocpp201json.ActionChangeAvailability:                message[changeavailability.Request, changeavailability.Response](),
	ocpp201json.ActionClearCache:                        message[clearcache.Request, clearcache.Response](),
	ocpp201json.ActionClearChargingProfile:              message[clearchargingprofile.Request, clearchargingprofile.Response](),
	ocpp201json.ActionClearDisplayMessage:               message[cleardisplaymessage.Request, cleardisplaymessage.Response](),
	ocpp201json.ActionClearVariableMonitoring:           message[clearvariablemonitoring.Request, clearvariablemonitoring.Response](),
	ocpp201json.ActionClearedChargingLimit:              message[clearedcharginglimit.Request, clearedcharginglimit.Response](),
	ocpp201json.ActionCostUpdated:                       message[costupdated.Request, costupdated.Response](),
	ocpp201json.ActionCustomerInformation:               message[customerinformation.Request, customerinformation.Response](),
	ocpp201json.ActionDataTransfer:                      message[datatransfer.Request, datatransfer.Response](),
	ocpp201json.ActionDeleteCertificate:                 message[deletecertificate.Request, deletecertificate.Response](),
	ocpp201json.ActionFirmwareStatusNotification:        message[firmwarestatusnotification.Request, firmwarestatusnotification.Response](),
	ocpp201json.ActionGet15118EVCertificate:             message[get15118evcertificate.Request, get15118evcertificate.Response](),
	ocpp201json.ActionGetBaseReport:                     message[getbasereport.Request, getbasereport.Response](),
	ocpp201json.ActionGetCertificateStatus:              message[getcertificatestatus.Request, getcertificatestatus.Response](),
	ocpp201json.ActionGetChargingProfiles:               message[getchargingprofiles.Request, getchargingprofiles.Response](),
	ocpp201json.ActionGetCompositeSchedule:              message[getcompositeschedule.Request, getcompositeschedule.Response](),
	ocpp201json.ActionGetDisplayMessages:                message[getdisplaymessages.Request, getdisplaymessages.Response](),
	ocpp201json.ActionGetInstalledCertificateIds:        message[getinstalledcertificateids.Request, getinstalledcertificateids.Response](),
	ocpp201json.ActionGetLocalListVersion:               message[getlocallistversion.Request, getlocallistversion.Response](),
	ocpp201json.ActionGetLog:                            message[getlog.Request, getlog.Response](),
	ocpp201json.ActionGetMonitoringReport:               message[getmonitoringreport.Request, getmonitoringreport.Response](),
	ocpp201json.ActionGetReport:                         message[getreport.Request, getreport.Response](),
	ocpp201json.ActionGetTransactionStatus:              message[gettransactionstatus.Request, gettransactionstatus.Response](),
	ocpp201json.ActionGetVariables:                      message[getvariables.Request, getvariables.Response](),
	ocpp201json.ActionHeartbeat:                         message[heartbeat.Request, heartbeat.Response](),
	ocpp201json.ActionInstallCertificate:                message[installcertificate.Request, installcertificate.Response](),
	ocpp201json.ActionLogStatusNotification:             message[logstatusnotification.Request, logstatusnotification.Response](),
	ocpp201json.ActionMeterValues:                       message[metervalues.Request, metervalues.Response](),
	ocpp201json.ActionNotifyChargingLimit:               message[notifycharginglimit.Request, notifycharginglimit.Response](),
	ocpp201json.ActionNotifyCustomerInformation:         message[notifycustomerinformation.Request, notifycustomerinformation.Response](),
	ocpp201json.ActionNotifyDisplayMessages:             message[notifydisplaymessages.Request, notifydisplaymessages.Response](),
	ocpp201json.ActionNotifyEVChargingNeeds:             message[notifyevchargingneeds.Request, notifyevchargingneeds.Response](),
	ocpp201json.ActionNotifyEVChargingSchedule:          message[notifyevchargingschedule.Request, notifyevchargingschedule.Response](),
	ocpp201json.ActionNotifyEvent:                       message[notifyevent.Request, notifyevent.Response](),
	ocpp201json.ActionNotifyMonitoringReport:            message[notifymonitoringreport.Request, notifymonitoringreport.Response](),
	ocpp201json.ActionNotifyReport:                      message[notifyreport.Request, notifyreport.Response](),
	ocpp201json.ActionPublishFirmware:                   message[publishfirmware.Request, publishfirmware.Response](),
	ocpp201json.ActionPublishFirmwareStatusNotification: message[publishfirmwarestatusnotification.Request, publishfirmwarestatusnotification.Response](),
	ocpp201json.ActionReportChargingProfiles:            message[reportchargingprofiles.Request, reportchargingprofiles.Response](),
	ocpp201json.ActionRequestStartTransaction:           message[requeststarttransaction.Request, requeststarttransaction.Response](),
	ocpp201json.ActionRequestStopTransaction:            message[requeststoptransaction.Request, requeststoptransaction.Response](),
	ocpp201json.ActionReservationStatusUpdate:           message[reservationstatusupdate.Request, reservationstatusupdate.Response](),
	ocpp201json.ActionReserveNow:                        message[reservenow.Request, reservenow.Response](),
	ocpp201json.ActionReset:                             message[reset.Request, reset.Response](),
	ocpp201json.ActionSecurityEventNotification:         message[securityeventnotification.Request, securityeventnotification.Response](),
	ocpp201json.ActionSendLocalList:                     message[sendlocallist.Request, sendlocallist.Response](),
	ocpp201json.ActionSetChargingProfile:                message[setchargingprofile.Request, setchargingprofile.Response](),
	ocpp201json.ActionSetDisplayMessage:                 message[setdisplaymessage.Request, setdisplaymessage.Response](),
	ocpp201json.ActionSetMonitoringBase:                 message[setmonitoringbase.Request, setmonitoringbase.Response](),
	ocpp201json.ActionSetMonitoringLevel:                message[setmonitoringlevel.Request, setmonitoringlevel.Response](),
	ocpp201json.ActionSetNetworkProfile:                 message[setnetworkprofile.Request, setnetworkprofile.Response](),
	ocpp201json.ActionSetVariableMonitoring:             message[setvariablemonitoring.Request, setvariablemonitoring.Response](),
	ocpp201json.ActionSetVariables:                      message[setvariables.Request, setvariables.Response](),
	ocpp201json.ActionSignCertificate:                   message[signcertificate.Request, signcertificate.Response](),
	ocpp201json.ActionStatusNotification:                message[statusnotification.Request, statusnotification.Response](),
	ocpp201json.ActionTransactionEvent:                  message[transactionevent.Request, transactionevent.Response](),
	ocpp201json.ActionTriggerMessage:                    message[triggermessage.Request, triggermessage.Response](),
	ocpp201json.ActionUnlockConnector:                   message[unlockconnector.Request, unlockconnector.Response](),
	ocpp201json.ActionUnpublishFirmware:                 message[unpublishfirmware.Request, unpublishfirmware.Response](),
	ocpp201json.ActionUpdateFirmware:                    message[updatefirmware.Request, updatefirmware.Response](),
}

// checksOf returns the checks of action.
func checksOf(action string) (checks, error) {
	found, ok := catalog[ocpp201json.Action(action)]
	if !ok {
		return checks{}, fmt.Errorf("%w: %q", errUnknownAction, action)
	}

	return found, nil
}
