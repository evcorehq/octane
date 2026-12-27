// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

const testStationPassword = "00112233445566778899aabbccddeeff"

func TestNewSecurity(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()

	block := &pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}
	caFile := writeFile(t, t.TempDir(), "ca.pem", string(pem.EncodeToMemory(block)))

	files := stationFiles(t, "SN-0001")

	t.Setenv(stationPasswordEnv, testStationPassword)

	got, err := newSecurity(&runFlagsT{
		csmsBasicAuthEndpoint: "ws://csms:8082",
		csmsTLSEndpoint:       "wss://csms:8443",
		csmsCAFile:            caFile,

		csmsClientCertificateEndpoint: "wss://csms:8444",
		stationCertFile:               files.certificate,
		stationKeyFile:                files.key,
		stationExpiredCertFile:        files.certificate,

		csmsTLSECDSAEndpoint:               "wss://csms:8445",
		csmsClientCertificateECDSAEndpoint: "wss://csms:8446",
	})
	if err != nil {
		t.Fatalf("newSecurity: %v", err)
	}

	if got.BasicAuthURL != "ws://csms:8082" || got.TLSURL != "wss://csms:8443" ||
		got.StationPassword != testStationPassword || got.RootCAs == nil {
		t.Errorf("newSecurity = %+v", got)
	}

	if got.TLSECDSAURL != "wss://csms:8445" || got.ClientCertificateECDSAURL != "wss://csms:8446" {
		t.Errorf("ECDSA endpoints = %q, %q", got.TLSECDSAURL, got.ClientCertificateECDSAURL)
	}

	if got.ExpiredCertificate == nil || got.OtherCertificate != nil {
		t.Errorf("invalid certificates = %v, %v", got.ExpiredCertificate, got.OtherCertificate)
	}

	certificate, err := got.Certificate()
	if err != nil || certificate.Leaf.Subject.CommonName != "SN-0001" ||
		got.ClientCertificateURL != "wss://csms:8444" {
		t.Errorf("station certificate = %+v, %v; endpoint %q", certificate, err, got.ClientCertificateURL)
	}
}

// keyPair names the files of a certificate and its private key.
type keyPair struct{ certificate, key string }

// stationFiles writes a self-signed station certificate and its private key.
func stationFiles(t *testing.T, serialNumber string) keyPair {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: serialNumber, Organization: []string{"Example CPO"}},
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}

	secret, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	encode := func(kind string, bytes []byte) string {
		return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: bytes}))
	}

	return keyPair{
		certificate: writeFile(t, dir, "station.pem", encode("CERTIFICATE", der)),
		key:         writeFile(t, dir, "station.key", encode("PRIVATE KEY", secret)),
	}
}

func TestNewSecurity_NothingSet(t *testing.T) {
	t.Setenv(stationPasswordEnv, "")

	got, err := newSecurity(&runFlagsT{})
	if err != nil || got != (api.Security{}) {
		t.Errorf("newSecurity = %+v, %v; want the zero value", got, err)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_SecurityErrors(t *testing.T) {
	dir := t.TempDir()
	config := writeFile(t, dir, "octane.yml", "ocppVersion: \"1.6\"\n")
	notPEM := writeFile(t, dir, "ca.pem", "not a certificate")
	unnamed, named := stationFiles(t, ""), stationFiles(t, "SN-0001")

	for name, args := range map[string][]string{
		"CSMS endpoint without ws": {"--csms-endpoint", "localhost:9210"},
		"TLS endpoint without TLS": {"--csms-tls-endpoint", "ws://csms:8443"},
		"ECDSA endpoint":           {"--csms-tls-ecdsa-endpoint", "ws://csms:8445"},
		"Basic auth endpoint":      {"--csms-basic-auth-endpoint", "http://csms"},
		"missing CA file":          {"--csms-ca-file", filepath.Join(dir, "missing.pem")},
		"CA file without PEM":      {"--csms-ca-file", notPEM},

		"client certificate endpoint": {"--csms-client-certificate-endpoint", "ws://csms:8444"},
		"client certificate ECDSA":    {"--csms-client-certificate-ecdsa-endpoint", "ws://csms:8446"},
		"certificate without key":     {"--station-cert-file", unnamed.certificate},
		"key without certificate":     {"--station-key-file", unnamed.key},
		"expired without key":         {"--station-expired-cert-file", unnamed.certificate},
		"other without key":           {"--station-other-cert-file", unnamed.certificate},
		"other of the same station": {
			"--station-cert-file", named.certificate, "--station-key-file", named.key,
			"--station-other-cert-file", named.certificate,
		},
		"certificate without a name": {"--station-cert-file", unnamed.certificate, "--station-key-file", unnamed.key},
	} {
		got := runOctane(t, append([]string{"--config", config, "run"}, args...)...)
		if got.code != exitcode.ConfigError {
			t.Errorf("%s: exit code %d, want %d; stderr %q", name, got.code, exitcode.ConfigError, got.stderr)
		}
	}

	t.Setenv(stationPasswordEnv, "short")

	got := runOctane(t, "--config", config, "run")
	if got.code != exitcode.ConfigError {
		t.Errorf("bad password: exit code %d, want %d", got.code, exitcode.ConfigError)
	}
}
