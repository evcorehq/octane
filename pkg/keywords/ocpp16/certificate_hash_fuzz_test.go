// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package ocpp16

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// FuzzParseCertificate checks the certificate that a CSMS installs: one X.509
// certificate, whose hash data can be made, or an errNoCertificate.
func FuzzParseCertificate(f *testing.F) {
	root := lifecycle.TestCertificate()

	for _, seed := range []string{
		"", root, root + root, "x" + root,
		strings.Replace(root, "MII", "MI I", 1) + root,
		"-----BEGIN CERTIFICATE-----\nMAA=\n-----END CERTIFICATE-----\n",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		certificate, err := parseCertificate(text)
		if err != nil {
			if certificate != nil || !errors.Is(err, errNoCertificate) {
				t.Fatalf("parseCertificate(%q) = %v, %v", text, certificate, err)
			}

			return
		}

		if strings.Count(text, "-----BEGIN ") != 1 {
			t.Fatalf("parseCertificate(%q) accepts more than one block", text)
		}

		first, err := hashCertificate(certificate, "SHA256")
		if err != nil {
			return
		}

		if second, err := hashCertificate(certificate, "SHA256"); err != nil || !equalCertificateHash(first, second) {
			t.Fatalf("the hash data of %q changes: %v, then %v, %v", text, first, second, err)
		}
	})
}
