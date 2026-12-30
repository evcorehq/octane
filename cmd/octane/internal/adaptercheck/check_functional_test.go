// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package adaptercheck_test

import (
	"context"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/coder/websocket"
	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	types "github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/cmd/octane/internal/adaptercheck"
	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	token = "secret"

	// The checks whose answer can have a password.
	password16 = "Set a password (OCPP 1.6)"
	password21 = "Set a password (OCPP 2.1)"
)

func fail(w http.ResponseWriter, status int, code string) {
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `{"error":%q,"message":"text"}`, code)
}

// allowed tells whether the contract allows the body of a request.
func allowed(req *http.Request) bool {
	text, _ := io.ReadAll(req.Body)

	var body map[string]any
	if json.Unmarshal(text, &body) != nil || body["color"] != nil {
		return false
	}

	switch {
	case body["status"] == "Maybe", body["status"] == "ConcurrentTx":
		return false
	case strings.Count(req.URL.Path, "/") == strings.Count("/v1/stations/x", "/") &&
		strings.HasPrefix(req.URL.Path, "/v1/stations/"):
		return allowedStation(body)
	case strings.Contains(req.URL.Path, "/commands/"):
		return allowedCommand(path.Base(req.URL.Path), req.URL.Query().Get("ocppVersion"))
	case strings.HasPrefix(req.URL.Path, "/v1/id-tokens/"):
		return allowedToken(strings.TrimPrefix(req.URL.Path, "/v1/id-tokens/"), body)
	default:
		return true
	}
}

// allowedStation tells whether the password of a station has the form of its OCPP
// version, as far as the check asks for it.
func allowedStation(body map[string]any) bool {
	password, isText := body["basicAuthPassword"].(string)
	_, hasPassword := body["basicAuthPassword"]

	if hasPassword && !isText || strings.HasSuffix(password, "\n") {
		return false
	}

	if body["ocppVersion"] != "1.6" || !hasPassword {
		return body["ocppVersion"] != nil && (!hasPassword || len(password) >= 16)
	}

	_, err := hex.DecodeString(password)

	return err == nil
}

// allowedCommand tells whether a CSMS sends the action in the OCPP version, as far
// as the check asks for it.
func allowedCommand(action, version string) bool {
	switch action {
	case "GetConfiguration":
		return version == "1.6"
	case "ClearTariffs":
		return version == "2.1"
	default:
		return version != ""
	}
}

// allowedToken tells whether an id token follows the rules of its OCPP version,
// as far as the check asks for them.
func allowedToken(idToken string, body map[string]any) bool {
	if value, hasGroup := body["groupIdToken"]; hasGroup {
		group, isObject := value.(map[string]any)
		if !isObject || group["type"] == nil || group["idToken"] != "OCTANE-GROUP" {
			return false
		}
	}

	switch body["ocppVersion"] {
	case "1.6":
		return body["type"] == nil
	case "2.0.1":
		return len(idToken) <= 36 && !strings.Contains(idToken, "/") &&
			body["type"] != nil && body["type"] != "VIN" && body["account"] == nil
	case "2.1":
		return body["type"] != nil && body["type"] != "NoAuthorization"
	default:
		return false
	}
}

