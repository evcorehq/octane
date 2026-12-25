// SPDX-License-Identifier: MIT

package lifecycle

import _ "embed"

//go:embed test_certificate.pem
var testCertificate string

// TestCertificate returns the self-signed root certificate, in PEM form, that
// the operator steps ask the CSMS to send. Its private key does not exist any
// more, so nobody can sign with it.
func TestCertificate() string {
	return testCertificate
}
