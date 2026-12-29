// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

const textStationPassword = "secret-of-CP01-ok" //nolint:gosec // for tests only

// One address is enough for the default security profile (ADR 0048).
func TestNewSecurity_defaultProfileAddress(t *testing.T) {
	t.Setenv(stationPasswordEnv, textStationPassword)

	files := stationFiles(t, "SN-0001")

	for name, test := range map[string]struct {
		flags runFlagsT
		want  string
	}{
		"profile 0": {runFlagsT{csmsEndpoint: "wss://csms:1"}, "wss://csms:1"},
		"profile 1": {runFlagsT{csmsEndpoint: "ws://csms:1", securityProfile: 1}, "ws://csms:1"},
		"profile 1 with its own address": {
			runFlagsT{csmsEndpoint: "wss://csms:1", csmsBasicAuthEndpoint: "ws://csms:2", securityProfile: 1}, "ws://csms:2",
		},
		"profile 2": {runFlagsT{csmsEndpoint: "wss://csms:1", securityProfile: 2}, "wss://csms:1"},
		"profile 2 with its own address": {
			runFlagsT{csmsEndpoint: "ws://csms:1", csmsTLSEndpoint: "wss://csms:3", securityProfile: 2}, "wss://csms:3",
		},
		"profile 3": {runFlagsT{csmsEndpoint: "wss://csms:1", securityProfile: 3}, "wss://csms:1"},
		"profile 3 at the address of profile 2": {
			runFlagsT{csmsEndpoint: "wss://csms:1", csmsTLSEndpoint: "wss://csms:3", securityProfile: 3}, "wss://csms:3",
		},
	} {
		test.flags.stationCertFile, test.flags.stationKeyFile = files.certificate, files.key

		security, err := newSecurity(&test.flags)
		if err != nil {
			t.Errorf("%s: %v", name, err)

			continue
		}

		got, err := security.Endpoint(security.DefaultProfile, test.flags.csmsEndpoint)
		if got != test.want || err != nil {
			t.Errorf("%s: address %q, %v; want %q", name, got, err, test.want)
		}
	}
}

// With profile 3 as the default, a story about profile 2 still says what it
// needs.
func TestNewSecurity_defaultProfileKeepsOtherProfiles(t *testing.T) {
	t.Setenv(stationPasswordEnv, "")

	files := stationFiles(t, "SN-0001")

	security, err := newSecurity(&runFlagsT{
		csmsEndpoint: "wss://csms:1", securityProfile: 3,
		stationCertFile: files.certificate, stationKeyFile: files.key,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := security.Endpoint(api.SecurityProfileTLS, "wss://csms:1"); !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("profile 2: %v, want ErrNotSupported", err)
	}
}

// A default that cannot work ends before the first story, and names the setting.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_DefaultProfileErrors(t *testing.T) {
	config := writeFile(t, t.TempDir(), "octane.yml", "storiesDir: .\n")

	for name, test := range map[string]struct {
		password string
		args     []string
		want     string
	}{
		"unknown profile":       {textStationPassword, []string{"--security-profile", "4"}, "--security-profile: "},
		"no password":           {"", []string{"--security-profile", "1", "--csms-endpoint", "ws://csms"}, stationPasswordEnv},
		"profile 1 with TLS":    {textStationPassword, []string{"--security-profile", "1", "--csms-endpoint", "wss://csms"}, "use 2"},
		"profile 1, https":      {textStationPassword, []string{"--security-profile", "1", "--csms-endpoint", "https://csms"}, "a ws URL"},
		"profile 1, no address": {textStationPassword, []string{"--security-profile", "1"}, "a ws URL"},
		"profile 2, no TLS":     {textStationPassword, []string{"--security-profile", "2", "--csms-endpoint", "ws://csms"}, "wss URL"},
		"profile 3, no TLS":     {"", []string{"--security-profile", "3", "--csms-endpoint", "ws://csms"}, "wss URL"},
		"no certificate":        {"", []string{"--security-profile", "3", "--csms-endpoint", "wss://csms"}, "--station-cert-file"},
		"user in the URL":       {textStationPassword, []string{"--security-profile", "1", "--csms-endpoint", "ws://u:s3cret@csms"}, "has a user"},
		"identity with colon":   {"", []string{"--station-id", "CP:01"}, "--station-id: "},
		"long password, 1.6": {
			"a-password-of-24-letters",
			[]string{"--security-profile", "1", "--csms-endpoint", "ws://csms", "--ocpp-version", "1.6"},
			"20 bytes",
		},
	} {
		t.Setenv(stationPasswordEnv, test.password)

		got := runOctane(t, append([]string{"--config", config, "run"}, test.args...)...)
		if got.code != exitcode.ConfigError || !strings.Contains(got.stderr, test.want) {
			t.Errorf(
				"%s: exit code %d, stderr %q; want %d and %q",
				name,
				got.code,
				got.stderr,
				exitcode.ConfigError,
				test.want,
			)
		}

		if strings.Contains(got.stderr, "s3cret") ||
			test.password != "" && strings.Contains(got.stderr, test.password) {
			t.Errorf("%s: stderr shows the password: %q", name, got.stderr)
		}
	}
}

