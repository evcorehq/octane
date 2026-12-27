// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package transport_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/transport"
)

// issue returns a certificate for key that parent signed with parentKey. Without a
// parent it signs itself.
func issue(
	t *testing.T,
	template, parent *x509.Certificate,
	key, parentKey *ecdsa.PrivateKey,
) *x509.Certificate {
	t.Helper()

	template.SerialNumber = big.NewInt(1)
	template.NotBefore = time.Now().Add(-2 * time.Hour)
	template.BasicConstraintsValid = true

	if template.NotAfter.IsZero() {
		template.NotAfter = time.Now().Add(time.Hour)
	}

	if parent == nil {
		parent, parentKey = template, key
	}

	der, err := x509.CreateCertificate(rand.Reader, template, parent, key.Public(), parentKey)
	if err != nil {
		t.Fatal(err)
	}

	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}

	return certificate
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

// The server is at 127.0.0.1. Dial and ProbeTLS take its certificate only when the
// chain, the time and the name are right, also when the name is in the commonName.
func TestVerifyServer(t *testing.T) {
	t.Parallel()

	const address = "127.0.0.1"

	past := time.Now().Add(-time.Hour)

	for name, test := range map[string]struct {
		leaf      x509.Certificate
		untrusted bool
		alone     bool
		valid     bool
	}{
		"commonName":         {leaf: x509.Certificate{Subject: pkix.Name{CommonName: address}}, valid: true},
		"another commonName": {leaf: x509.Certificate{Subject: pkix.Name{CommonName: "localhost"}}},
		"no name":            {leaf: x509.Certificate{Subject: pkix.Name{Organization: []string{"EVCore"}}}},
		"subjectAltName wins": {leaf: x509.Certificate{
			Subject: pkix.Name{CommonName: address}, DNSNames: []string{"localhost"},
		}},
		"expired": {leaf: x509.Certificate{Subject: pkix.Name{CommonName: address}, NotAfter: past}},
		"only for clients": {leaf: x509.Certificate{
			Subject: pkix.Name{CommonName: address}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		}},
		"unknown CA":           {leaf: x509.Certificate{Subject: pkix.Name{CommonName: address}}, untrusted: true},
		"without intermediate": {leaf: x509.Certificate{Subject: pkix.Name{CommonName: address}}, alone: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rootKey, middleKey, leafKey := newKey(t), newKey(t), newKey(t)
			root := issue(t, &x509.Certificate{Subject: pkix.Name{CommonName: "root"}, IsCA: true}, nil, rootKey, nil)
			middle := issue(t, &x509.Certificate{Subject: pkix.Name{CommonName: "middle"}, IsCA: true},
				root, middleKey, rootKey)
			leaf := issue(t, &test.leaf, middle, leafKey, middleKey)

			chain := [][]byte{leaf.Raw, middle.Raw}
			if test.alone {
				chain = chain[:1]
			}

			server := httptest.NewUnstartedServer(basicAuthHandler(http.StatusUnauthorized))
			server.TLS = &tls.Config{
				MinVersion:   tls.VersionTLS12,
				Certificates: []tls.Certificate{{Certificate: chain, PrivateKey: leafKey}},
			}
			server.StartTLS()
			t.Cleanup(server.Close)

			roots := x509.NewCertPool()
			if !test.untrusted {
				roots.AddCert(root)
			}

			endpoint := strings.Replace(server.URL, "https", "wss", 1)
			config := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}

			_, dialErr := transport.Dial(t.Context(), endpoint, transport.DialOptions{
				TLSConfig: config,
				BasicAuth: &transport.BasicAuth{Username: stationIdentity, Password: []byte(binaryPassword)},
			})
			_, probeErr := transport.ProbeTLS(t.Context(), endpoint, config)

			for call, err := range map[string]error{"Dial": dialErr, "ProbeTLS": probeErr} {
				_, refused := errors.AsType[*transport.TLSValidationError](err)
				if refused == test.valid || (err == nil) != test.valid {
					t.Errorf("%s: error %v, want valid %t", call, err, test.valid)
				}
			}

			if config.InsecureSkipVerify {
				t.Error("the configuration of the caller changed")
			}
		})
	}
}
