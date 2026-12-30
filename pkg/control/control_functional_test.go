// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package control_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/url"
	"sync"
	"testing"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// request is one request seen by the fake adapter.
type request struct {
	method, path, rawPath, auth, contentType, body string

	query url.Values
}

// fakeAdapter is a control adapter that records requests and answers with
// a fixed status and body.
type fakeAdapter struct {
	mu       sync.Mutex
	requests []request
	status   int
	body     string
}

func (f *fakeAdapter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)

	f.mu.Lock()
	f.requests = append(f.requests, request{
		method:      r.Method,
		path:        r.URL.Path,
		rawPath:     r.URL.EscapedPath(),
		query:       r.URL.Query(),
		auth:        r.Header.Get("Authorization"),
		contentType: r.Header.Get("Content-Type"),
		body:        string(raw),
	})
	status, body := f.status, f.body
	f.mu.Unlock()

	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func (f *fakeAdapter) last(t *testing.T) request {
	t.Helper()

	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.requests) != 1 {
		t.Fatalf("adapter got %d requests, want 1", len(f.requests))
	}

	return f.requests[0]
}

// version16 is the registration of a station without security.
func version16() api.StationRegistration {
	return api.StationRegistration{OCPPVersion: "1.6"}
}

func newClient(t *testing.T, adapter *fakeAdapter, basePath, token string) *control.Client {
	t.Helper()

	server := httptest.NewServer(adapter)
	t.Cleanup(server.Close)

	client, err := control.New(server.URL+basePath, token, server.Client())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	return client
}

