// SPDX-License-Identifier: MIT

// Command adapter is a control adapter for My CSMS. The guide "Build an
// adapter" on the OCTANE website explains each part.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/evcorehq/octane-adapters/control"
)

// region settings

// target does the operator steps through the API of My CSMS.
type target struct {
	// Unsupported answers "not supported" for each operation without a method
	// below.
	control.Unsupported

	api, key string
	client   *http.Client
	log      *slog.Logger
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	csms := &target{
		api:    strings.TrimSuffix(os.Getenv("CSMS_API_URL"), "/"),
		key:    os.Getenv("CSMS_API_KEY"),
		client: &http.Client{Timeout: time.Minute},
		log:    log,
	}

	// Run serves the contract. It reads CONTROL_LISTEN_ADDRESS and
	// CONTROL_TOKEN.
	if err := control.Run(ctx, csms, control.RunOptions{Getenv: os.Getenv, Logger: log}); err != nil {
		log.Error("adapter stopped", "error", err)
		os.Exit(1)
	}
}

// endregion

// region csms

// call calls the API of the CSMS, and gives each failure its meaning.
func (t *target) call(ctx context.Context, method, path string, body any) error {
	content, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode the request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, t.api+path, bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("build the request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+t.key)

	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", control.ErrCSMSUnavailable, err)
	}
	defer resp.Body.Close()

	answer, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))

	switch {
	case resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusNotFound:
		return fmt.Errorf("%w: %s %s: %s", control.ErrUnknownStation, method, path, answer)
	default:
		return fmt.Errorf("%w: %s %s: HTTP %d: %s",
			control.ErrCSMSRefused, method, path, resp.StatusCode, answer)
	}
}

// endregion

// region register

// RegisterStation makes the CSMS know the station.
func (t *target) RegisterStation(ctx context.Context, stationID string, station control.Station) error {
	if station.SecurityProfile != 0 {
		return fmt.Errorf("%w: My CSMS has no API for security profiles", control.ErrNotSupported)
	}

	return t.call(ctx, http.MethodPut, "/stations/"+url.PathEscape(stationID),
		map[string]any{"ocppVersion": station.OCPPVersion})
}

// endregion

// region token

// ProvisionIDToken stores the id token with its status.
func (t *target) ProvisionIDToken(ctx context.Context, idToken string, token control.IDToken) error {
	if token.GroupID != "" || token.Account != nil {
		return fmt.Errorf("%w: My CSMS has no API for groups and accounts", control.ErrNotSupported)
	}

	// Every member goes along, also an empty one. So the values of an earlier
	// story do not stay.
	body := map[string]any{"status": token.Status, "type": token.Type, "expiryDate": nil}
	if token.ExpiryDate != nil {
		body["expiryDate"] = token.ExpiryDate.String()
	}

	return t.call(ctx, http.MethodPut, "/tokens/"+url.PathEscape(idToken), body)
}

// endregion

// region command

// SendCommand asks the CSMS to send the action to the station.
func (t *target) SendCommand(ctx context.Context, stationID, action string, payload json.RawMessage) error {
	path := "/stations/" + url.PathEscape(stationID) + "/commands/" + url.PathEscape(action)

	// My CSMS answers when the station has answered, and in a story the station
	// answers only after this call has ended. So wait a short time, in which an
	// early refusal arrives, and let the request go on in the background.
	return control.InBackground(ctx, 2*time.Second,
		func(ctx context.Context) error {
			return t.call(ctx, http.MethodPost, path, payload)
		},
		func(err error) {
			t.log.Info("command finished", "station", stationID, "action", action, "error", err)
		})
}

// endregion

// region boot

// SetBootNotification sets how the CSMS answers the next BootNotification.
func (t *target) SetBootNotification(ctx context.Context, stationID string, answer control.BootNotification) error {
	return t.call(ctx, http.MethodPut, "/stations/"+url.PathEscape(stationID)+"/boot-notification",
		map[string]any{"status": answer.Status.String(), "interval": answer.Interval})
}

// endregion
