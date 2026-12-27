// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/crypto/ocsp"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	// nameEXIMessage is a message of ISO 15118 in EXI and base64.
	nameEXIMessage = "exi-message"
	// prefixOCSPResponse comes before the name of the hash data that an OCSP
	// response is about.
	prefixOCSPResponse = "ocsp-response:"
	// exiHeader is the first byte of each EXI message of ISO 15118: version 1,
	// and no options in the message (EXI 1.0, section 5).
	exiHeader = 0x80
	// fieldSerialNumber is the field of OCSPRequestDataType that names the
	// certificate.
	fieldSerialNumber = "serialNumber"
	hexadecimal       = 16
	// maxRequestList is the largest list of OCSP requests that OCTANE reads.
	maxRequestList = 1 << 20
)

var (
	errNotEXI       = errors.New("the text is no EXI message in base64")
	errNotOCSP      = errors.New("the text is no successful OCSP response in DER and base64 (RFC 6960)")
	errNotText      = errors.New("the value is no text")
	errNotHashData  = errors.New("the value is no OCSPRequestDataType, and no list of them")
	errOtherSubject = errors.New("the OCSP response is about another certificate")
	errNotAsked     = errors.New("the CSMS did not ask the OCSP responder about the certificate")
)

//go:embed exi/*.exi
var recordedRequests embed.FS

// evRequest returns the recorded request of an EV that name stands for, in
// base64. It reports false when there is none.
func evRequest(name string) (string, bool) {
	message, err := recordedRequests.ReadFile("exi/" + name + ".exi")

	return base64.StdEncoding.EncodeToString(message), err == nil
}

// checkEXI checks that got holds an EXI message. It reads the header only: the
// station does not read the message either, but gives it to the EV.
func checkEXI(got any) error {
	message, err := decodeText(got)
	if err != nil {
		return fmt.Errorf("%w: %w", errNotEXI, err)
	}

	if len(message) <= 1 || message[0] != exiHeader {
		return fmt.Errorf("%w: it does not start with the byte 0x%x and a body", errNotEXI, exiHeader)
	}

	return nil
}

// decodeText returns what got, a text in base64, holds.
func decodeText(got any) ([]byte, error) {
	text, ok := got.(string)
	if !ok {
		return nil, errNotText
	}

	return base64.StdEncoding.DecodeString(text) //nolint:wrapcheck // the callers say what they want
}

// checkOCSPResponse checks that got is an OCSPResponse (RFC 6960) in DER and
// base64, with the status of the certificate in hashData (OCPP 2.x Part 2,
// M06.FR.08 and M06.FR.09).
func checkOCSPResponse(got, hashData any) error {
	wanted, err := serialNumbers(hashData)
	if err != nil {
		return storyMistake(err)
	}

	encoded, err := decodeText(got)
	if err != nil {
		return fmt.Errorf("%w: %w", errNotOCSP, err)
	}

	// Without an issuer the signature is checked with the certificate in the
	// response, if there is one. The station checks the signer.
	response, err := ocsp.ParseResponse(encoded, nil)
	if err != nil {
		return fmt.Errorf("%w: %w", errNotOCSP, err)
	}

	for _, serial := range wanted {
		if serial.Cmp(response.SerialNumber) == 0 {
			return nil
		}
	}

	return fmt.Errorf("%w: serial number %x", errOtherSubject, response.SerialNumber)
}

// csmsAskedResponder implements:
//
//	the CSMS has asked the OCSP responder of {location:string} about {certificates:string}
//
// certificates names an OCSPRequestDataType or a list of them. The location
// has the list of the requests that the OCSP responder has got, in JSON. Each
// certificate must be in it. A CSMS may use a cached response (C07.FR.05), so
// the request can be from an earlier story.
func csmsAskedResponder(ctx context.Context, state api.State, args api.Args) error {
	name := args.String("certificates")

	data, err := buildText(state, "", name)
	if err != nil {
		return fmt.Errorf("the certificates %q: %w", name, storyMistake(err))
	}

	wanted, err := serialNumbers(data)
	if err != nil {
		return fmt.Errorf("the certificates %q: %w", name, storyMistake(err))
	}

	location, err := locationOf(state, "", args.String("location"))
	if err != nil {
		return fmt.Errorf("the OCSP requests: %w", err)
	}

	// The list comes from the lab, not from the CSMS.
	asked, err := askedSerials(ctx, state, location)
	if err != nil {
		err = storyMistake(err)

		return fmt.Errorf("the OCSP requests of %s: %w", location.Redacted(), err)
	}

	for _, serial := range wanted {
		if !asked[serial.String()] {
			return fmt.Errorf("%w with serial number %x; it asked about %d others", errNotAsked, serial, len(asked))
		}
	}

	state.Logf("the CSMS asked the OCSP responder about %d certificates", len(wanted))

	return nil
}

// askedSerials reads the list of OCSP requests, and returns the serial numbers
// in decimal form.
func askedSerials(ctx context.Context, state api.State, location *url.URL) (map[string]bool, error) {
	var body []byte

	status, err := exchange(ctx, state, http.MethodGet, location, "", func(answer io.Reader) (err error) {
		body, err = io.ReadAll(io.LimitReader(answer, maxRequestList))

		return err
	})
	if err != nil {
		return nil, err
	}

	if status != http.StatusOK {
		return nil, fmt.Errorf("%w: %d, want %d", errStatus, status, http.StatusOK)
	}

	var list []any
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("read the list: %w", err)
	}

	serials, err := serialNumbers(list)
	if err != nil {
		return nil, err
	}

	asked := make(map[string]bool, len(serials))
	for _, serial := range serials {
		asked[serial.String()] = true
	}

	return asked, nil
}

// serialNumbers returns the serial numbers of an OCSPRequestDataType, or of a
// list of them. Only the serial number names the certificate in both the hash
// data and the OCSP request, because their hash algorithms can differ.
func serialNumbers(value any) ([]*big.Int, error) {
	list, ok := value.([]any)
	if !ok {
		list = []any{value}
	}

	serials := make([]*big.Int, 0, len(list))

	for _, item := range list {
		data, ok := item.(map[string]any)
		if !ok {
			return nil, errNotHashData
		}

		text := strings.TrimSpace(fmt.Sprint(data[fieldSerialNumber]))

		serial, ok := new(big.Int).SetString(text, hexadecimal)
		if !ok {
			return nil, fmt.Errorf("%w: %s %q", errNotHashData, fieldSerialNumber, text)
		}

		serials = append(serials, serial)
	}

	return serials, nil
}
