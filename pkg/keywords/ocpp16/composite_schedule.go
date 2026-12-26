// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// errNoCompositeRequest is returned when the station has no
// GetCompositeSchedule.req to answer.
var errNoCompositeRequest = api.MissingStepError("ocpp16: the station received no GetCompositeSchedule.req")

func registerCompositeScheduleKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "the CSMS sends GetCompositeSchedule with duration {duration:int}" +
				" and chargingRateUnit {chargingRateUnit:string} for connector {connectorId:int}" + csmsSendsSuffix,
			Func: csmsSendsGetCompositeSchedule,
		},
		{
			Pattern: "station {station:string} responds to GetCompositeSchedule with limit {limit:string}",
			Func:    stationRespondsWithCompositeSchedule,
		},
	} {
		registerKeyword(keyword)
	}
}

// csmsSendsGetCompositeSchedule implements:
//
//	the CSMS sends GetCompositeSchedule with duration {duration:int} and chargingRateUnit {chargingRateUnit:string} for connector {connectorId:int} to station {station:string} within {timeout:duration}
//
// It waits for a GetCompositeSchedule CALL, reads it as
// GetCompositeSchedule.req (OCPP 1.6 section 6.21), and checks its three
// fields. It stashes the uniqueID and the request for the response keyword.
func csmsSendsGetCompositeSchedule(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	req, err := receiveCSMSRequest[getcompositeschedule.Req](
		ctx, state, station, ocpp16json.ActionGetCompositeSchedule, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	unit := "none"
	if req.ChargingRateUnit() != nil {
		unit = string(*req.ChargingRateUnit())
	}

	const fields = "connectorId=%v duration=%v chargingRateUnit=%v"

	want := fmt.Sprintf(fields, args.Int(fieldConnectorID), args.Int(fieldDuration), args.String("chargingRateUnit"))
	if got := fmt.Sprintf(fields, req.ConnectorId(), req.Duration(), unit); got != want {
		return fmt.Errorf("ocpp16: station %q: GetCompositeSchedule: want %s, got %s", station, want, got)
	}

	state.Stash(compositeRequestKey(station), req)

	return nil
}

// stationRespondsWithCompositeSchedule implements:
//
//	station {station:string} responds to GetCompositeSchedule with limit {limit:string}
//
// It sends a GetCompositeSchedule.conf (OCPP 1.6 section 6.22) with status
// Accepted for the pending CALL. The schedule starts now on the injected
// clock, covers the connector and the duration of the request, and has one
// period with the limit, in the unit of the request or else in amperes. It has no startSchedule (section 7.13,
// errata v4.0 item 3.57): scheduleStart holds the start.
func stationRespondsWithCompositeSchedule(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	val, _ := state.Pop(compositeRequestKey(station))

	req, ok := val.(getcompositeschedule.Req)
	if !ok {
		return errNoCompositeRequest
	}

	duration := time.Duration(req.Duration().Value()) * time.Second

	unit := ocpp16types.ChargingRateUnitTypeA
	if req.ChargingRateUnit() != nil {
		unit = *req.ChargingRateUnit()
	}

	schedule, err := newChargingSchedule(args.String(fieldLimit), unit, duration, nil)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetCompositeSchedule.conf: %w", station, err)
	}

	start, err := now(state)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetCompositeSchedule.conf: %w", station, err)
	}

	connector := req.ConnectorId()

	conf, err := getcompositeschedule.NewConf(getcompositeschedule.ConfFields{
		Status:           ocpp16types.GetCompositeScheduleStatusAccepted,
		ConnectorId:      &connector,
		ScheduleStart:    &start,
		ChargingSchedule: &schedule,
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: GetCompositeSchedule.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionGetCompositeSchedule, conf)
}
