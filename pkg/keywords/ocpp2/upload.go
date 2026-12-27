// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	// uploadedFile is the content of the file that a station uploads.
	uploadedFile = "OCTANE test log\n"
	// uploadedName is the name of that file, as in the GetLogResponse of the
	// stories.
	uploadedName = "diagnostics.log"
	// anySuccess is the status of a step that takes each status from 200 to
	// 299.
	anySuccess = "2xx"
	// statusClass is the number of statuses in a class such as 2xx.
	statusClass = 100
)

var (
	errNoLocation = errors.New("the location must be an http or https URL")
	errStatus     = errors.New("the server answered with another HTTP status")
)

// stationUploads returns the keyword function of these steps:
//
//	station {station:string} uploads a file to {location:string} and gets HTTP status {status:string}
//	station {station:string} uploads a file to {location:string} without credentials and gets HTTP status {status:string}
//
// The station sends a small file with HTTP POST, as for a GetLogRequest (OCPP
// 2.1 Part 2, N01.FR.19, N01.FR.21 and N01.FR.26 to N01.FR.28). It uses the userinfo of the location for
// HTTP Basic authentication. The status is a number, or 2xx for each success.
func stationUploads(setUser func(*url.URL)) api.Func {
	return func(ctx context.Context, state api.State, args api.Args) error {
		station := args.String("station")

		location, err := locationOf(state, station, args.String("location"))
		if err != nil {
			return fmt.Errorf("station %q: upload: %w", station, err)
		}

		setUser(location)

		if strings.HasSuffix(location.String(), "/") {
			location = location.JoinPath(uploadedName)
		}

		got, err := request(ctx, state, http.MethodPost, location, uploadedFile)
		if err != nil {
			return fmt.Errorf("station %q: upload to %s: %w", station, location.Redacted(), err)
		}

		if err := checkStatus(got, args.String("status")); err != nil {
			return fmt.Errorf("station %q: upload to %s: %w", station, location.Redacted(), err)
		}

		state.Logf("station %q uploaded a file to %s: HTTP status %d", station, location.Redacted(), got)

		return nil
	}
}

// keepUser lets a station use the userinfo of a location, and dropUser does not.
func keepUser(*url.URL) {}

func dropUser(location *url.URL) { location.User = nil }

// driverOpens implements:
//
//	a driver of station {station:string} opens {location:string} and gets HTTP status {status:string}
//
// The driver opens a page that the CSMS named, such as a receipt (OCPP 2.1 Part
// 2, C21.FR.03). The status is as in stationUploads.
func driverOpens(ctx context.Context, state api.State, args api.Args) error {
	location, err := locationOf(state, args.String("station"), args.String("location"))
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}

	got, err := request(ctx, state, http.MethodGet, location, "")
	if err == nil {
		err = checkStatus(got, args.String("status"))
	}

	if err != nil {
		return fmt.Errorf("open %s: %w", location.Redacted(), err)
	}

	state.Logf("a driver opened %s: HTTP status %d", location.Redacted(), got)

	return nil
}

// locationOf returns the URL that text holds, or that the story keeps under
// the name in text. Only a value that the story kept can be one of the CSMS, so
// everything else that is wrong is a mistake of the story.
func locationOf(state api.State, station, text string) (*url.URL, error) {
	name, _ := bracketed(text)
	_, isKept := keptValue(state, name)

	value, err := buildText(state, station, text)
	if err != nil {
		return nil, storyMistake(err)
	}

	// The text of an URL that does not parse can hold a password.
	location, err := url.Parse(fmt.Sprint(value))
	if err != nil || location.Host == "" || !strings.HasPrefix(location.Scheme, "http") {
		if !isKept {
			return nil, storyMistake(errNoLocation)
		}

		return nil, errNoLocation
	}

	return location, nil
}

// request sends one HTTP request and returns the status of the answer.
func request(ctx context.Context, state api.State, method string, location *url.URL, body string) (int, error) {
	return exchange(ctx, state, method, location, body, func(io.Reader) error { return nil })
}

// exchange sends one HTTP request, gives the body of the answer to read, and
// returns the status. It trusts the servers that the station trusts, and uses the
// proxy of the environment.
func exchange(
	ctx context.Context,
	state api.State,
	method string,
	location *url.URL,
	body string,
	read func(io.Reader) error,
) (int, error) {
	// net/http makes the Authorization header from the userinfo of the URL.
	request, err := http.NewRequestWithContext(ctx, method, location.String(), strings.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("build the request: %w", errors.Unwrap(err))
	}

	request.Header.Set("Content-Type", "text/plain")

	client := http.Client{Transport: &http.Transport{
		Proxy:             http.ProxyFromEnvironment,
		DisableKeepAlives: true,
		TLSClientConfig:   &tls.Config{RootCAs: state.Security().RootCAs, MinVersion: tls.VersionTLS12},
	}}

	// A station uploads a file to the location that it got, and to no other one.
	if method != http.MethodGet {
		request.Header.Set("Content-Disposition", `form-data; name="uploadedfile"; filename="`+uploadedName+`"`)

		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}

	response, err := client.Do(request)
	if err != nil {
		return 0, fmt.Errorf("send the request: %w", err)
	}

	if err := errors.Join(read(response.Body), response.Body.Close()); err != nil {
		return 0, fmt.Errorf("read the answer: %w", err)
	}

	return response.StatusCode, nil
}

// checkStatus checks that got is the status that a step wants.
func checkStatus(got int, want string) error {
	if strconv.Itoa(got) == want || want == anySuccess && got/statusClass == http.StatusOK/statusClass {
		return nil
	}

	return fmt.Errorf("%w: %d, want %s", errStatus, got, want)
}
