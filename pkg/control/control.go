// SPDX-License-Identifier: MIT

package control

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// Timeout is the longest time one control call may take.
const Timeout = 10 * time.Second

// maxErrorBody is the largest error body the client reads from an adapter.
const maxErrorBody = 64 << 10

// Contract operation names, used in [Error.Operation] and in logs.
const (
	OpRegisterStation             = "register station"
	OpSetBootNotificationResponse = "set BootNotification answer"
	OpProvisionIDToken            = "provision id token"
	OpSendCommand                 = "send command"
	OpLimitTransaction            = "limit transaction"
	OpProvideChargingProfiles     = "provide charging profiles"
	OpPay                         = "pay"
	OpScanQRCode                  = "scan QR code"
)

// codeRefused is the "error" field of an answer for a request that the CSMS
// refused.
const codeRefused = "csms_refused"

// ocppVersion16 is OCPP 1.6 in the contract. It has station passwords in
// hexadecimal form.
const ocppVersion16 = "1.6"

var (
	// ErrInvalidEndpoint is returned by [New] when the base URL is not an
	// absolute http or https URL.
	ErrInvalidEndpoint = errors.New("control: endpoint must be an absolute http or https URL")

	// ErrInvalidArgument is returned when an argument is empty or a command
	// payload is not a JSON object. No request is sent.
	ErrInvalidArgument = fmt.Errorf("%w: control: invalid argument", api.ErrSetup)

	errNotJSON    = errors.New("the answer is not JSON")
	errNoPassword = errors.New("the answer 200 has no basicAuthPassword")
	errNotHex     = errors.New("the basicAuthPassword is not in hexadecimal form")
	errNotRead    = errors.New("the body of the answer 200 could not be read")
)

// Error is the error a control call returns when the adapter answers with
// a status other than the one the contract defines for success.
type Error struct {
	// Operation is the contract operation, for example [OpSendCommand].
	Operation string

	// StatusCode is the HTTP status of the adapter's answer.
	StatusCode int

	// Code is the "error" field of the answer, for example
	// "not_supported". It is empty when the body held no such field.
	Code string

	// Message is the "message" field of the answer.
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	text := fmt.Sprintf("control: %s: adapter answered HTTP %d", e.Operation, e.StatusCode)
	if e.Code != "" {
		text += " " + e.Code
	}

	if e.Message != "" {
		text += ": " + e.Message
	}

	return text
}

// Is gives the answer its meaning for a story (ADR 0021 section 5):
//
//   - "501 not_supported" is [api.ErrNotSupported]: the adapter cannot do this
//     operation, this value or this OCPP version for the CSMS under test
//     (ADR 0026).
//   - "502 csms_refused" is neither: the CSMS refused a valid request.
//   - Any other answer is [api.ErrSetup] (ADR 0034). So is a 502 without that
//     code: a proxy gives it when the adapter behind it does not run.
func (e *Error) Is(target error) bool {
	switch e.StatusCode {
	case http.StatusNotImplemented:
		return target == api.ErrNotSupported
	case http.StatusBadGateway:
		return target == api.ErrSetup && e.Code != codeRefused
	default:
		return target == api.ErrSetup
	}
}

// Client calls a control adapter. It is safe for concurrent use.
type Client struct {
	base  *url.URL
	token string
	http  *http.Client
}

// NoRedirect is the redirect policy of a client for an adapter: it follows none.
// A redirect would send the token and the password of a station to another
// address, and could turn a PUT into a GET.
func NoRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// New returns a client for the adapter at baseURL. When token is not empty,
// every request carries it as "Authorization: Bearer <token>". When httpClient
// is nil, the client has an HTTP transport of its own, which verifies TLS
// certificates and takes the proxy from the environment.
func New(baseURL, token string, httpClient *http.Client) (*Client, error) {
	base, err := url.Parse(baseURL)
	if err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		// Without baseURL, which can hold a password.
		return nil, ErrInvalidEndpoint
	}

	if httpClient == nil {
		// Never the shared [http.DefaultTransport]: other code can close its
		// idle connections while a request takes one of them, and the request
		// then fails.
		httpClient = &http.Client{
			Transport:     &http.Transport{Proxy: http.ProxyFromEnvironment},
			CheckRedirect: NoRedirect,
		}
	}

	base.Path = strings.TrimRight(base.Path, "/")

	return &Client{base: base, token: token, http: httpClient}, nil
}

