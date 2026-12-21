// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"errors"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// sendMeterValues implements:
//
//	station {station:string} sends MeterValues for connector {connectorId:int} with sampled value {value:string}
//
// It sends a MeterValues.req (OCPP 1.6 section 6.31) with one MeterValue
// at the time of the injected clock, holding one SampledValue with the
// given value in Wh, and stashes the pending correlation info.
func sendMeterValues(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	connectorID := args.Int("connectorId")
	value := args.String("value")

	req, err := newMeterValuesReq(state, connectorID, value)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: MeterValues.req: %w", station, err)
	}

	msgID := nextMsgID(state, station, string(ocpp16json.ActionMeterValues))

	if err := sendRequest(ctx, state, station, msgID, ocpp16json.ActionMeterValues, req); err != nil {
		return err
	}

	state.Stash(pendingKey, &pendingInfo{
		station: station,
		msgID:   msgID,
		action:  string(ocpp16json.ActionMeterValues),
	})

	state.Logf(
		"station %q sent MeterValues (connector=%d, value=%q, msgID=%s)",
		station, connectorID, value, msgID,
	)

	return nil
}

// newMeterValuesReq builds the MeterValues.req that OCTANE sends.
func newMeterValuesReq(state api.State, connectorID int, value string) (metervalues.Req, error) {
	connector, err := newInteger(fieldConnectorID, connectorID)
	if err != nil {
		return metervalues.Req{}, err
	}

	timestamp, err := now(state)
	if err != nil {
		return metervalues.Req{}, err
	}

	unit := ocpp16types.UnitOfMeasureWh

	sampled, err := ocpp16types.NewSampledValue(ocpp16types.SampledValueFields{
		Value:     value,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      &unit,
	})
	if err != nil {
		return metervalues.Req{}, fmt.Errorf("sampledValue: %w", err)
	}

	meterValue, err := ocpp16types.NewMeterValue(ocpp16types.MeterValueFields{
		Timestamp:    timestamp,
		SampledValue: []ocpp16types.SampledValue{sampled},
	})
	if err != nil {
		return metervalues.Req{}, fmt.Errorf("meterValue: %w", err)
	}

	req, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   connector,
		TransactionId: nil,
		MeterValue:    []ocpp16types.MeterValue{meterValue},
	})
	if err != nil {
		return metervalues.Req{}, fmt.Errorf("build: %w", err)
	}

	return req, nil
}

// csmsAcknowledgesMeterValues implements:
//
//	the CSMS acknowledges MeterValues within {timeout:duration}
//
// It waits for the CALLRESULT to the preceding MeterValues CALL and reads
// it as MeterValues.conf (OCPP 1.6 section 6.32), a message with no
// fields: any field fails the step.
func csmsAcknowledgesMeterValues(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	timeout := args.Duration("timeout")

	info, ok := popPending(state)
	if !ok {
		return errors.New(
			"ocpp16: no pending MeterValues; call sendMeterValues first",
		)
	}

	conf, err := expectConfirmation[metervalues.Conf](
		ctx, state, info.station, info.msgID, ocpp16json.ActionMeterValues, timeout,
	)
	if err != nil {
		return err
	}

	state.Stash(lastPayloadKey, conf)

	state.Logf(
		"station %q received MeterValues.conf (acknowledged)",
		info.station,
	)

	return nil
}
