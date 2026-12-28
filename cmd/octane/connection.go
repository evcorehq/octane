// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

const (
	// flagConnection is the flag that names a connection profile (ADR 0035).
	flagConnection = "connection"

	flagCSMSEndpoint    = "csms-endpoint"
	flagControlEndpoint = "control-endpoint"

	// connectionExt is the file extension of a connection profile.
	connectionExt = ".yaml"

	// systemConfigDir holds the connection profiles for all users.
	systemConfigDir = "/etc/octane"
)

var (
	errNoConnection = errors.New("no such connection profile")
	errNoEndpoint   = errors.New("csmsEndpoint is required")
	errEmptySecret  = errors.New("the environment variable is empty or not set")
)

// connectionProfile holds the addresses of one CSMS (ADR 0035) and how a station
// proves its identity there (ADR 0045). Its keys are
// the names of the flags that it stands for. It never holds a secret.
type connectionProfile struct {
	CSMSEndpoint                       string `yaml:"csmsEndpoint"`
	CSMSBasicAuthEndpoint              string `yaml:"csmsBasicAuthEndpoint"`
	CSMSTLSEndpoint                    string `yaml:"csmsTlsEndpoint"`
	CSMSClientCertificateEndpoint      string `yaml:"csmsClientCertificateEndpoint"`
	CSMSTLSECDSAEndpoint               string `yaml:"csmsTlsEcdsaEndpoint"`
	CSMSClientCertificateECDSAEndpoint string `yaml:"csmsClientCertificateEcdsaEndpoint"`
	CSMSCAFile                         string `yaml:"csmsCaFile"`
	ControlEndpoint                    string `yaml:"controlEndpoint"`
	ControlTokenEnv                    string `yaml:"controlTokenEnv"`
	StationPasswordEnv                 string `yaml:"stationPasswordEnv"`
	StationTokenEnv                    string `yaml:"stationTokenEnv"`
	SecurityProfile                    int    `yaml:"securityProfile"`
	StationID                          string `yaml:"stationId"`
}

// registerRunConnectionFlag registers the flag of "octane run" for a connection
// profile.
func registerRunConnectionFlag(cmd *cobra.Command, flags *runFlagsT) {
	cmd.Flags().StringVar(
		&flags.connection,
		flagConnection,
		"",
		"connection profile: a YAML file with the addresses of the CSMS and its control adapter (ADR 0035), "+
			`by path or by name in "connections/"; other flags win over it`,
	)
}

// mustConnection fills the flags that the command line leaves out from the
// connection profile. It exits with a configuration error.
func mustConnection(cmd *cobra.Command, flags *runFlagsT) {
	if err := applyConnection(cmd, flags); err != nil {
		dieErrf(exitcode.ConfigError, "octane: --%s: %v\n", flagConnection, err)
	}
}

// applyConnection is mustConnection, but it returns the error.
func applyConnection(cmd *cobra.Command, flags *runFlagsT) error {
	if flags.connection == "" {
		return nil
	}

	path, err := findConnection(flags.connection)
	if err != nil {
		return err
	}

	profile, err := loadConnection(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	for _, field := range []struct {
		target      *string
		flag, value string
	}{
		{&flags.csmsEndpoint, flagCSMSEndpoint, profile.CSMSEndpoint},
		{&flags.csmsBasicAuthEndpoint, flagBasicAuthEndpoint, profile.CSMSBasicAuthEndpoint},
		{&flags.csmsTLSEndpoint, flagTLSEndpoint, profile.CSMSTLSEndpoint},
		{&flags.csmsClientCertificateEndpoint, flagClientCertificateEndpoint, profile.CSMSClientCertificateEndpoint},
		{&flags.csmsTLSECDSAEndpoint, flagTLSECDSAEndpoint, profile.CSMSTLSECDSAEndpoint},
		{
			&flags.csmsClientCertificateECDSAEndpoint, flagClientCertificateECDSAEndpoint,
			profile.CSMSClientCertificateECDSAEndpoint,
		},
		{&flags.csmsCAFile, flagCAFile, profile.CSMSCAFile},
		{&flags.controlEndpoint, flagControlEndpoint, profile.ControlEndpoint},
		{&flags.stationID, flagStationID, profile.StationID},
	} {
		if !cmd.Flags().Changed(field.flag) {
			*field.target = field.value
		}
	}

	if !cmd.Flags().Changed(flagSecurityProfile) {
		flags.securityProfile = profile.SecurityProfile
	}

	flags.controlTokenEnv = profile.ControlTokenEnv
	flags.stationPasswordEnv = profile.StationPasswordEnv
	flags.stationTokenEnv = profile.StationTokenEnv

	return nil
}

// findConnection returns the path of the connection profile. A name with a
// slash or with the file extension is a path.
func findConnection(name string) (string, error) {
	if strings.ContainsRune(filepath.ToSlash(name), '/') || filepath.Ext(name) == connectionExt {
		return name, nil
	}

	dirs := []string{""}

	if dir := userConfigDir(); dir != "" {
		dirs = append(dirs, dir)
	}

	dirs = append(dirs, systemConfigDir)
	tried := make([]string, 0, len(dirs))

	for _, dir := range dirs {
		path := filepath.Join(dir, "connections", name+connectionExt)

		_, err := os.Stat(path)
		if !errors.Is(err, fs.ErrNotExist) {
			return path, nil
		}

		tried = append(tried, path)
	}

	return "", fmt.Errorf("%w: %q; looked for %s", errNoConnection, name, strings.Join(tried, ", "))
}

// userConfigDir returns the directory of OCTANE under $XDG_CONFIG_HOME, which
// is ~/.config by default. It is empty when the user has no home directory.
func userConfigDir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "octane")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	return filepath.Join(home, ".config", "octane")
}

// loadConnection reads and checks a connection profile.
func loadConnection(path string) (connectionProfile, error) {
	text, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return connectionProfile{}, fmt.Errorf("read: %w", err)
	}

	var profile connectionProfile

	decoder := yaml.NewDecoder(bytes.NewReader(text))
	decoder.KnownFields(true)

	if err := decoder.Decode(&profile); err != nil && !errors.Is(err, io.EOF) {
		return connectionProfile{}, fmt.Errorf("decode: %w", err)
	}

	if profile.CSMSEndpoint == "" {
		return connectionProfile{}, errNoEndpoint
	}

	for _, name := range []string{profile.ControlTokenEnv, profile.StationPasswordEnv, profile.StationTokenEnv} {
		if name != "" && os.Getenv(name) == "" {
			return connectionProfile{}, fmt.Errorf("%s: %w", name, errEmptySecret)
		}
	}

	if file := profile.CSMSCAFile; file != "" && !filepath.IsAbs(file) {
		profile.CSMSCAFile = filepath.Join(filepath.Dir(path), file)
	}

	return profile, nil
}

// secret returns the value of the environment variable that the connection
// profile names, or else of the one that OCTANE defines.
func secret(profileEnv, defaultEnv string) string {
	return os.Getenv(cmp.Or(profileEnv, defaultEnv))
}