// RegisterStation registers the station with the given identity (OCPP-J 1.6
// section 3.1.1), its OCPP version, its security profile, and what proves its
// identity in that profile (ADR 0027, ADR 0028). A request for security profile 0 leaves the profile out.
func (c *Client) RegisterStation(ctx context.Context, stationID string, station api.StationRegistration) error {
	if stationID == "" || station.OCPPVersion == "" {
		return fmt.Errorf("%w: %s: station id and OCPP version are required", ErrInvalidArgument, OpRegisterStation)
	}

	body := struct {
		OCPPVersion       string `json:"ocppVersion"`
		SecurityProfile   int    `json:"securityProfile,omitempty"`
		BasicAuthPassword string `json:"basicAuthPassword,omitempty"`
		SerialNumber      string `json:"serialNumber,omitempty"`
		OrganizationName  string `json:"organizationName,omitempty"`
	}{
		OCPPVersion:       station.OCPPVersion,
		SecurityProfile:   station.SecurityProfile,
		BasicAuthPassword: station.BasicAuthPassword,
		SerialNumber:      station.SerialNumber,
		OrganizationName:  station.OrganizationName,
	}

	return c.exchange(ctx, exchange{
		operation: OpRegisterStation, method: http.MethodPut, want: http.StatusNoContent, body: body,
		answer: func(answer []byte) error {
			return usePassword(answer, station)
		},
	}, "stations", stationID)
}

// usePassword gives the station the password in answer, which the CSMS made. For
// OCPP 1.6 it must have the form of the configuration key AuthorizationKey. A
// password that breaks the specification is a fault of the CSMS (ADR 0050). The
// errors don't hold the answer, because that can hold a password.
func usePassword(answer []byte, station api.StationRegistration) error {
	var made struct {
		BasicAuthPassword string `json:"basicAuthPassword"`
	}

	if json.Unmarshal(answer, &made) != nil {
		return errNotJSON
	}

	if made.BasicAuthPassword == "" {
		return errNoPassword
	}

	if _, err := hex.DecodeString(made.BasicAuthPassword); station.OCPPVersion == ocppVersion16 && err != nil {
		return errNotHex
	}

	if err := station.CheckPassword(made.BasicAuthPassword); err != nil {
		return err //nolint:wrapcheck // exchange names the operation
	}

	if station.UsePassword != nil {
		station.UsePassword(made.BasicAuthPassword)
	}

	return nil
}

// SetBootNotificationResponse sets how the CSMS answers the next
// BootNotification of the station: status "Accepted", "Pending" or
// "Rejected", and the interval in seconds (OCPP 1.6 section 6.4).
func (c *Client) SetBootNotificationResponse(ctx context.Context, stationID, status string, interval int) error {
	if stationID == "" || status == "" || interval < 0 {
		return fmt.Errorf(
			"%w: %s: station id and status are required, interval must not be negative",
			ErrInvalidArgument, OpSetBootNotificationResponse,
		)
	}

	body := struct {
		Status   string `json:"status"`
		Interval int    `json:"interval"`
	}{Status: status, Interval: interval}

	return c.do(
		ctx, OpSetBootNotificationResponse, http.MethodPut, http.StatusNoContent, body,
		"stations", stationID, "boot-notification",
	)
}

