// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	"github.com/evcorehq/ocpp16messages/reservenow"
	"github.com/evcorehq/ocpp16messages/reset"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// harmlessAnswer reads the Payload of a Call that no step expects, and returns
// the Payload of its answer. A request that breaks its message definition is
// an error.
type harmlessAnswer func(request json.RawMessage) (json.RawMessage, error)

// harmlessAnswers returns the answer to each Call that a CSMS can send (OCPP
// 1.6 chapter 5 and the Security Whitepaper), when no step expects it (ADR
// 0036). The answer refuses a command, and has nothing to tell to a question,
// so the station stays as it is.
//
//nolint:exhaustive,funlen // one entry for each message of a CSMS
func harmlessAnswers() map[ocpp16json.Action]harmlessAnswer {
	return map[ocpp16json.Action]harmlessAnswer{
		ocpp16json.ActionCancelReservation: answer(func(cancelreservation.Req) (cancelreservation.Conf, error) {
			return cancelreservation.NewConf(
				cancelreservation.ConfFields{Status: ocpp16types.CancelReservationStatusRejected},
			)
		}),
		ocpp16json.ActionCertificateSigned: answer(func(certificatesigned.Req) (certificatesigned.Conf, error) {
			return certificatesigned.NewConf(
				certificatesigned.ConfFields{Status: ocpp16types.CertificateSignedStatusEnumTypeRejected},
			)
		}),
		ocpp16json.ActionChangeAvailability: answer(func(changeavailability.Req) (changeavailability.Conf, error) {
			return changeavailability.NewConf(
				changeavailability.ConfFields{Status: ocpp16types.AvailabilityStatusRejected},
			)
		}),
		ocpp16json.ActionChangeConfiguration: answer(func(changeconfiguration.Req) (changeconfiguration.Conf, error) {
			return changeconfiguration.NewConf(
				changeconfiguration.ConfFields{Status: ocpp16types.ConfigurationStatusRejected},
			)
		}),
		ocpp16json.ActionClearCache: answer(func(clearcache.Req) (clearcache.Conf, error) {
			return clearcache.NewConf(clearcache.ConfFields{Status: ocpp16types.ClearCacheStatusRejected})
		}),
		ocpp16json.ActionClearChargingProfile: answer(
			func(clearchargingprofile.Req) (clearchargingprofile.Conf, error) {
				return clearchargingprofile.NewConf(
					clearchargingprofile.ConfFields{Status: ocpp16types.ClearChargingProfileStatusUnknown},
				)
			},
		),
		ocpp16json.ActionDataTransfer: answer(func(datatransfer.Req) (datatransfer.Conf, error) {
			return datatransfer.NewConf(
				datatransfer.ConfFields{Status: ocpp16types.DataTransferStatusUnknownVendorId, Data: nil},
			)
		}),
		ocpp16json.ActionDeleteCertificate: answer(func(deletecertificate.Req) (deletecertificate.Conf, error) {
			return deletecertificate.NewConf(
				deletecertificate.ConfFields{Status: ocpp16types.DeleteCertificateStatusEnumTypeNotFound},
			)
		}),
		ocpp16json.ActionExtendedTriggerMessage: answer(
			func(extendedtriggermessage.Req) (extendedtriggermessage.Conf, error) {
				return extendedtriggermessage.NewConf(
					extendedtriggermessage.ConfFields{Status: ocpp16types.TriggerMessageStatusEnumTypeRejected},
				)
			},
		),
		ocpp16json.ActionGetCompositeSchedule: answer(
			func(getcompositeschedule.Req) (getcompositeschedule.Conf, error) {
				return getcompositeschedule.NewConf(
					getcompositeschedule.ConfFields{
						Status:           ocpp16types.GetCompositeScheduleStatusRejected,
						ConnectorId:      nil,
						ScheduleStart:    nil,
						ChargingSchedule: nil,
					},
				)
			},
		),
		ocpp16json.ActionGetConfiguration: answer(func(req getconfiguration.Req) (getconfiguration.Conf, error) {
			return getconfiguration.NewConf(
				getconfiguration.ConfFields{ConfigurationKey: nil, UnknownKey: req.Key()},
			), nil
		}),
		// No file name: the station has no diagnostics (section 6.26).
		ocpp16json.ActionGetDiagnostics: answer(func(getdiagnostics.Req) (getdiagnostics.Conf, error) {
			return getdiagnostics.NewConf(getdiagnostics.ConfFields{FileName: nil}), nil
		}),
		ocpp16json.ActionGetInstalledCertificateIds: answer(
			func(getinstalledcertificateids.Req) (getinstalledcertificateids.Conf, error) {
				return getinstalledcertificateids.NewConf(
					getinstalledcertificateids.ConfFields{
						Status:              ocpp16types.GetInstalledCertificateStatusEnumTypeNotFound,
						CertificateHashData: nil,
					},
				)
			},
		),
		// Version 0: the local list is empty (section 5.10).
		ocpp16json.ActionGetLocalListVersion: answer(func(getlocallistversion.Req) (getlocallistversion.Conf, error) {
			version, err := newInteger("listVersion", 0)

			return getlocallistversion.NewConf(getlocallistversion.ConfFields{ListVersion: version}), err
		}),
		ocpp16json.ActionGetLog: answer(func(getlog.Req) (getlog.Conf, error) {
			return getlog.NewConf(getlog.ConfFields{Status: ocpp16types.LogStatusEnumTypeRejected, Filename: nil})
		}),
		ocpp16json.ActionInstallCertificate: answer(func(installcertificate.Req) (installcertificate.Conf, error) {
			return installcertificate.NewConf(
				installcertificate.ConfFields{Status: ocpp16types.CertificateStatusEnumTypeRejected},
			)
		}),
		ocpp16json.ActionRemoteStartTransaction: answer(
			func(remotestarttransaction.Req) (remotestarttransaction.Conf, error) {
				return remotestarttransaction.NewConf(
					remotestarttransaction.ConfFields{Status: ocpp16types.RemoteStartStopStatusRejected},
				)
			},
		),
		ocpp16json.ActionRemoteStopTransaction: answer(
			func(remotestoptransaction.Req) (remotestoptransaction.Conf, error) {
				return remotestoptransaction.NewConf(
					remotestoptransaction.ConfFields{Status: ocpp16types.RemoteStartStopStatusRejected},
				)
			},
		),
		ocpp16json.ActionReserveNow: answer(func(reservenow.Req) (reservenow.Conf, error) {
			return reservenow.NewConf(reservenow.ConfFields{Status: ocpp16types.ReservationStatusRejected})
		}),
		ocpp16json.ActionReset: answer(func(reset.Req) (reset.Conf, error) {
			return reset.NewConf(reset.ConfFields{Status: ocpp16types.ResetStatusRejected})
		}),
		ocpp16json.ActionSendLocalList: answer(func(sendlocallist.Req) (sendlocallist.Conf, error) {
			return sendlocallist.NewConf(sendlocallist.ConfFields{Status: ocpp16types.UpdateStatusFailed})
		}),
		ocpp16json.ActionSetChargingProfile: answer(func(setchargingprofile.Req) (setchargingprofile.Conf, error) {
			return setchargingprofile.NewConf(
				setchargingprofile.ConfFields{Status: ocpp16types.ChargingProfileStatusRejected},
			)
		}),
		ocpp16json.ActionSignedUpdateFirmware: answer(
			func(signedupdatefirmware.Req) (signedupdatefirmware.Conf, error) {
				return signedupdatefirmware.NewConf(
					signedupdatefirmware.ConfFields{Status: ocpp16types.UpdateFirmwareStatusEnumTypeRejected},
				)
			},
		),
		ocpp16json.ActionTriggerMessage: answer(func(triggermessage.Req) (triggermessage.Conf, error) {
			return triggermessage.NewConf(triggermessage.ConfFields{Status: ocpp16types.TriggerMessageStatusRejected})
		}),
		ocpp16json.ActionUnlockConnector: answer(func(unlockconnector.Req) (unlockconnector.Conf, error) {
			return unlockconnector.NewConf(unlockconnector.ConfFields{Status: ocpp16types.UnlockStatusUnlockFailed})
		}),
		// UpdateFirmware.conf has no field, so it cannot refuse (section 6.56).
		ocpp16json.ActionUpdateFirmware: answer(func(updatefirmware.Req) (updatefirmware.Conf, error) {
			return updatefirmware.NewConf(), nil
		}),
	}
}

