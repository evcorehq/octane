// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package lifecycle

import (
	"errors"
	"strings"
	"testing"
)

// FuzzParseCertificates checks the chain that a CSMS signs for a station: a
// list with a certificate, or an errNoCertificateChain.
func FuzzParseCertificates(f *testing.F) {
	root := TestCertificate()

	for _, seed := range []string{
		"", root, root + root, root + "x", "x" + root,
		strings.Replace(root, "MII", "MI I", 1) + root, strings.ReplaceAll(root, "\n", "\r\n"),
		"-----BEGIN CERTIFICATE-----\nMAA=\n-----END CERTIFICATE-----\n",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, chain string) {
		certificates, err := ParseCertificates(chain)
		if err != nil {
			if certificates != nil || !errors.Is(err, errNoCertificateChain) {
				t.Fatalf("ParseCertificates(%q) = %v, %v", chain, certificates, err)
			}

			return
		}

		if len(certificates) == 0 || len(certificates) != strings.Count(chain, "-----BEGIN CERTIFICATE-----") {
			t.Fatalf("ParseCertificates(%q) = %d certificates", chain, len(certificates))
		}
	})
}