// ProvisionIDToken makes the CSMS know idTag with a status, for example
// "Blocked". The token names the version of OCPP that it belongs to (ADR 0049).
func (c *Client) ProvisionIDToken(ctx context.Context, idTag string, token api.IDToken) error {
	if idTag == "" || token.OCPPVersion == "" || token.Status == "" {
		return fmt.Errorf(
			"%w: %s: id tag, OCPP version and status are required",
			ErrInvalidArgument,
			OpProvisionIDToken,
		)
	}

	if token.Account != nil && !isObject(token.Account) {
		return fmt.Errorf("%w: %s: the account must be a JSON object", ErrInvalidArgument, OpProvisionIDToken)
	}

	if (token.GroupID == "") != (token.GroupType == "") {
		return fmt.Errorf("%w: %s: a group has an id and a type", ErrInvalidArgument, OpProvisionIDToken)
	}

	body := struct {
		OCPPVersion string `json:"ocppVersion"`
		Status      string `json:"status"`
		Type        string `json:"type,omitempty"`
		// Group is an IdTokenType, as in the IdTokenInfoType of OCPP 2.x.
		Group  *groupIDToken `json:"groupIdToken,omitempty"`
		Parent string        `json:"parentIdTag,omitempty"`
		// Account is a JSON object of OCPP 2.1 (ADR 0031).
		Account json.RawMessage `json:"account,omitempty"`
	}{
		OCPPVersion: token.OCPPVersion, Status: token.Status, Type: token.Type,
		Parent: token.ParentIDTag, Account: token.Account,
	}

	if token.GroupID != "" {
		body.Group = &groupIDToken{IDToken: token.GroupID, Type: token.GroupType}
	}

	return c.do(ctx, OpProvisionIDToken, http.MethodPut, http.StatusNoContent, body, "id-tokens", idTag)
}

// groupIDToken is the group of an id token of OCPP 2.x.
type groupIDToken struct {
	IDToken string `json:"idToken"`
	Type    string `json:"type"`
}

// SendCommand asks the CSMS to send command, for example
// "RemoteStartTransaction" of OCPP 1.6, to the station. The version goes in the
// query, because the body is the payload (ADR 0049). A nil error means the
// adapter accepted the request. It says nothing about what the CSMS sends: the
// story checks that on the wire.
func (c *Client) SendCommand(ctx context.Context, stationID string, command api.Command) error {
	if stationID == "" || command.OCPPVersion == "" || command.Action == "" {
		return fmt.Errorf(
			"%w: %s: station id, OCPP version and action are required", ErrInvalidArgument, OpSendCommand)
	}

	if !isObject(command.Payload) {
		return fmt.Errorf("%w: %s: payload must be a JSON object", ErrInvalidArgument, OpSendCommand)
	}

	return c.exchange(ctx, exchange{
		operation: OpSendCommand, method: http.MethodPost, want: http.StatusAccepted, body: command.Payload,
		query: url.Values{"ocppVersion": {command.OCPPVersion}},
	}, "stations", stationID, "commands", command.Action)
}

// LimitTransaction makes the CSMS limit the transaction of the station to
// limit, a TransactionLimitType (OCPP 2.1 use case E16), a JSON object.
func (c *Client) LimitTransaction(ctx context.Context, stationID string, limit json.RawMessage) error {
	return c.stationObject(
		ctx, OpLimitTransaction, http.MethodPut, http.StatusNoContent, limit, stationID, "transaction-limit",
	)
}

// ProvideChargingProfiles sets whether the CSMS gives the station a charging
// profile for the charging needs of an EV (OCPP 2.1 use case K18).
func (c *Client) ProvideChargingProfiles(ctx context.Context, stationID string, provide bool) error {
	body := fmt.Appendf(nil, `{"provide":%t}`, provide)

	return c.stationObject(
		ctx, OpProvideChargingProfiles, http.MethodPut, http.StatusNoContent, body, stationID, "charging-profiles",
	)
}

// Pay makes a driver pay at a payment terminal for the station (OCPP 2.1 use
// case C24). payment is a JSON object, as ADR 0031 describes it.
func (c *Client) Pay(ctx context.Context, stationID string, payment json.RawMessage) error {
	return c.stationObject(ctx, OpPay, http.MethodPost, http.StatusAccepted, payment, stationID, "payments")
}

