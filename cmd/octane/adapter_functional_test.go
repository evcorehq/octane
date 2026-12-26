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
		{"wrong format", []string{limited.URL, "--format", "xml"}, exitcode.ConfigError, "--format"},
	} {
		got := runOctane(t, append([]string{"adapter", "check"}, tc.args...)...)
		if got.code != tc.code || !strings.Contains(got.stdout+got.stderr, tc.want) {
			t.Errorf("%s: code %d, stdout %q, stderr %q", tc.name, got.code, got.stdout, got.stderr)
		}
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestAdapterCheckCommand_JSON(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	// The station cannot connect either, so the last result breaks too.
	got := runOctane(t, "adapter", "check", server.URL, "--format", "json",
		"--csms-endpoint", strings.Replace(server.URL, "http", "ws", 1))

	var results []adaptercheck.Result
	if err := json.Unmarshal([]byte(got.stdout), &results); err != nil {
		t.Fatalf("%v; stdout %q, stderr %q", err, got.stdout, got.stderr)
	}

	last := results[len(results)-1]
	if got.code != exitcode.TestFailed || !strings.Contains(last.Name, "arrives") ||
		last.Status != adaptercheck.Breaks {
		t.Errorf("code %d, last result %+v", got.code, last)
	}
}