// adapter keeps the contract. It supports no payment, and its CSMS refuses a
// command, because the station is not connected.
func adapter(w http.ResponseWriter, req *http.Request) {
	target := req.URL.Path

	switch {
	case req.Header.Get("Authorization") != "Bearer "+token:
		fail(w, http.StatusUnauthorized, "unauthorized")
	case !allowed(req):
		fail(w, http.StatusBadRequest, "invalid_request")
	case strings.Contains(target, "OCTANE-UNKNOWN"):
		fail(w, http.StatusNotFound, "unknown_station")
	case strings.HasSuffix(target, "/payments"):
		fail(w, http.StatusNotImplemented, "not_supported")
	case strings.Contains(target, "/commands/"):
		fail(w, http.StatusBadGateway, "csms_refused")
	case req.Method == http.MethodPost:
		w.WriteHeader(http.StatusAccepted)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func check(t *testing.T, handler http.HandlerFunc, bearer string) map[string]adaptercheck.Result {
	t.Helper()

	server := httptest.NewServer(handler)
	defer server.Close()

	results, err := adaptercheck.Run(t.Context(), server.URL+"/", bearer)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	byName := make(map[string]adaptercheck.Result, len(results))
	for _, result := range results {
		byName[result.Name] = result
	}

	if len(byName) != len(results) {
		t.Error("two checks have one name")
	}

	return byName
}

func TestRun(t *testing.T) {
	t.Parallel()

	results := check(t, adapter, token)

	for name, result := range results {
		want := adaptercheck.Works
		if name == "Pay at a terminal" {
			want = adaptercheck.NotSupported
		}

		if result.Status != want {
			t.Errorf("%s: %+v, want %q", name, result, want)
		}
	}
}

// An adapter that checks a request without its OCPP version, or with the rules of
// another one, breaks the contract.
func TestRun_RulesOfItsVersion(t *testing.T) {
	t.Parallel()

	results := check(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }, "")

	for _, name := range []string{
		"Refuse an id token without an OCPP version",
		"Refuse an id token of OCPP 1.6 with a type",
		"Refuse an id token of OCPP 2.0.1 without a type",
		"Refuse an id token of OCPP 2.0.1 with a type of OCPP 2.1",
		"Refuse an id token of OCPP 2.0.1 with an account",
		"Refuse an id token of OCPP 2.0.1 with 37 characters",
		"Refuse an id token of OCPP 2.0.1 with a slash",
		"Refuse an id token with the type NoAuthorization",
		"Refuse a group of an id token without a type",
		"Refuse a group of an id token that is null",
		"Refuse a group of an id token with a space",
		"Refuse a password of OCPP 1.6 that is not hexadecimal",
		"Refuse a password of OCPP 2.1 with 15 characters",
		"Refuse a password with a line feed at its end",
		"Refuse a password that is null",
		"Refuse a command without an OCPP version",
		"Refuse a command of OCPP 1.6 for OCPP 2.0.1",
		"Refuse a command of OCPP 2.1 for OCPP 2.0.1",
	} {
		if got := results[name]; got.Status != adaptercheck.Breaks {
			t.Errorf("%s: %+v, want %q", name, got, adaptercheck.Breaks)
		}
	}
}

// A CSMS that makes the passwords itself answers with its own.
func TestRun_PasswordOfCSMS(t *testing.T) {
	t.Parallel()

	const (
		works  = adaptercheck.Works
		breaks = adaptercheck.Breaks
	)

	for body, want := range map[string]struct{ ocpp16, ocpp21 adaptercheck.Status }{
		`{"basicAuthPassword":"made-by-the-csms"}`:                 {breaks, works},
		`{"basicAuthPassword":"6d6164652d62792d7468652d63736d73"}`: {works, works},
		// 40 bytes: too long for OCPP 1.6.
		`{"basicAuthPassword":"` + strings.Repeat("6d", 40) + `"}`: {breaks, breaks},
		`{"basicAuthPassword":"made by the csms"}`:                 {breaks, breaks},
		`{"basicAuthPassword":"6d616465"}`:                         {breaks, breaks},
		`{"basicAuthPassword":""}`:                                 {breaks, breaks},
		`{}`:                                                       {breaks, breaks},
		``:                                                         {breaks, breaks},
	} {
		results := check(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }, "")

		if got := results[password16]; got.Status != want.ocpp16 {
			t.Errorf("OCPP 1.6, answer %q: %+v, want %q", body, got, want.ocpp16)
		}

		if got := results[password21]; got.Status != want.ocpp21 {
			t.Errorf("OCPP 2.1, answer %q: %+v, want %q", body, got, want.ocpp21)
		}

		if got := results["Register a station of OCPP 2.1"]; got.Status != adaptercheck.Breaks {
			t.Errorf("no password sent, answer %q: %+v", body, got)
		}
	}
}

// Without a token the adapter cannot be asked to refuse a request without it.
func TestRun_NoToken(t *testing.T) {
	t.Parallel()

	results := check(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") != "" {
			t.Error("the check sent a token")
		}

		w.WriteHeader(http.StatusNoContent)
	}, "")

	if _, found := results["Refuse a request without the bearer token"]; found {
		t.Error("the check asks for a token that nobody set")
	}
}

