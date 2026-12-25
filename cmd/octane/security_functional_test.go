// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"encoding/pem"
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

	t.Setenv(stationPasswordEnv, testStationPassword)

	got, err := newSecurity(&runFlagsT{
		csmsBasicAuthEndpoint: "ws://csms:8082",
		csmsTLSEndpoint:       "wss://csms:8443",
		csmsCAFile:            caFile,
	})
	if err != nil {
		t.Fatalf("newSecurity: %v", err)
	}

	if got.BasicAuthURL != "ws://csms:8082" || got.TLSURL != "wss://csms:8443" ||
		got.StationPassword != testStationPassword || got.RootCAs == nil {
		t.Errorf("newSecurity = %+v", got)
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

	for name, args := range map[string][]string{
		"TLS endpoint without TLS": {"--csms-tls-endpoint", "ws://csms:8443"},
		"Basic auth endpoint":      {"--csms-basic-auth-endpoint", "http://csms"},
		"missing CA file":          {"--csms-ca-file", filepath.Join(dir, "missing.pem")},
		"CA file without PEM":      {"--csms-ca-file", notPEM},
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
