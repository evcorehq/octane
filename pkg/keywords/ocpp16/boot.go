// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// The fixed identity that OCTANE gives in BootNotification.req. Both are
// CiString20Type values (OCPP 1.6 section 6.3).
const (
	bootChargePointVendor = "EVCore"
	bootChargePointModel  = "OCTANE"
)

// errBootNotAccepted is returned by stationIsInRegisteredState when the
// BootNotification.conf status was not "Accepted".
var errBootNotAccepted = errors.New(
	"BootNotification was not accepted by the CSMS; station is not in the registered state",
)

// errNoBootConf is returned by the BootNotification.conf assertion
// keywords when no BootNotification.conf is stashed.
var errNoBootConf = api.MissingStepError(
	"ocpp16: no BootNotification.conf stashed; call the CSMS response keyword first",
)

// sendBootNotification implements:
//
//	station {station:string} sends BootNotification with reason {reason:string}
//
// It builds a BootNotification.req with only its two required fields,
// chargePointVendor and chargePointModel (OCPP 1.6 section 6.3), sends it
// as a CALL frame, and stashes the pending correlation info for the
// subsequent "the CSMS responds with status" step.
//
// The reason parameter does not appear in OCPP 1.6 BootNotification; it is
// used here as a label to distinguish different boot scenarios in step text
// and logs. The actual payload uses fixed required fields.
func sendBootNotification(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	reason := args.String("reason")

	msgID := nextMsgID(state, station, actionBootNotification)

	req, err := newBootNotificationReq()
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: %w", station, err)
	}

	if err := sendRequest(ctx, state, station, msgID, ocpp16json.ActionBootNotification, req); err != nil {
		return err
	}

	state.Stash(pendingKey, &pendingInfo{
		station: station,
		msgID:   msgID,
		action:  actionBootNotification,
	})

	state.Logf(
		"station %q sent BootNotification (reason=%q, msgID=%s)",
		station,
		reason,
		msgID,
	)

	return nil
}

// newBootNotificationReq builds the BootNotification.req that OCTANE sends.
func newBootNotificationReq() (bootnotification.Req, error) {
	vendor, err := ocpp16types.NewCiString20Type(bootChargePointVendor)
	if err != nil {
		return bootnotification.Req{}, fmt.Errorf("chargePointVendor: %w", err)
	}

	model, err := ocpp16types.NewCiString20Type(bootChargePointModel)
	if err != nil {
		return bootnotification.Req{}, fmt.Errorf("chargePointModel: %w", err)
	}

	return bootnotification.NewReq(bootnotification.ReqFields{
		ChargeBoxSerialNumber:   nil,
		ChargePointModel:        model,
		ChargePointSerialNumber: nil,
		ChargePointVendor:       vendor,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterSerialNumber:       nil,
		MeterType:               nil,
	}), nil
}

// csmsRespondsWithStatus implements:
//
//	the CSMS responds with status {status:string} within {timeout:duration}
//
// It waits for the CALLRESULT that answers the pending BootNotification
// CALL, reads it as BootNotification.conf (OCPP 1.6 section 6.4), checks
// the status, and stashes the confirmation for subsequent assertion steps
// (heartbeatInterval, currentTime).
//
// When status is "Accepted" it also records the station as registered.
func csmsRespondsWithStatus(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	expectedStatus := args.String("status")
	timeout := args.Duration("timeout")

	info, ok := popPending(state)
	if !ok {
		return api.MissingStepError(
			"ocpp16: no pending BootNotification; call sendBootNotification first",
		)
	}

	conf, err := expectConfirmation[bootnotification.Conf](
		ctx, state, info.station, info.msgID, ocpp16json.ActionBootNotification, timeout,
	)
	if err != nil {
		return err
	}

	gotStatus := conf.Status().String()

	if gotStatus != expectedStatus {
		return fmt.Errorf(
			"ocpp16: station %q: BootNotification.conf status: want %q, got %q",
			info.station, expectedStatus, gotStatus,
		)
	}

	state.Stash(lastPayloadKey, conf)

	if gotStatus == statusAccepted {
		state.Stash(registeredKey(info.station), true)
	}

	state.Logf(
		"station %q received BootNotification.conf status=%q",
		info.station, gotStatus,
	)

	return nil
}

// stationIsInRegisteredState implements:
//
//	station {station:string} is in the registered state
//
// It checks that a BootNotification with status "Accepted" was received
// during this scenario execution by looking up the registered stash flag.
func stationIsInRegisteredState(
	_ context.Context,
	state api.State,
	args api.Args,
) error {
	handle := args.String("station")

	val, ok := state.Pop(registeredKey(handle))
	if !ok {
		return fmt.Errorf("ocpp16: station %q: %w", handle, errBootNotAccepted)
	}

	// Re-stash so subsequent calls in the same scenario still see the flag.
	state.Stash(registeredKey(handle), val)

	return nil
}

// responseIncludesHeartbeatInterval implements:
//
//	the response includes a heartbeatInterval between {min:int} and {max:int}
//
// It reads the interval of the stashed BootNotification.conf and checks
// that it falls within [min, max]. OCPP 1.6 section 6.4 names the
// heartbeat interval of BootNotification.conf "interval";
// "heartbeatInterval" is the OCPP 2.x name.
func responseIncludesHeartbeatInterval(
	_ context.Context,
	state api.State,
	args api.Args,
) error {
	minInterval := args.Int("min")
	maxInterval := args.Int("max")

	conf, ok := peekConfirmation[bootnotification.Conf](state)
	if !ok {
		return errNoBootConf
	}

	interval := int(conf.Interval().Value())
	if interval < minInterval || interval > maxInterval {
		return fmt.Errorf(
			"ocpp16: BootNotification.conf interval %d not in [%d, %d]",
			interval, minInterval, maxInterval,
		)
	}

	return nil
}

// responseIncludesCurrentTime implements:
//
//	the response includes a currentTime in ISO-8601 format
//
// It checks that a BootNotification.conf is stashed. Its currentTime is a
// required dateTime (OCPP 1.6 section 6.4), and ocpp16json.DecodePayload has
// already checked that it is in ISO 8601 notation (section 3.15).
func responseIncludesCurrentTime(
	_ context.Context,
	state api.State,
	_ api.Args,
) error {
	conf, ok := peekConfirmation[bootnotification.Conf](state)
	if !ok {
		return errNoBootConf
	}

	state.Logf("BootNotification.conf currentTime=%s", conf.CurrentTime())

	return nil
}