func TestRun_Breaks(t *testing.T) {
	t.Parallel()

	const (
		register = "Register a station of OCPP 1.6"
		refuse   = "Refuse a member that is not in the contract"
	)

	for name, tc := range map[string]struct {
		handler http.HandlerFunc
		check   string
		detail  string
	}{
		"wrong success": {
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }, register, "HTTP 200, want 204",
		},
		"accepts all": {
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }, refuse,
			"HTTP 204, want 400",
		},
		"unknown status": {
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }, register, "no such status",
		},
		"no JSON": {
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }, register,
			"not a JSON object",
		},
		"wrong code": {
			func(w http.ResponseWriter, _ *http.Request) { fail(w, http.StatusBadGateway, "oops") }, register,
			`"oops", want "csms_refused"`,
		},
		"no message": {
			func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = io.WriteString(w, `{"error":"csms_refused"}`)
			}, register, "no message",
		},
		"refuses a registration": {
			func(w http.ResponseWriter, _ *http.Request) { fail(w, http.StatusBadGateway, "csms_refused") }, register,
			"HTTP 502, want 204: text",
		},
		"no answer": {
			func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, register, "no answer",
		},
		"redirect": {
			func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Location", "http://127.0.0.1:1/")
				w.WriteHeader(http.StatusTemporaryRedirect)
			}, register, "HTTP 307, want 204",
		},
		"half an answer": {
			func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Length", "10")
				_, _ = io.WriteString(w, "{")
			}, register, "no whole answer",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := check(t, tc.handler, "")[tc.check]
			if got.Status != adaptercheck.Breaks || !strings.Contains(got.Detail, tc.detail) {
				t.Errorf("%s: %+v, want %q", tc.check, got, tc.detail)
			}
		})
	}
}

func TestRun_Errors(t *testing.T) {
	t.Parallel()

	for _, address := range []string{"", "localhost:8100", "ws://localhost:8100", "http://[::1"} {
		if _, err := adaptercheck.Run(t.Context(), address, ""); !errors.Is(err, adaptercheck.ErrAddress) {
			t.Errorf("Run(%q) = %v, want %v", address, err, adaptercheck.ErrAddress)
		}
	}

	// Nothing listens there, so there is no answer to judge.
	if results, err := adaptercheck.Run(t.Context(), "http://127.0.0.1:1", ""); err == nil {
		t.Errorf("Run = %+v, want an error for an adapter that does not run", results)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := adaptercheck.Run(ctx, "http://localhost:1", ""); !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v, want %v", err, context.Canceled)
	}
}

// csms is a CSMS and its adapter in one server. The CSMS answers a
// BootNotification with registration. A command gets the answer status, and
// arrives at the station when it is 202.
func csms(t *testing.T, registration types.RegistrationStatus, status int, code string) *httptest.Server {
	t.Helper()

	commands := make(chan struct{}, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case !strings.HasPrefix(req.URL.Path, "/v1/"):
			serveStation(t, w, req, registration, commands)
		case !strings.Contains(req.URL.Path, "/commands/"):
			w.WriteHeader(http.StatusNoContent)
		case status != http.StatusAccepted:
			fail(w, status, code)
			close(commands) // The station leaves, so the story does not wait.
		default:
			w.WriteHeader(status)

			commands <- struct{}{}
		}
	}))
	t.Cleanup(server.Close)

	return server
}

// serveStation answers one BootNotification, sends a request that nobody asked
// for, and sends ClearCache when it is asked to.
func serveStation(
	t *testing.T,
	w http.ResponseWriter,
	req *http.Request,
	registration types.RegistrationStatus,
	commands <-chan struct{},
) {
	t.Helper()

	conn, err := websocket.Accept(w, req, &websocket.AcceptOptions{Subprotocols: []string{"ocpp1.6"}})
	if err != nil {
		return
	}

	defer func() { _ = conn.CloseNow() }()

	_, text, err := conn.Read(req.Context())
	if err != nil {
		t.Errorf("read: %v", err)

		return
	}

	message, err := ocpp16json.Parse(text)
	if err != nil {
		t.Errorf("parse: %v", err)

		return
	}

	boot, isCall := message.(ocpp16json.Call)
	if !isCall {
		t.Errorf("got %T, want a Call", message)

		return
	}

	_ = conn.Write(req.Context(), websocket.MessageText, bootAnswer(t, boot.UniqueId(), registration))

	if registration != types.RegistrationStatusAccepted {
		return
	}

	_ = conn.Write(req.Context(), websocket.MessageText, call(t, "GetLocalListVersion", getlocallistversion.NewReq()))

	// A refused command can end the story, and the connection, before the answer.
	if _, text, err := conn.Read(req.Context()); err == nil && !strings.Contains(string(text), "NotImplemented") {
		t.Errorf("answer to an unknown request: %s", text)
	}

	select {
	case _, sent := <-commands:
		if !sent {
			return
		}

		_ = conn.Write(req.Context(), websocket.MessageText, call(t, "ClearCache", clearcache.NewReq()))
	case <-req.Context().Done():
	}

	_, _, _ = conn.Read(req.Context())
}