// A run against a CSMS that wants a password and its own identity. No output
// and no report shows the password.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_DefaultProfile(t *testing.T) {
	const story = `Meta
    Name:  Station connects
    Id:    station_connects
    Tags:  ocpp2.0.1, helper
    Stations: 1

Scenario: The station connects
    When  station "CP01" connects to the CSMS
    Then  station "CP01" is in the connected state

Teardown
    Disconnect station "CP01"
`

	csms := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, _ := r.BasicAuth()
		if user != "EVSE-7" || password != textStationPassword || r.URL.Path != "/ocpp/EVSE-7" {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"ocpp2.0.1"}})
		if err != nil {
			return
		}

		// Reading answers the close frame of the station.
		_, _, _ = conn.Read(r.Context())
		_ = conn.CloseNow()
	}))
	defer csms.Close()

	dir := t.TempDir()
	path := writeFile(t, dir, "station_connects.story", story)
	config := writeFile(t, dir, "octane.yml", "storiesDir: .\n")
	endpoint := "ws" + strings.TrimPrefix(csms.URL, "http") + "/ocpp"

	for name, test := range map[string]struct {
		password string
		code     int
	}{
		"right password": {textStationPassword, exitcode.OK},
		"wrong password": {"another-password-of-CP01", exitcode.TestFailed},
	} {
		t.Setenv(stationPasswordEnv, test.password)

		reports := filepath.Join(dir, name)

		got := runOctane(
			t, "--config", config, "--no-cache", "run", path, "--csms-endpoint", endpoint, "--security-profile", "1",
			"--station-id", "EVSE-7", "--report-dir", reports, "--report-format", "all", "--progress", "json",
		)
		if got.code != test.code {
			t.Errorf(
				"%s: exit code %d, want %d; stdout %q, stderr %q",
				name,
				got.code,
				test.code,
				got.stdout,
				got.stderr,
			)
		}

		shown := got.stdout + got.stderr + readAll(t, reports)
		if strings.Contains(shown, test.password) {
			t.Errorf("%s: the password is in the output or in a report", name)
		}
	}
}

// readAll returns the text of every file under dir.
func readAll(t *testing.T, dir string) string {
	t.Helper()

	var all strings.Builder

	files := os.DirFS(dir)

	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		text, err := fs.ReadFile(files, path)
		all.Write(text)

		return err //nolint:wrapcheck // the caller fails the test
	})
	if err != nil {
		t.Fatal(err)
	}

	if all.Len() == 0 {
		t.Fatalf("no report in %s", dir)
	}

	return all.String()
}

// Each story can have its own stations when the identity leaves room for them,
// and when no certificate names the station (ADR 0048).
func TestNewSecurity_ownStations(t *testing.T) {
	t.Setenv(stationPasswordEnv, textStationPassword)

	files := stationFiles(t, "SN-0001")

	for name, test := range map[string]struct {
		flags runFlagsT
		want  error
	}{
		"password":       {runFlagsT{csmsEndpoint: "ws://csms:1", securityProfile: 1, stationID: "EVSE-7"}, nil},
		"39 characters":  {runFlagsT{stationID: strings.Repeat("a", 39)}, nil},
		"40 characters":  {runFlagsT{stationID: strings.Repeat("a", 40)}, errNeedsShortID},
		"no own station": {runFlagsT{stationID: strings.Repeat("a", 48)}, nil},
		"certificate": {runFlagsT{
			csmsEndpoint: "wss://csms:1", securityProfile: 3,
			stationCertFile: files.certificate, stationKeyFile: files.key,
		}, errNeedsShared},
	} {
		test.flags.ownStations = name != "no own station"

		if _, err := newSecurity(&test.flags); !errors.Is(err, test.want) {
			t.Errorf("%s: %v, want %v", name, err, test.want)
		}
	}
}

// A user in any address of the CSMS is an error with a default security profile.
func TestNewSecurity_userInAnyAddress(t *testing.T) {
	t.Setenv(stationPasswordEnv, textStationPassword)

	const withUser = "wss://CP01:s3cret@csms:2" //nolint:gosec // for tests only

	for name, set := range map[string]func(flags *runFlagsT){
		flagTLSEndpoint:                    func(flags *runFlagsT) { flags.csmsTLSEndpoint = withUser },
		flagClientCertificateEndpoint:      func(flags *runFlagsT) { flags.csmsClientCertificateEndpoint = withUser },
		flagTLSECDSAEndpoint:               func(flags *runFlagsT) { flags.csmsTLSECDSAEndpoint = withUser },
		flagClientCertificateECDSAEndpoint: func(flags *runFlagsT) { flags.csmsClientCertificateECDSAEndpoint = withUser },
	} {
		flags := runFlagsT{csmsEndpoint: "wss://csms:1", securityProfile: 2}
		set(&flags)

		if _, err := newSecurity(&flags); !errors.Is(err, errUserInURL) {
			t.Errorf("--%s: %v, want %v", name, err, errUserInURL)
		}
	}
}
