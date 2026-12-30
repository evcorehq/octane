// SPDX-License-Identifier: MIT

package adaptercheck

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// maxAnswer is the largest answer that the check reads.
const maxAnswer = 64 << 10

// ErrAddress is returned by [Run] when the address of the adapter is not an
// absolute http or https URL.
var ErrAddress = errors.New("the address must be an absolute http or https URL")

// Status is the result of one request.
type Status string

// The results of a request.
const (
	// Works means that the adapter answered as the contract says.
	Works Status = "works"

	// NotSupported means that the adapter cannot do the operation.
	NotSupported Status = "not supported"

	// Breaks means that the answer breaks the contract.
	Breaks Status = "breaks the contract"
)

// Result is the result of one request of the check.
type Result struct {
	Name    string `json:"name"`
	Request string `json:"request,omitempty"`
	Status  Status `json:"status"`

	// Detail says what was wrong, or why the adapter did not do the operation.
	Detail string `json:"detail,omitempty"`
}

// Run sends the requests of the check to the adapter at address. When token is
// not empty, it sends it as the bearer token, and checks that the adapter asks
// for it.
func Run(ctx context.Context, address, token string) ([]Result, error) {
	if !isHTTPAddress(address) {
		return nil, ErrAddress // without the address, which can hold a password
	}

	// Never the shared [http.DefaultTransport]: other code can close its idle
	// connections while a request takes one of them, and the request then fails.
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment}
	defer transport.CloseIdleConnections()

	check := checker{
		base:   strings.TrimRight(address, "/"),
		token:  token,
		client: &http.Client{Timeout: control.Timeout, Transport: transport, CheckRedirect: control.NoRedirect},
	}
	all := slices.Concat(requests(), wrongRequests())
	results := make([]Result, 0, len(all))

	for _, req := range all {
		if req.withoutToken && token == "" {
			continue
		}

		result, err := check.send(ctx, req)
		if ctx.Err() != nil {
			return nil, fmt.Errorf("check: %w", ctx.Err())
		}

		if len(results) == 0 && isDialError(err) {
			return nil, fmt.Errorf("the adapter does not run: %w", err)
		}

		results = append(results, result)
	}

	return results, nil
}

// isHTTPAddress says whether address is an http or https URL with a host.
func isHTTPAddress(address string) bool {
	base, err := url.Parse(address)

	return err == nil && base.Host != "" && (base.Scheme == "http" || base.Scheme == "https")
}

// isDialError says whether err means that nothing listens at the address.
func isDialError(err error) bool {
	dial, ok := errors.AsType[*net.OpError](err)

	return ok && dial.Op == "dial"
}

type checker struct {
	client      *http.Client
	base, token string
}

// send sends one request and judges the answer. The error is not nil when the
// adapter gave none.
func (c checker) send(ctx context.Context, want request) (Result, error) {
	result := Result{Name: want.name, Request: want.method + " " + want.path, Status: Breaks}

	req, err := http.NewRequestWithContext(ctx, want.method, c.base+want.path, strings.NewReader(want.body))
	if err != nil {
		result.Detail = err.Error()

		return result, nil
	}

	req.Header.Set("Content-Type", "application/json")

	if c.token != "" && !want.withoutToken {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		result.Detail = "no answer: " + err.Error()

		return result, err
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		result.Detail = "no whole answer: " + err.Error()

		return result, nil
	}

	result.Status, result.Detail = judge(want, resp.StatusCode, body)

	return result, nil
}

// judge compares an answer with the contract.
func judge(want request, status int, body []byte) (Status, string) {
	if status < http.StatusBadRequest {
		return judgeSuccess(want, status, body)
	}

	message, err := checkError(status, body)

	switch {
	case err != nil:
		return Breaks, err.Error()
	case status == want.want:
		return Works, ""
	case status == http.StatusNotImplemented && !want.withoutToken:
		return NotSupported, message
	case status == http.StatusBadGateway && want.refusable:
		return Works, "the CSMS refused it: " + message
	default:
		return Breaks, fmt.Sprintf("HTTP %d, want %d: %s", status, want.want, message)
	}
}

// judgeSuccess compares an answer that is no error with the contract.
func judgeSuccess(want request, status int, body []byte) (Status, string) {
	switch {
	case status == want.want:
		return Works, ""
	case status == http.StatusOK && want.password:
		return judgePassword(want, body)
	default:
		return Breaks, fmt.Sprintf("HTTP %d, want %d", status, want.want)
	}
}

// judgePassword checks an answer with the password that the CSMS made. A station
// of OCPP 1.6 gets it in hexadecimal form.
func judgePassword(want request, body []byte) (Status, string) {
	var answer struct {
		Password string `json:"basicAuthPassword"`
	}

	if json.Unmarshal(body, &answer) != nil || answer.Password == "" {
		return Breaks, "HTTP 200 without a basicAuthPassword"
	}

	if _, err := hex.DecodeString(answer.Password); want.hexadecimal && err != nil {
		return Breaks, "the basicAuthPassword is not in hexadecimal form"
	}

	version := api.OCPP21
	if want.hexadecimal {
		version = api.OCPP16
	}

	registration := api.StationRegistration{OCPPVersion: version.String()}
	if err := registration.CheckPassword(answer.Password); err != nil {
		return Breaks, strings.Join(api.BrokenRequirements(err), ", ") + ": " + err.Error()
	}

	return Works, "the CSMS made the password itself"
}

var (
	errStatus  = errors.New("the contract has no such status")
	errCode    = errors.New("wrong error code")
	errMessage = errors.New("the error answer has no message")
	errBody    = errors.New("the error answer is not a JSON object")
)

// checkError checks the form of an error answer, and returns its message.
func checkError(status int, body []byte) (string, error) {
	code, known := codes()[status]
	if !known {
		return "", fmt.Errorf("HTTP %d: %w", status, errStatus)
	}

	var answer struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}

	if err := json.Unmarshal(body, &answer); err != nil {
		return "", fmt.Errorf("HTTP %d: %w", status, errBody)
	}

	if answer.Error != code {
		return "", fmt.Errorf("HTTP %d: %w: %q, want %q", status, errCode, answer.Error, code)
	}

	if answer.Message == "" {
		return "", fmt.Errorf("HTTP %d: %w", status, errMessage)
	}

	return answer.Message, nil
}