func bootAnswer(t *testing.T, id ocpp16json.UniqueId, status types.RegistrationStatus) []byte {
	t.Helper()

	now, errTime := types.NewDateTime("2026-01-01T00:00:00Z")
	interval, errInterval := types.NewInteger(300)
	conf, errConf := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: now, Interval: interval, Status: status,
	})
	payload, errPayload := ocpp16json.EncodePayload(conf)
	result, errResult := ocpp16json.NewCallResult(id, payload)
	text, errText := result.MarshalJSON()

	if err := errors.Join(errTime, errInterval, errConf, errPayload, errResult, errText); err != nil {
		t.Error(err)
	}

	return text
}

func call[P ocpp16json.Payload](t *testing.T, action ocpp16json.Action, req P) []byte {
	t.Helper()

	payload, errPayload := ocpp16json.EncodePayload(req)
	id, errID := ocpp16json.NewUniqueId("1")
	message, errCall := ocpp16json.NewCall(id, action, payload)
	text, errText := message.MarshalJSON()

	if err := errors.Join(errPayload, errID, errCall, errText); err != nil {
		t.Error(err)
	}

	return text
}

func TestRunCommand(t *testing.T) {
	t.Parallel()

	const accepted, rejected = types.RegistrationStatusAccepted, types.RegistrationStatusRejected

	for name, tc := range map[string]struct {
		registration types.RegistrationStatus
		status       int
		code         string
		want         adaptercheck.Status
		detail       string
	}{
		"arrives":       {accepted, http.StatusAccepted, "", adaptercheck.Works, ""},
		"not supported": {accepted, http.StatusNotImplemented, "not_supported", adaptercheck.NotSupported, "text"},
		"refused":       {accepted, http.StatusBadGateway, "csms_refused", adaptercheck.Breaks, "text"},
		"not accepted":  {rejected, http.StatusAccepted, "", adaptercheck.Breaks, "status Rejected"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := csms(t, tc.registration, tc.status, tc.code)

			client, err := control.New(server.URL, "", server.Client())
			if err != nil {
				t.Fatal(err)
			}

			got, err := adaptercheck.RunCommand(
				t.Context(),
				strings.Replace(server.URL, "http", "ws", 1),
				api.Security{},
				client,
			)
			if err != nil || got.Status != tc.want || !strings.Contains(got.Detail, tc.detail) {
				t.Errorf("RunCommand = %+v, %v, want %q and %q", got, err, tc.want, tc.detail)
			}
		})
	}
}

// The station trusts the CA of the CSMS that the operator names.
func TestRunCommand_PrivateCA(t *testing.T) {
	t.Parallel()

	adapter := csms(t, types.RegistrationStatusAccepted, http.StatusAccepted, "")

	client, err := control.New(adapter.URL, "", adapter.Client())
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewTLSServer(adapter.Config.Handler)
	defer server.Close()

	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())

	endpoint := strings.Replace(server.URL, "http", "ws", 1)

	if got, err := adaptercheck.RunCommand(t.Context(), endpoint, api.Security{RootCAs: roots}, client); err != nil ||
		got.Status != adaptercheck.Works {
		t.Errorf("RunCommand with the CA = %+v, %v, want it to work", got, err)
	}

	if got, err := adaptercheck.RunCommand(t.Context(), endpoint, api.Security{}, client); err == nil {
		t.Errorf("RunCommand without the CA = %+v, want an error", got)
	}
}

// The station cannot connect: no server listens at the address of the CSMS.
func TestRunCommand_NoCSMS(t *testing.T) {
	t.Parallel()

	server := csms(t, types.RegistrationStatusAccepted, http.StatusAccepted, "")

	client, err := control.New(server.URL, "", server.Client())
	if err != nil {
		t.Fatal(err)
	}

	for _, endpoint := range []string{"ws://127.0.0.1:1", "ws://[::1"} {
		if got, err := adaptercheck.RunCommand(t.Context(), endpoint, api.Security{}, client); err == nil {
			t.Errorf("RunCommand(%q) = %+v, want an error, since the adapter did nothing wrong", endpoint, got)
		}
	}
}

