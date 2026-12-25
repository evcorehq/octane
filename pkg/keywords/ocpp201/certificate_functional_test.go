// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp201_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

const (
	installs           = `InstallCertificate {"certificateType": "CSMSRootCertificate", "certificate": "<certificate>"}`
	asksCertificate    = `the operator asks the CSMS to send ` + installs + ` to station "CP01"`
	expectsCertificate = `the CSMS sends ` + installs + ` to station "CP01" within 1 second`
)

// certificateCall returns the InstallCertificateRequest with certificate.
func certificateCall(t *testing.T, certificate string) string {
	t.Helper()

	text, err := json.Marshal(certificate)
	if err != nil {
		t.Fatal(err)
	}

	return `[2,"c1","InstallCertificate",{"certificateType":"CSMSRootCertificate","certificate":` + string(text) + `}]`
}

// The operator gives the CSMS the root certificate of OCTANE, and the CSMS
// sends that one.
func Test_certificate_installed(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.pass(t, asksCertificate)

	calls := s.control.Calls()
	if len(calls) != 1 || !strings.Contains(strings.Join(calls[0].Args, " "), "BEGIN CERTIFICATE") {
		t.Errorf("control calls = %v, want a certificate", calls)
	}

	s.csms(t, certificateCall(t, strings.TrimSpace(lifecycle.TestCertificate())))
	s.pass(t, expectsCertificate)
}

// A text that is no certificate fails the step.
func Test_certificate_invalid(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"none",
		"-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n",
	} {
		s := newScript()
		s.csms(t, certificateCall(t, text))
		s.fail(t, expectsCertificate, "one X.509 certificate in PEM form")
	}
}