// ScanQRCode makes a driver scan the QR code of the station and pay on the web
// page behind it (OCPP 2.1 use case C25). scan is a JSON object, as ADR 0031
// describes it. A nil error does not say that the page took the payment.
func (c *Client) ScanQRCode(ctx context.Context, stationID string, scan json.RawMessage) error {
	return c.stationObject(ctx, OpScanQRCode, http.MethodPost, http.StatusAccepted, scan, stationID, "qr-code-scans")
}

// stationObject sends body, a JSON object, to a resource of the station.
func (c *Client) stationObject(
	ctx context.Context,
	operation, method string,
	want int,
	body json.RawMessage,
	stationID, resource string,
) error {
	if stationID == "" || !isObject(body) {
		return fmt.Errorf("%w: %s: a station id and a JSON object are required", ErrInvalidArgument, operation)
	}

	return c.do(ctx, operation, method, want, body, "stations", stationID, resource)
}

// isObject reports whether text is one JSON object.
func isObject(text json.RawMessage) bool {
	var object map[string]json.RawMessage

	return json.Unmarshal(text, &object) == nil && object != nil
}

// do sends one request with a JSON body and checks the status.
func (c *Client) do(
	ctx context.Context,
	operation, method string,
	want int,
	body any,
	segments ...string,
) error {
	return c.exchange(ctx, exchange{operation: operation, method: method, want: want, body: body}, segments...)
}

// exchange is one request to the adapter.
type exchange struct {
	operation, method string
	// body is the request body, as JSON.
	body any
	// answer reads the JSON body of an answer 200. Nil means that the operation
	// has no such answer.
	answer func([]byte) error
	// query are the parameters after the path. Nil means none.
	query url.Values
	// want is the status of a success without a body.
	want int
}

func (c *Client) exchange(ctx context.Context, call exchange, segments ...string) error {
	operation := call.operation

	encoded, err := json.Marshal(call.body)
	if err != nil {
		return fmt.Errorf("control: %s: encode body: %w", operation, err)
	}

	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		call.method,
		c.endpoint(call.query, segments...),
		bytes.NewReader(encoded),
	)
	if err != nil {
		return fmt.Errorf("control: %s: build request: %w", operation, err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("control: %s: %w: %w", operation, api.ErrSetup, err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusOK && call.answer != nil {
		return call.readAnswer(resp.Body)
	}

	if resp.StatusCode == call.want {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBody))

		return nil
	}

	return decodeError(operation, resp)
}

// readAnswer reads the body of an answer 200. An answer that breaks the
// specification is a fault of the CSMS, and any other error one of the setup.
func (e exchange) readAnswer(body io.Reader) error {
	answer, err := io.ReadAll(io.LimitReader(body, maxErrorBody))
	if err != nil {
		// Without the error, which can hold a part of the answer.
		return fmt.Errorf("control: %s: %w: %w", e.operation, api.ErrSetup, errNotRead)
	}

	err = e.answer(answer)

	switch {
	case err == nil:
		return nil
	case len(api.BrokenRequirements(err)) > 0:
		return fmt.Errorf("control: %s: %w", e.operation, err)
	default:
		return fmt.Errorf("control: %s: %w: %w", e.operation, api.ErrSetup, err)
	}
}

// endpoint joins escaped path segments to the base URL under /v1, and adds query.
func (c *Client) endpoint(query url.Values, segments ...string) string {
	escaped := make([]string, 0, len(segments)+1)
	escaped = append(escaped, "v1")

	for _, segment := range segments {
		escaped = append(escaped, url.PathEscape(segment))
	}

	target := *c.base
	target.RawPath = c.base.EscapedPath() + "/" + strings.Join(escaped, "/")

	path, err := url.PathUnescape(target.RawPath)
	if err == nil {
		target.Path = path
	}

	if query != nil {
		target.RawQuery = query.Encode()
	}

	return target.String()
}

// decodeError builds an *Error from an adapter answer.
func decodeError(operation string, resp *http.Response) error {
	ctrlErr := &Error{Operation: operation, StatusCode: resp.StatusCode}

	var body struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	if readErr == nil && json.Unmarshal(raw, &body) == nil {
		ctrlErr.Code = body.Error
		ctrlErr.Message = body.Message
	}

	return ctrlErr
}