// The station signs in with the default security profile of the run.
func TestRunCommand_Credentials(t *testing.T) {
	t.Parallel()

	const password = "secret-of-station"

	open := csms(t, types.RegistrationStatusAccepted, http.StatusAccepted, "")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, sent, _ := r.BasicAuth()
		if !strings.HasPrefix(r.URL.Path, "/v1/") &&
			(r.RequestURI != "/ocpp/"+adaptercheck.Station+"?v=1" ||
				user != adaptercheck.Station || sent != password) {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		open.Config.Handler.ServeHTTP(w, r)
	}))
	defer server.Close()

	client, err := control.New(server.URL, "", server.Client())
	if err != nil {
		t.Fatal(err)
	}

	endpoint := strings.Replace(server.URL, "http", "ws", 1) + "/ocpp?v=1"
	security := api.Security{
		DefaultProfile: api.SecurityProfileBasicAuth, StationPassword: password,
	}

	if got, err := adaptercheck.RunCommand(t.Context(), endpoint, security, client); err != nil ||
		got.Status != adaptercheck.Works {
		t.Errorf("RunCommand = %+v, %v, want it to work", got, err)
	}

	security.StationPassword = "another-password"

	if _, err := adaptercheck.RunCommand(t.Context(), endpoint, security, client); err == nil ||
		!strings.Contains(err.Error(), "401") {
		t.Errorf("RunCommand with a wrong password: %v, want status 401", err)
	}

	// OCPP 1.6 has no password of this length, so there is nothing to check.
	security.StationPassword = "a-password-of-24-letters"

	if got, err := adaptercheck.RunCommand(t.Context(), endpoint, security, client); err != nil ||
		got.Status != adaptercheck.NotSupported {
		t.Errorf("RunCommand with a long password = %+v, %v, want not supported", got, err)
	}
}

// The station signs in with the password that the CSMS made (ADR 0047).
func TestRunCommand_PasswordOfCSMS(t *testing.T) {
	t.Parallel()

	const password = "made-by-the-csms" //nolint:gosec // for tests only

	open := csms(t, types.RegistrationStatusAccepted, http.StatusAccepted, "")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"basicAuthPassword":"%x"}`, password)

			return
		}

		_, sent, _ := r.BasicAuth()
		if !strings.HasPrefix(r.URL.Path, "/v1/") && sent != password {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		open.Config.Handler.ServeHTTP(w, r)
	}))
	defer server.Close()

	client, err := control.New(server.URL, "", server.Client())
	if err != nil {
		t.Fatal(err)
	}

	security := api.Security{DefaultProfile: api.SecurityProfileBasicAuth, StationPassword: "secret-of-station"}
	endpoint := strings.Replace(server.URL, "http", "ws", 1)

	if got, err := adaptercheck.RunCommand(t.Context(), endpoint, security, client); err != nil ||
		got.Status != adaptercheck.Works {
		t.Errorf("RunCommand = %+v, %v, want it to work", got, err)
	}
}

// An adapter can repeat the request in its error, and the check prints that error.
func TestRunCommand_HidesPassword(t *testing.T) {
	t.Parallel()

	const password = "secret-of-station"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		request, _ := io.ReadAll(r.Body)
		message, _ := json.Marshal(password + strings.ToUpper(string(request)))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"code":"invalid_request","message":%s}`, message)
	}))
	defer server.Close()

	client, err := control.New(server.URL, "", server.Client())
	if err != nil {
		t.Fatal(err)
	}

	security := api.Security{DefaultProfile: api.SecurityProfileBasicAuth, StationPassword: password}

	got, err := adaptercheck.RunCommand(t.Context(), "ws://127.0.0.1:1", security, client)
	if err != nil {
		t.Fatal(err)
	}

	detail := strings.ToLower(got.Detail)
	if !strings.Contains(detail, "***") || strings.Contains(detail, password) ||
		strings.Contains(detail, hex.EncodeToString([]byte(password))) {
		t.Errorf("detail %q, want the error without the password", got.Detail)
	}
}
