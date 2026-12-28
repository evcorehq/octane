// SPDX-License-Identifier: MIT

package runner

import (
	"context"
	"encoding/json"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// identityController sends each request about a station with the identity that
// the CSMS knows (ADR 0045). It embeds no [api.Controller], so a new method of the
// interface does not compile until it says what its station is.
type identityController struct {
	next     api.Controller
	security api.Security
}

// withIdentity returns control for the identities of security. Without a control
// endpoint or an identity it returns control itself.
func withIdentity(control api.Controller, security api.Security) api.Controller {
	if control == nil || security.StationID == "" {
		return control
	}

	return identityController{next: control, security: security}
}

//nolint:wrapcheck // the methods add nothing to the error of the client
func (c identityController) RegisterStation(
	ctx context.Context, stationID string, station api.StationRegistration,
) error {
	return c.next.RegisterStation(ctx, c.security.Identity(stationID), station)
}

//nolint:wrapcheck // as above
func (c identityController) SetBootNotificationResponse(
	ctx context.Context, stationID, status string, interval int,
) error {
	return c.next.SetBootNotificationResponse(ctx, c.security.Identity(stationID), status, interval)
}

//nolint:wrapcheck // as above
func (c identityController) ProvisionIDToken(ctx context.Context, idTag string, token api.IDToken) error {
	return c.next.ProvisionIDToken(ctx, idTag, token)
}

//nolint:wrapcheck // as above
func (c identityController) SendCommand(
	ctx context.Context, stationID, action string, payload json.RawMessage,
) error {
	return c.next.SendCommand(ctx, c.security.Identity(stationID), action, payload)
}

//nolint:wrapcheck // as above
func (c identityController) LimitTransaction(ctx context.Context, stationID string, limit json.RawMessage) error {
	return c.next.LimitTransaction(ctx, c.security.Identity(stationID), limit)
}

//nolint:wrapcheck // as above
func (c identityController) ProvideChargingProfiles(ctx context.Context, stationID string, provide bool) error {
	return c.next.ProvideChargingProfiles(ctx, c.security.Identity(stationID), provide)
}

//nolint:wrapcheck // as above
func (c identityController) Pay(ctx context.Context, stationID string, payment json.RawMessage) error {
	return c.next.Pay(ctx, c.security.Identity(stationID), payment)
}

//nolint:wrapcheck // as above
func (c identityController) ScanQRCode(ctx context.Context, stationID string, scan json.RawMessage) error {
	return c.next.ScanQRCode(ctx, c.security.Identity(stationID), scan)
}
