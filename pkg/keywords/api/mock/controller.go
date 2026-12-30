// SPDX-License-Identifier: MIT

package mock

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// ControlCall is one call recorded by [Controller].
type ControlCall struct {
	// Operation is the controller method name, for example "SendCommand".
	Operation string

	// Args holds the string form of the call's arguments, in order.
	// The context is left out.
	Args []string
}

// Controller is an in-memory implementation of [api.Controller]. It records
// every call and returns Err from each of them. The zero value is ready to
// use and safe for concurrent use.
type Controller struct {
	// Err is returned by every call. Nil means success.
	Err error

	mu    sync.Mutex
	calls []ControlCall
}

// Calls returns a copy of the recorded calls, in call order.
func (c *Controller) Calls() []ControlCall {
	c.mu.Lock()
	defer c.mu.Unlock()

	calls := make([]ControlCall, len(c.calls))
	copy(calls, c.calls)

	return calls
}

// RegisterStation implements [api.Controller].
func (c *Controller) RegisterStation(_ context.Context, stationID string, station api.StationRegistration) error {
	return c.record(
		"RegisterStation",
		stationID, station.OCPPVersion, fmt.Sprint(station.SecurityProfile), station.BasicAuthPassword,
		station.SerialNumber, station.OrganizationName,
	)
}

// SetBootNotificationResponse implements [api.Controller].
func (c *Controller) SetBootNotificationResponse(_ context.Context, stationID, status string, interval int) error {
	return c.record("SetBootNotificationResponse", stationID, status, fmt.Sprint(interval))
}

// ProvisionIDToken implements [api.Controller].
func (c *Controller) ProvisionIDToken(_ context.Context, idTag string, token api.IDToken) error {
	return c.record("ProvisionIDToken",
		idTag, token.OCPPVersion, token.Status, token.Type, token.GroupID, token.GroupType,
		string(token.Account))
}

// SendCommand implements [api.Controller].
func (c *Controller) SendCommand(_ context.Context, stationID string, command api.Command) error {
	return c.record("SendCommand", stationID, command.Action, string(command.Payload), command.OCPPVersion)
}

// LimitTransaction implements [api.Controller].
func (c *Controller) LimitTransaction(_ context.Context, stationID string, limit json.RawMessage) error {
	return c.record("LimitTransaction", stationID, string(limit))
}

// ProvideChargingProfiles implements [api.Controller].
func (c *Controller) ProvideChargingProfiles(_ context.Context, stationID string, provide bool) error {
	return c.record("ProvideChargingProfiles", stationID, strconv.FormatBool(provide))
}

// Pay implements [api.Controller].
func (c *Controller) Pay(_ context.Context, stationID string, payment json.RawMessage) error {
	return c.record("Pay", stationID, string(payment))
}

// ScanQRCode implements [api.Controller].
func (c *Controller) ScanQRCode(_ context.Context, stationID string, scan json.RawMessage) error {
	return c.record("ScanQRCode", stationID, string(scan))
}

func (c *Controller) record(operation string, args ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.calls = append(c.calls, ControlCall{Operation: operation, Args: args})

	return c.Err
}
