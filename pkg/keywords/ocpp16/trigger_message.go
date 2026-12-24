// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// fieldRequestedMessage is the requestedMessage argument (OCPP 1.6 section
// 6.51).
const fieldRequestedMessage = "requestedMessage"

func registerTriggerMessageKeywords() {
	const sends = "the CSMS sends TriggerMessage with requestedMessage {requestedMessage:string}"

	for _, keyword := range []api.Keyword{
		{Pattern: sends + csmsSendsSuffix, Func: csmsSendsTriggerMessage},
		{Pattern: sends + " and connectorId {connectorId:int}" + csmsSendsSuffix, Func: csmsSendsTriggerMessage},
		{
			Pattern: "station {station:string} responds to TriggerMessage with status {status:string}",
			Func:    stationRespondsToTriggerMessage,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// csmsSendsTriggerMessage implements:
//
//	the CSMS sends TriggerMessage with requestedMessage {requestedMessage:string} to station {station:string} within {timeout:duration}
//	the CSMS sends TriggerMessage with requestedMessage {requestedMessage:string} and connectorId {connectorId:int} to station {station:string} within {timeout:duration}
//
// It waits for a TriggerMessage CALL, reads it as TriggerMessage.req (OCPP
// 1.6 section 6.51), checks requestedMessage and, when the step names one,
// connectorId, and stashes the uniqueID for the subsequent response keyword.
func csmsSendsTriggerMessage(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")
	want := args.String(fieldRequestedMessage)

	req, err := receiveCSMSRequest[triggermessage.Req](
		ctx, state, station, ocpp16json.ActionTriggerMessage, args.Duration("timeout"),
	)
	if err != nil {
		return err
	}

	if got := req.RequestedMessage().String(); got != want {
		return fmt.Errorf("ocpp16: station %q: TriggerMessage requestedMessage: want %q, got %q", station, want, got)
	}

	if !args.Has(fieldConnectorID) {
		return nil
	}

	return checkTriggerConnector(station, req, args.Int(fieldConnectorID))
}

// checkTriggerConnector checks connectorId of req.
func checkTriggerConnector(station string, req triggermessage.Req, want int) error {
	connector := req.ConnectorId()
	if connector == nil {
		return fmt.Errorf("ocpp16: station %q: TriggerMessage connectorId: want %d, got none", station, want)
	}

	if got := int(connector.Value()); got != want {
		return fmt.Errorf("ocpp16: station %q: TriggerMessage connectorId: want %d, got %d", station, want, got)
	}

	return nil
}

// stationRespondsToTriggerMessage implements:
//
//	station {station:string} responds to TriggerMessage with status {status:string}
//
// It sends a TriggerMessage.conf (OCPP 1.6 section 6.52) with the given
// status for the pending TriggerMessage CALL. The station answers before it
// sends the requested message (section 5.17). A status that is not a
// TriggerMessageStatus (section 7.44) fails the step before anything is
// sent.
func stationRespondsToTriggerMessage(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	conf, err := triggermessage.NewConf(triggermessage.ConfFields{
		Status: ocpp16types.TriggerMessageStatus(args.String(fieldStatus)),
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: TriggerMessage.conf: %w", station, err)
	}

	return answerCSMSRequest(ctx, state, station, ocpp16json.ActionTriggerMessage, conf)
}
