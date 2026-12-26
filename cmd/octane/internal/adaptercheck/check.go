// SPDX-License-Identifier: MIT

package adaptercheck

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/evcorehq/octane/pkg/control"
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
	base, err := url.Parse(address)
	if err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		return nil, fmt.Errorf("%w: %q", ErrAddress, address)
	}

	// Never the shared [http.DefaultTransport]: other code can close its idle
	// connections while a request takes one of them, and the request then fails.
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment}
	defer transport.CloseIdleConnections()

	check := checker{
		base:   strings.TrimRight(address, "/"),
		token:  token,
		client: &http.Client{Timeout: control.Timeout, Transport: transport},
	}
	results := make([]Result, 0, len(requests())+len(wrongRequests()))

	for _, req := range append(requests(), wrongRequests()...) {
		if req.withoutToken && token == "" {
			continue
		}

		results = append(results, check.send(ctx, req))

		if ctx.Err() != nil {
			return nil, fmt.Errorf("check: %w", ctx.Err())
		}
	}

	return results, nil
}

type checker struct {
	client      *http.Client
	base, token string
}

// send sends one request and judges the answer.
func (c checker) send(ctx context.Context, want request) Result {
	result := Result{Name: want.name, Request: want.method + " " + want.path, Status: Breaks}

	req, err := http.NewRequestWithContext(ctx, want.method, c.base+want.path, strings.NewReader(want.body))
	if err != nil {
		result.Detail = err.Error()

		return result
	}

	req.Header.Set("Content-Type", "application/json")

	if c.token != "" && !want.withoutToken {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		result.Detail = "no answer: " + err.Error()

		return result
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		result.Detail = "no whole answer: " + err.Error()

		return result
	}

	result.Status, result.Detail = judge(want, resp.StatusCode, body)

	return result
}

// judge compares an answer with the contract.
func judge(want request, status int, body []byte) (Status, string) {
	if status < http.StatusBadRequest {
		if status == want.want {
			return Works, ""
		}

		return Breaks, fmt.Sprintf("HTTP %d, want %d", status, want.want)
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
