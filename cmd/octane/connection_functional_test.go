// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

const fullProfile = `
csmsEndpoint: ws://csms:1
csmsBasicAuthEndpoint: ws://csms:2
csmsTlsEndpoint: wss://csms:3
csmsClientCertificateEndpoint: wss://csms:4
csmsTlsEcdsaEndpoint: wss://csms:6
csmsClientCertificateEcdsaEndpoint: wss://csms:7
csmsCaFile: tls/ca.pem
controlEndpoint: http://adapter:5
controlTokenEnv: MY_TOKEN
stationPasswordEnv: MY_PASSWORD
stationTokenEnv: MY_URL_TOKEN
securityProfile: 2
stationId: EVSE-7
`

// parseRunFlags returns the flags of "octane run" with args.
func parseRunFlags(t *testing.T, args ...string) (*cobra.Command, *runFlagsT) {
	t.Helper()

	cmd, flags := &cobra.Command{}, &runFlagsT{}
	registerRunFlags(cmd, flags)

	if err := cmd.ParseFlags(args); err != nil {
		t.Fatal(err)
	}

	return cmd, flags
}

func TestApplyConnection(t *testing.T) {
	t.Setenv("MY_TOKEN", "token")
	t.Setenv("MY_PASSWORD", "password")
	t.Setenv("MY_URL_TOKEN", "url-token")
	t.Setenv(stationPasswordEnv, "other")

	dir := t.TempDir()
	path := writeFile(t, dir, "csms.yaml", fullProfile)

	// The flag on the command line wins.
	cmd, flags := parseRunFlags(t, "--connection", path, "--csms-tls-endpoint", "wss://flag:9")

	if err := applyConnection(cmd, flags); err != nil {
		t.Fatal(err)
	}

	for name, pair := range map[string][2]string{
		"csms":        {flags.csmsEndpoint, "ws://csms:1"},
		"basic":       {flags.csmsBasicAuthEndpoint, "ws://csms:2"},
		"tls":         {flags.csmsTLSEndpoint, "wss://flag:9"},
		"certificate": {flags.csmsClientCertificateEndpoint, "wss://csms:4"},
		"tls ecdsa":   {flags.csmsTLSECDSAEndpoint, "wss://csms:6"},
		"cert ecdsa":  {flags.csmsClientCertificateECDSAEndpoint, "wss://csms:7"},
		"ca":          {flags.csmsCAFile, filepath.Join(dir, "tls/ca.pem")},
		"control":     {flags.controlEndpoint, "http://adapter:5"},
		"token":       {secret(flags.controlTokenEnv, controlTokenEnv), "token"},
		"password":    {secret(flags.stationPasswordEnv, stationPasswordEnv), "password"},
		"url token":   {secret(flags.stationTokenEnv, stationTokenEnv), "url-token"},
		"station id":  {flags.stationID, "EVSE-7"},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s = %q, want %q", name, pair[0], pair[1])
		}
	}
}

// The security profile of the file counts, unless the flag is there: also 0.
func TestApplyConnection_SecurityProfile(t *testing.T) {
	t.Setenv("MY_TOKEN", "token")
	t.Setenv("MY_PASSWORD", "password")
	t.Setenv("MY_URL_TOKEN", "url-token")

	path := writeFile(t, t.TempDir(), "csms.yaml", fullProfile)

	for want, args := range map[int][]string{
		2: {"--connection", path},
		0: {"--connection", path, "--security-profile", "0"},
	} {
		cmd, flags := parseRunFlags(t, args...)

		if err := applyConnection(cmd, flags); err != nil || flags.securityProfile != want {
			t.Errorf("%v: security profile %d, %v; want %d", args, flags.securityProfile, err, want)
		}
	}
}

func TestApplyConnection_None(t *testing.T) {
	t.Setenv(stationPasswordEnv, "other")

	cmd, flags := parseRunFlags(t)

	if err := applyConnection(cmd, flags); err != nil || flags.csmsEndpoint != "" {
		t.Errorf("applyConnection = %v, endpoint %q; want no change", err, flags.csmsEndpoint)
	}

	if got := secret(flags.stationPasswordEnv, stationPasswordEnv); got != "other" {
		t.Errorf("password = %q, want the one of %s", got, stationPasswordEnv)
	}
}

func TestFindConnection(t *testing.T) {
	project, user := t.TempDir(), t.TempDir()
	t.Chdir(project)
	t.Setenv("XDG_CONFIG_HOME", user)

	inProject := filepath.Join("connections", "both.yaml")
	inUser := filepath.Join(user, "octane", "connections")

	for _, dir := range []string{"connections", inUser} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}

		writeFile(t, dir, "both.yaml", fullProfile)
	}

	writeFile(t, inUser, "user.yaml", fullProfile)

	for name, want := range map[string]string{
		"both":       inProject,
		"user":       filepath.Join(inUser, "user.yaml"),
		"other.yaml": "other.yaml",
		"dir/other":  "dir/other",
	} {
		got, err := findConnection(name)
		if err != nil || got != want {
			t.Errorf("findConnection(%q) = %q, %v; want %q", name, got, err, want)
		}
	}

	if _, err := findConnection("missing"); !errors.Is(err, errNoConnection) {
		t.Errorf("missing profile: error %v, want errNoConnection", err)
	}
}

func TestUserConfigDir_Home(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/someone")

	if got, want := userConfigDir(), "/home/someone/.config/octane"; got != want {
		t.Errorf("userConfigDir = %q, want %q", got, want)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_ConnectionErrors(t *testing.T) {
	dir := t.TempDir()
	config := writeFile(t, dir, "octane.yml", "ocppVersion: \"1.6\"\n")

	for name, path := range map[string]string{
		"missing file":  filepath.Join(dir, "missing.yaml"),
		"missing name":  "no-such-csms",
		"empty":         writeFile(t, dir, "empty.yaml", ""),
		"unknown key":   writeFile(t, dir, "key.yaml", "csmsEndpoint: ws://csms:1\nexpectedFailures: []\n"),
		"secret absent": writeFile(t, dir, "secret.yaml", "csmsEndpoint: ws://csms:1\ncontrolTokenEnv: OCTANE_TEST_ABSENT\n"),
	} {
		got := runOctane(t, "--config", config, "run", "--connection", path)
		if got.code != exitcode.ConfigError {
			t.Errorf("%s: exit code %d, want %d; stderr %q", name, got.code, exitcode.ConfigError, got.stderr)
		}
	}
}

// The profile that the repository brings can be loaded.
func TestLoadConnection_Sample(t *testing.T) {
	t.Parallel()

	profile, err := loadConnection("../../connections/citrineos.yaml")
	if err != nil || profile.CSMSEndpoint != "ws://localhost:9210" {
		t.Errorf("loadConnection = %+v, %v", profile, err)
	}
}
