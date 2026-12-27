// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/adaptercheck"
	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestAdapterCheckCommand(t *testing.T) {
	limited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = w.Write([]byte(`{"error":"not_supported","message":"no API"}`))
	}))
	defer limited.Close()

	broken := httptest.NewServer(http.NotFoundHandler())
	defer broken.Close()

	profile := writeFile(t, t.TempDir(), "csms.yaml",
		"csmsEndpoint: "+strings.Replace(limited.URL, "http", "ws", 1)+"\ncontrolEndpoint: "+limited.URL+"\n")

	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"keeps the contract", []string{limited.URL}, exitcode.OK, "not supported"},
		{"connection profile", []string{"--connection", profile}, exitcode.OK, "no API"},
		{"breaks the contract", []string{broken.URL}, exitcode.TestFailed, "breaks the contract"},
		{"no address", nil, exitcode.ConfigError, "needs an address"},
		{"wrong address", []string{"localhost:8100"}, exitcode.ConfigError, "octane:"},
		{"address with a password", []string{"ftp://op:s3cret@h"}, exitcode.ConfigError, "http"},
		{
			"wrong address of the CSMS",
			[]string{limited.URL, "--csms-endpoint", "localhost:9000"},
			exitcode.ConfigError, "--csms-endpoint",
		},
		{
			"password in the address of the CSMS",
			[]string{limited.URL, "--csms-endpoint", "ws://CP01:s3cret%ss@h"},
			exitcode.ConfigError, "invalid URL escape",
		},
		{
			"no file with CAs",
			[]string{limited.URL, "--csms-ca-file", "missing.pem"},
			exitcode.ConfigError, "--csms-ca-file",
		},
		{"wrong format", []string{limited.URL, "--format", "xml"}, exitcode.ConfigError, "--format"},
	} {
		got := runOctane(t, append([]string{"adapter", "check"}, tc.args...)...)

		text := got.stdout + got.stderr
		if got.code != tc.code || !strings.Contains(text, tc.want) || strings.Contains(text, "s3cret") {
			t.Errorf("%s: code %d, stdout %q, stderr %q", tc.name, got.code, got.stdout, got.stderr)
		}
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestAdapterCheckCommand_JSON(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	got := runOctane(t, "adapter", "check", server.URL, "--format", "json")

	var results []adaptercheck.Result
	if err := json.Unmarshal([]byte(got.stdout), &results); err != nil {
		t.Fatalf("%v; stdout %q, stderr %q", err, got.stdout, got.stderr)
	}

	if got.code != exitcode.TestFailed || len(results) == 0 || results[0].Status != adaptercheck.Breaks {
		t.Errorf("code %d, results %+v", got.code, results)
	}
}

// The adapter did nothing wrong when no CSMS answers the station.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestAdapterCheckCommand_NoCSMS(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	got := runOctane(t, "adapter", "check", server.URL, "--csms-endpoint", "ws://127.0.0.1:1")
	if got.code != exitcode.ToolError || !strings.Contains(got.stderr, "connect the station") {
		t.Errorf("code %d, stdout %q, stderr %q", got.code, got.stdout, got.stderr)
	}
}
