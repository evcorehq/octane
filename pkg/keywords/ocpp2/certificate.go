// SPDX-License-Identifier: MIT

package ocpp2

import (
	"errors"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// errOtherCertificate is returned when the CSMS sends another certificate
// than the one of the operator step.
var errOtherCertificate = errors.New("want the certificate of the operator step")

// checkCertificate checks a value that the story writes as "<certificate>".
// With a control endpoint it must be the certificate of the operator step. A
// person may choose another one.
func checkCertificate(state api.State, value any) error {
	text, ok := value.(string)
	if !ok {
		return lifecycle.ErrNoCertificate
	}

	got, err := lifecycle.ParseCertificate(text)
	if err != nil {
		return err
	}

	if state.Control() == nil {
		return nil
	}

	want, err := lifecycle.ParseCertificate(lifecycle.TestCertificate())
	if err != nil {
		return err
	}

	if !got.Equal(want) {
		return errOtherCertificate
	}

	return nil
}