func TestClientOperations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		status   int
		call     func(*control.Client) error
		method   string
		rawPath  string
		wantBody string
	}{
		{
			name:     "register station",
			status:   http.StatusNoContent,
			call:     func(c *control.Client) error { return c.RegisterStation(context.Background(), "CP01", version16()) },
			method:   http.MethodPut,
			rawPath:  "/base/v1/stations/CP01",
			wantBody: `{"ocppVersion":"1.6"}`,
		},
		{
			name:   "register station with a security profile",
			status: http.StatusNoContent,
			call: func(c *control.Client) error {
				return c.RegisterStation(context.Background(), "CP01", api.StationRegistration{
					OCPPVersion:       "1.6",
					SecurityProfile:   api.SecurityProfileTLS,
					BasicAuthPassword: "00112233445566778899aabbccddeeff",
				})
			},
			method:  http.MethodPut,
			rawPath: "/base/v1/stations/CP01",
			wantBody: `{"ocppVersion":"1.6","securityProfile":2,` +
				`"basicAuthPassword":"00112233445566778899aabbccddeeff"}`,
		},
		{
			name:   "register station with a client certificate",
			status: http.StatusNoContent,
			call: func(c *control.Client) error {
				return c.RegisterStation(context.Background(), "CP01", api.StationRegistration{
					OCPPVersion:      "1.6",
					SecurityProfile:  api.SecurityProfileClientCertificate,
					SerialNumber:     "SN-0001",
					OrganizationName: "Example CPO",
				})
			},
			method:  http.MethodPut,
			rawPath: "/base/v1/stations/CP01",
			wantBody: `{"ocppVersion":"1.6","securityProfile":3,` +
				`"serialNumber":"SN-0001","organizationName":"Example CPO"}`,
		},
		{
			name:   "set BootNotification answer",
			status: http.StatusNoContent,
			call: func(c *control.Client) error {
				return c.SetBootNotificationResponse(context.Background(), "CP01", "Pending", 60)
			},
			method:   http.MethodPut,
			rawPath:  "/base/v1/stations/CP01/boot-notification",
			wantBody: `{"status":"Pending","interval":60}`,
		},
		{
			name:   "provision id token with reserved characters",
			status: http.StatusNoContent,
			call: func(c *control.Client) error {
				return c.ProvisionIDToken(
					context.Background(),
					"a/b?c%d",
					api.IDToken{OCPPVersion: "1.6", Status: "Blocked"},
				)
			},
			method:   http.MethodPut,
			rawPath:  "/base/v1/id-tokens/a%2Fb%3Fc%25d",
			wantBody: `{"ocppVersion":"1.6","status":"Blocked"}`,
		},
		{
			name:   "send command",
			status: http.StatusAccepted,
			call: func(c *control.Client) error {
				return c.SendCommand(context.Background(), "CP01", api.Command{
					OCPPVersion: "1.6",
					Action:      "RemoteStartTransaction",
					Payload:     json.RawMessage(`{"connectorId":1,"idTag":"ABC"}`),
				})
			},
			method:   http.MethodPost,
			rawPath:  "/base/v1/stations/CP01/commands/RemoteStartTransaction",
			wantBody: `{"connectorId":1,"idTag":"ABC"}`,
		},
		{
			name:   "provision id token with an account",
			status: http.StatusNoContent,
			call: func(c *control.Client) error {
				return c.ProvisionIDToken(context.Background(), "ABC", api.IDToken{
					OCPPVersion: "2.1",
					Status:      "Accepted",
					Type:        "ISO14443",
					Account:     json.RawMessage(`{"balance":25}`),
				})
			},
			method:   http.MethodPut,
			rawPath:  "/base/v1/id-tokens/ABC",
			wantBody: `{"ocppVersion":"2.1","status":"Accepted","type":"ISO14443","account":{"balance":25}}`,
		},
		{
			name:   "provision id token with a group",
			status: http.StatusNoContent,
			call: func(c *control.Client) error {
				return c.ProvisionIDToken(context.Background(), "ABC", api.IDToken{
					OCPPVersion: "2.0.1",
					Status:      "Accepted",
					Type:        "ISO14443",
					GroupID:     "G1",
					GroupType:   "Central",
				})
			},
			method:  http.MethodPut,
			rawPath: "/base/v1/id-tokens/ABC",
			wantBody: `{"ocppVersion":"2.0.1","status":"Accepted","type":"ISO14443",` +
				`"groupIdToken":{"idToken":"G1","type":"Central"}}`,
		},
		{
			name:   "limit transaction",
			status: http.StatusNoContent,
			call: func(c *control.Client) error {
				return c.LimitTransaction(context.Background(), "CP01", json.RawMessage(`{"maxCost":5}`))
			},
			method:   http.MethodPut,
			rawPath:  "/base/v1/stations/CP01/transaction-limit",
			wantBody: `{"maxCost":5}`,
		},
		{
			name:   "provide charging profiles",
			status: http.StatusNoContent,
			call: func(c *control.Client) error {
				return c.ProvideChargingProfiles(context.Background(), "CP01", false)
			},
			method:   http.MethodPut,
			rawPath:  "/base/v1/stations/CP01/charging-profiles",
			wantBody: `{"provide":false}`,
		},
		{
			name:   "pay",
			status: http.StatusAccepted,
			call: func(c *control.Client) error {
				return c.Pay(context.Background(), "CP01", json.RawMessage(`{"evseId":1}`))
			},
			method:   http.MethodPost,
			rawPath:  "/base/v1/stations/CP01/payments",
			wantBody: `{"evseId":1}`,
		},
		{
			name:   "scan QR code",
			status: http.StatusAccepted,
			call: func(c *control.Client) error {
				return c.ScanQRCode(context.Background(), "CP01", json.RawMessage(`{"evseId":1}`))
			},
			method:   http.MethodPost,
			rawPath:  "/base/v1/stations/CP01/qr-code-scans",
			wantBody: `{"evseId":1}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			adapter := &fakeAdapter{status: tt.status}
			client := newClient(t, adapter, "/base/", "secret")

			if err := tt.call(client); err != nil {
				t.Fatalf("call: %v", err)
			}

			got := adapter.last(t)
			if got.method != tt.method {
				t.Errorf("method = %s, want %s", got.method, tt.method)
			}

			if got.rawPath != tt.rawPath {
				t.Errorf("path = %s, want %s", got.rawPath, tt.rawPath)
			}

			if got.body != tt.wantBody {
				t.Errorf("body = %s, want %s", got.body, tt.wantBody)
			}

			if got.auth != "Bearer secret" {
				t.Errorf("Authorization = %q, want %q", got.auth, "Bearer secret")
			}

			if got.contentType != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got.contentType)
			}
		})
	}
}

func TestClientWithoutTokenSendsNoAuthorization(t *testing.T) {
	t.Parallel()

	adapter := &fakeAdapter{status: http.StatusNoContent}
	client := newClient(t, adapter, "", "")

	if err := client.RegisterStation(context.Background(), "CP01", version16()); err != nil {
		t.Fatalf("RegisterStation: %v", err)
	}

	if got := adapter.last(t); got.auth != "" {
		t.Errorf("Authorization = %q, want none", got.auth)
	}

	if got := adapter.last(t); got.path != "/v1/stations/CP01" {
		t.Errorf("path = %q, want /v1/stations/CP01", got.path)
	}
}

func TestClientAdapterError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		status      int
		body        string
		wantCode    string
		wantMessage string
		wantText    string
	}{
		{
			name:        "contract error body",
			status:      http.StatusNotImplemented,
			body:        `{"error":"not_supported","message":"no reservation API"}`,
			wantCode:    "not_supported",
			wantMessage: "no reservation API",
			wantText:    "control: send command: adapter answered HTTP 501 not_supported: no reservation API",
		},
		{
			name:     "body that is not JSON",
			status:   http.StatusBadGateway,
			body:     "upstream down",
			wantText: "control: send command: adapter answered HTTP 502",
		},
		{
			name:     "success status of another operation",
			status:   http.StatusNoContent,
			wantText: "control: send command: adapter answered HTTP 204",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			adapter := &fakeAdapter{status: tt.status, body: tt.body}
			client := newClient(t, adapter, "", "")

			err := client.SendCommand(context.Background(), "CP01", api.Command{
				OCPPVersion: "1.6", Action: "ReserveNow", Payload: json.RawMessage(`{}`),
			})

			var ctrlErr *control.Error
			if !errors.As(err, &ctrlErr) {
				t.Fatalf("error = %v, want *control.Error", err)
			}

			if ctrlErr.Operation != control.OpSendCommand || ctrlErr.StatusCode != tt.status {
				t.Errorf("error = %+v, want operation %q and status %d", ctrlErr, control.OpSendCommand, tt.status)
			}

			if ctrlErr.Code != tt.wantCode || ctrlErr.Message != tt.wantMessage {
				t.Errorf(
					"code, message = %q, %q, want %q, %q",
					ctrlErr.Code,
					ctrlErr.Message,
					tt.wantCode,
					tt.wantMessage,
				)
			}

			if err.Error() != tt.wantText {
				t.Errorf("Error() = %q, want %q", err.Error(), tt.wantText)
			}
		})
	}
}

func TestClientUnreachable(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.NotFoundHandler())
	address := server.URL
	server.Close()

	client, err := control.New(address, "", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = client.ProvisionIDToken(context.Background(), "ABC", api.IDToken{OCPPVersion: "1.6", Status: "Accepted"})
	if err == nil {
		t.Fatal("ProvisionIDToken: want error for a closed endpoint")
	}

	var ctrlErr *control.Error
	if errors.As(err, &ctrlErr) {
		t.Errorf("error = %v, want a transport error, not *control.Error", err)
	}

	if !errors.Is(err, api.ErrSetup) {
		t.Errorf("error = %v, want one that wraps api.ErrSetup", err)
	}
}

func TestClientCanceledContext(t *testing.T) {
	t.Parallel()

	adapter := &fakeAdapter{status: http.StatusNoContent}
	client := newClient(t, adapter, "", "")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := client.RegisterStation(ctx, "CP01", version16())
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestClientInvalidArguments(t *testing.T) {
	t.Parallel()

	adapter := &fakeAdapter{status: http.StatusNoContent}
	client := newClient(t, adapter, "", "")
	ctx := context.Background()

	calls := map[string]func() error{
		"station without id":         func() error { return client.RegisterStation(ctx, "", version16()) },
		"station without version":    func() error { return client.RegisterStation(ctx, "CP01", api.StationRegistration{}) },
		"boot answer without status": func() error { return client.SetBootNotificationResponse(ctx, "CP01", "", 1) },
		"boot answer negative":       func() error { return client.SetBootNotificationResponse(ctx, "CP01", "Accepted", -1) },
		"token without status":       func() error { return client.ProvisionIDToken(ctx, "ABC", api.IDToken{OCPPVersion: "1.6"}) },
		"token without version":      func() error { return client.ProvisionIDToken(ctx, "ABC", api.IDToken{Status: "Accepted"}) },
		"token with a list as account": func() error {
			return client.ProvisionIDToken(
				ctx,
				"ABC",
				api.IDToken{OCPPVersion: "2.1", Status: "Accepted", Account: json.RawMessage(`[1]`)},
			)
		},
		"limit without a station":   func() error { return client.LimitTransaction(ctx, "", json.RawMessage(`{}`)) },
		"payment without an object": func() error { return client.Pay(ctx, "CP01", nil) },
		"command without a version": func() error {
			return client.SendCommand(ctx, "CP01", api.Command{Action: "Reset", Payload: json.RawMessage(`{}`)})
		},
		"group without a type": func() error {
			return client.ProvisionIDToken(ctx, "ABC", api.IDToken{
				OCPPVersion: "2.0.1", Status: "Accepted", Type: "Central", GroupID: "G",
			})
		},
		"command without action": func() error {
			return client.SendCommand(ctx, "CP01", api.Command{
				OCPPVersion: "1.6", Payload: json.RawMessage(`{}`),
			})
		},
		"command with array payload": func() error {
			return client.SendCommand(
				ctx,
				"CP01",
				api.Command{OCPPVersion: "1.6", Action: "Reset", Payload: json.RawMessage(`[1]`)},
			)
		},
		"command with null payload": func() error {
			return client.SendCommand(
				ctx,
				"CP01",
				api.Command{OCPPVersion: "1.6", Action: "Reset", Payload: json.RawMessage(`null`)},
			)
		},
	}

	for name, call := range calls {
		if err := call(); !errors.Is(err, control.ErrInvalidArgument) || !errors.Is(err, api.ErrSetup) {
			t.Errorf("%s: error = %v, want ErrInvalidArgument, a wrong setup", name, err)
		}
	}

	if len(adapter.requests) != 0 {
		t.Errorf("adapter got %d requests, want none", len(adapter.requests))
	}
}

func TestNewInvalidEndpoint(t *testing.T) {
	t.Parallel()

	for _, endpoint := range []string{"", "localhost:9300", "ws://localhost:9300", "http://", "http://%zz"} {
		if _, err := control.New(endpoint, "", nil); !errors.Is(err, control.ErrInvalidEndpoint) {
			t.Errorf("New(%q): error = %v, want ErrInvalidEndpoint", endpoint, err)
		}
	}
}

// TestErrorMeaning checks what an answer means for a story, also through a
// wrap: 501 cannot run (ADR 0026), 502 is the CSMS, and any other one is the
// test setup (ADR 0034).
func TestErrorMeaning(t *testing.T) {
	t.Parallel()

	type answer struct {
		status int
		code   string
	}

	for answer, want := range map[answer]error{
		{http.StatusNotImplemented, "not_supported"}: api.ErrNotSupported,
		{http.StatusBadGateway, "csms_refused"}:      nil,
		// The answer of a proxy whose adapter does not run.
		{http.StatusBadGateway, ""}:         api.ErrSetup,
		{http.StatusBadRequest, ""}:         api.ErrSetup,
		{http.StatusUnauthorized, ""}:       api.ErrSetup,
		{http.StatusNotFound, ""}:           api.ErrSetup,
		{http.StatusServiceUnavailable, ""}: api.ErrSetup,
	} {
		err := fmt.Errorf("operator step: %w", &control.Error{
			Operation: control.OpSendCommand, StatusCode: answer.status, Code: answer.code,
		})

		for _, meaning := range []error{api.ErrNotSupported, api.ErrSetup} {
			if got := errors.Is(err, meaning); got != errors.Is(want, meaning) {
				t.Errorf("HTTP %d %s: errors.Is(err, %q) = %v", answer.status, answer.code, meaning, got)
			}
		}
	}
}

// TestNew_SharesNoConnection asserts that a client takes no connection that
// another client left in [http.DefaultTransport]. Other code closes the idle
// connections of that transport at any moment, as [httptest.Server.Close]
// does, and a request that uses one of them can then fail.
func TestNew_SharesNoConnection(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(&fakeAdapter{status: http.StatusNoContent})
	defer server.Close()

	// The first request leaves an idle connection.
	for range 2 {
		client, err := control.New(server.URL, "", nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		var got httptrace.GotConnInfo

		trace := new(httptrace.ClientTrace)
		trace.GotConn = func(info httptrace.GotConnInfo) { got = info }

		ctx := httptrace.WithClientTrace(t.Context(), trace)

		if err := client.ProvisionIDToken(ctx, "ABC", api.IDToken{OCPPVersion: "1.6", Status: "Accepted"}); err != nil {
			t.Fatalf("ProvisionIDToken: %v", err)
		}

		if got.Conn == nil || got.Reused {
			t.Errorf("connection = %+v, want a new one", got)
		}
	}
}

// A redirect would give the token and the password of the station to another
// address.
func TestClient_FollowsNoRedirect(t *testing.T) {
	t.Parallel()

	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("the other address got a request")
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(other.Close)

	for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect} {
		adapter := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL, status)
		}))
		t.Cleanup(adapter.Close)

		client, err := control.New(adapter.URL, "token", nil)
		if err != nil {
			t.Fatal(err)
		}

		if err := client.RegisterStation(t.Context(), "CP01", version16()); !errors.Is(err, api.ErrSetup) {
			t.Errorf("HTTP %d: error %v, want ErrSetup", status, err)
		}
	}
}
