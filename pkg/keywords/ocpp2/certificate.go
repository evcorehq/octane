// SPDX-License-Identifier: MIT

package ocpp2

import (
	"crypto/x509"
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
	certificates, err := lifecycle.ParseCertificates(text)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoCertificate, err)
	}

	if len(certificates) != 1 {
		return nil, fmt.Errorf("%w, got %d", errNoCertificate, len(certificates))
	}

	return certificates[0], nil
}
