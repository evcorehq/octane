// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/securityeventnotification"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// fieldType is the field of SecurityEventNotification.req that names the
// event.
const fieldType = "type"

func registerSecurityEventKeywords() {
	for _, keyword := range []api.Keyword{
		{
			Pattern: "station {station:string} sends SecurityEventNotification with type {type:string}",
			Func:    sendSecurityEvent,
		},
		{
			Pattern: "the CSMS acknowledges SecurityEventNotification within {timeout:duration}",
			Func:    csmsAcknowledgesSecurityEvent,
		},
	} {
		keyword.Layer = api.LayerDomain
		keyword.OCPPVersion = api.OCPP16
		registry.Register(keyword)
	}
}

// sendSecurityEvent implements:
//
//	station {station:string} sends SecurityEventNotification with type {type:string}
//
// It sends a SecurityEventNotification.req (OCPP 1.6 Security Whitepaper
// section 5.15) with the time of the step, and stashes the pending
// correlation info. Section 8 of the whitepaper lists the events, but a
// station may report others, so any type of 1 to 50 characters is sent.
func sendSecurityEvent(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	timestamp, err := now(state)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SecurityEventNotification.req: %w", station, err)
	}

	req, err := securityeventnotification.NewReq(securityeventnotification.ReqFields{
		Type:      args.String(fieldType),
		Timestamp: timestamp,
		TechInfo:  nil,
	})
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: SecurityEventNotification.req: %w", station, err)
	}

	return sendPending(ctx, state, station, ocpp16json.ActionSecurityEventNotification, req)
}

// csmsAcknowledgesSecurityEvent implements:
//
//	the CSMS acknowledges SecurityEventNotification within {timeout:duration}
//
// It is csmsAcknowledgesDiagnosticsStatus for SecurityEventNotification.
func csmsAcknowledgesSecurityEvent(ctx context.Context, state api.State, args api.Args) error {
	return expectAcknowledgment[securityeventnotification.Conf](
		ctx, state, ocpp16json.ActionSecurityEventNotification, args.Duration("timeout"),
	)
}