// answer returns the harmlessAnswer for the request Q, which newConf answers.
func answer[Q, S ocpp16json.Payload](newConf func(Q) (S, error)) harmlessAnswer {
	return func(request json.RawMessage) (json.RawMessage, error) {
		req, err := ocpp16json.DecodePayload[Q](request)
		if err != nil {
			return nil, fmt.Errorf("the request is not valid: %w", err)
		}

		conf, err := newConf(req)
		if err != nil {
			return nil, err
		}

		return ocpp16json.EncodePayload(conf) //nolint:wrapcheck // the caller names the message
	}
}

// answerUnexpected answers call, which no step expects. It returns an error for a
// Call that breaks its message definition, or that a CSMS does not send.
func answerUnexpected(ctx context.Context, state api.State, station string, call ocpp16json.Call) error {
	payload, err := harmlessPayload(station, call)
	if err != nil {
		return err
	}

	if err := sendResult(ctx, state, station, call.UniqueId(), call.Action(), payload); err != nil {
		return fmt.Errorf("answer to %s, which no step expects: %w", call.Action(), err)
	}

	state.Logf("station %q answered %s, which no step expected, with %s", station, call.Action(), payload)

	return nil
}

// harmlessPayload returns the Payload of the answer to call.
func harmlessPayload(station string, call ocpp16json.Call) (json.RawMessage, error) {
	harmless, ok := harmlessAnswers()[call.Action()]
	if !ok {
		return nil, &api.RequirementError{Requirement: sectionFrame, Err: fmt.Errorf(
			"ocpp16: station %q: the CSMS sent %q, which a CSMS does not send", station, call.Action(),
		)}
	}

	payload, err := harmless(call.Payload())
	if err != nil {
		return nil, brokenRequest(
			call.Action(), fmt.Errorf("ocpp16: station %q: %s.req: %w", station, call.Action(), err),
		)
	}

	return payload, nil
}

// nameAnswered adds to err the Calls that the station answered while it waited.
func nameAnswered(err error, answered []string) error {
	if len(answered) == 0 {
		return err
	}

	return fmt.Errorf("%w; the CSMS sent only: %s", err, strings.Join(answered, ", "))
}
