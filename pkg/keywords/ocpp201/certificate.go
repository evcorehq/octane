// SPDX-License-Identifier: MIT

package ocpp201

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

var (
	// errNoCertificate is returned for a value that is not one X.509
	// certificate in PEM form.
	errNoCertificate = errors.New("want one X.509 certificate in PEM form")

	// errOtherCertificate is returned when the CSMS sends another certificate
	// than the one of the operator step.
	errOtherCertificate = errors.New("want the certificate of the operator step")
)

// checkCertificate checks a value that the story writes as "<certificate>".
// With a control endpoint it must be the certificate of the operator step. A
// person may choose another one.
func checkCertificate(state api.State, value any) error {
	text, ok := value.(string)
	if !ok {
		return errNoCertificate
	}

	got, err := parseCertificate(text)
	if err != nil {
		return err
	}

	if state.Control() == nil {
		return nil
	}

	want, err := parseCertificate(lifecycle.TestCertificate())
	if err != nil {
		return err
	}

	if !got.Equal(want) {
		return errOtherCertificate
	}

	return nil
}

func parseCertificate(text string) (*x509.Certificate, error) {
	block, rest := pem.Decode([]byte(text))
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errNoCertificate
	}

	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoCertificate, err)
	}

	return certificate, nil
}
