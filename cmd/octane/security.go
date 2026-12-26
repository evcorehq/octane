// SPDX-License-Identifier: MIT

package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// stationPasswordEnv names the environment variable that holds the password
// of the stations, in the hexadecimal form of the configuration key
// AuthorizationKey (ADR 0027).
const stationPasswordEnv = "OCTANE_STATION_PASSWORD"

// Names of the flags for security profiles (ADR 0027, ADR 0028,
// ADR 0037, ADR 0041).
const (
	flagBasicAuthEndpoint = "csms-basic-auth-endpoint"
	flagTLSEndpoint       = "csms-tls-endpoint"
	flagCAFile            = "csms-ca-file"

	flagClientCertificateEndpoint = "csms-client-certificate-endpoint"
	flagStationCertFile           = "station-cert-file"
	flagStationKeyFile            = "station-key-file"
	flagStationExpiredCertFile    = "station-expired-cert-file"
	flagStationOtherCertFile      = "station-other-cert-file"

	flagTLSECDSAEndpoint               = "csms-tls-ecdsa-endpoint"
	flagClientCertificateECDSAEndpoint = "csms-client-certificate-ecdsa-endpoint"
)

var (
	errEndpointScheme = errors.New("wrong URL scheme or no host")
	errNoCertificate  = errors.New("the file holds no PEM certificate")

	errNoStationCertFile = errors.New("needs --" + flagStationCertFile)
)

// registerRunSecurityFlags registers the flags of "octane run" for
// connections with an OCPP 1.6 security profile.
func registerRunSecurityFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.csmsBasicAuthEndpoint,
		flagBasicAuthEndpoint,
		emptyFlagValue,
		`base WebSocket URL for security profile 1 (default: --csms-endpoint); `+
			`station password from `+stationPasswordEnv,
	)

	cmdFlags.StringVar(
		&flags.csmsTLSEndpoint,
		flagTLSEndpoint,
		emptyFlagValue,
		`base WebSocket URL for security profile 2 (e.g. "wss://localhost:9443")`,
	)

	cmdFlags.StringVar(
		&flags.csmsCAFile,
		flagCAFile,
		emptyFlagValue,
		"PEM file with the CAs that stations trust for security profiles 2 and 3 (default: the CAs of the system)",
	)
}

// registerRunCertificateFlags registers the flags of "octane run" for
// security profile 3.
func registerRunCertificateFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.csmsClientCertificateEndpoint,
		flagClientCertificateEndpoint,
		emptyFlagValue,
		"base WebSocket URL for security profile 3 (default: --csms-tls-endpoint)",
	)

	cmdFlags.StringVar(
		&flags.stationCertFile,
		flagStationCertFile,
		emptyFlagValue,
		"PEM file with the client certificate of the station for security profile 3; "+
			"its commonName is the serial number of the station",
	)

	cmdFlags.StringVar(
		&flags.stationKeyFile,
		flagStationKeyFile,
		emptyFlagValue,
		"PEM file with the private key of --station-cert-file",
	)

	cmdFlags.StringVar(
		&flags.stationExpiredCertFile,
		flagStationExpiredCertFile,
		emptyFlagValue,
		"PEM file with an expired certificate of the station, from the same CA and for the key in --station-key-file",
	)

	cmdFlags.StringVar(
		&flags.stationOtherCertFile,
		flagStationOtherCertFile,
		emptyFlagValue,
		"PEM file with a certificate that has the commonName of another station, from the same CA and for the key in "+
			"--station-key-file",
	)
}

// registerRunECDSAFlags registers the flags of "octane run" for a CSMS that
// presents its RSA and its ECDSA certificate at two addresses.
func registerRunECDSAFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.csmsTLSECDSAEndpoint,
		flagTLSECDSAEndpoint,
		emptyFlagValue,
		"base WebSocket URL for security profile 2 where the CSMS presents its ECDSA certificate "+
			"(default: --csms-tls-endpoint)",
	)

	cmdFlags.StringVar(
		&flags.csmsClientCertificateECDSAEndpoint,
		flagClientCertificateECDSAEndpoint,
		emptyFlagValue,
		"base WebSocket URL for security profile 3 where the CSMS presents its ECDSA certificate "+
			"(default: --csms-client-certificate-endpoint, or --csms-tls-ecdsa-endpoint without it)",
	)
}

// newSecurity returns the settings for security profiles from the flags and
// the environment.
func newSecurity(flags *runFlagsT) (api.Security, error) {
	security := api.Security{
		BasicAuthURL:    flags.csmsBasicAuthEndpoint,
		TLSURL:          flags.csmsTLSEndpoint,
		RootCAs:         nil,
		StationPassword: secret(flags.stationPasswordEnv, stationPasswordEnv),

		ClientCertificateURL: flags.csmsClientCertificateEndpoint,
		StationCertificate:   nil,

		TLSECDSAURL:               flags.csmsTLSECDSAEndpoint,
		ClientCertificateECDSAURL: flags.csmsClientCertificateECDSAEndpoint,
	}

	if err := security.Validate(); err != nil {
		return api.Security{}, fmt.Errorf("%s: %w", stationPasswordEnv, err)
	}

	if err := checkEndpoint(security.BasicAuthURL, "ws", "wss"); err != nil {
		return api.Security{}, fmt.Errorf("--%s: %w", flagBasicAuthEndpoint, err)
	}

	for _, endpoint := range []struct{ flag, url string }{
		{flagTLSEndpoint, security.TLSURL},
		{flagTLSECDSAEndpoint, security.TLSECDSAURL},
		{flagClientCertificateEndpoint, security.ClientCertificateURL},
		{flagClientCertificateECDSAEndpoint, security.ClientCertificateECDSAURL},
	} {
		if err := checkEndpoint(endpoint.url, "wss"); err != nil {
			return api.Security{}, fmt.Errorf("--%s: %w", endpoint.flag, err)
		}
	}

	roots, err := loadRoots(flags.csmsCAFile)
	if err != nil {
		return api.Security{}, fmt.Errorf("--%s: %w", flagCAFile, err)
	}

	security.RootCAs = roots

	if err := loadStationCertificates(&security, flags); err != nil {
		return api.Security{}, err
	}

	return security, nil
}

// loadStationCertificates reads the client certificates of the station.
func loadStationCertificates(security *api.Security, flags *runFlagsT) error {
	if flags.stationCertFile == emptyFlagValue && flags.stationKeyFile != emptyFlagValue {
		return fmt.Errorf("--%s: %w", flagStationKeyFile, errNoStationCertFile)
	}

	for _, one := range []struct {
		flag, file string
		target     **tls.Certificate
	}{
		{flagStationCertFile, flags.stationCertFile, &security.StationCertificate},
		{flagStationExpiredCertFile, flags.stationExpiredCertFile, &security.ExpiredCertificate},
		{flagStationOtherCertFile, flags.stationOtherCertFile, &security.OtherCertificate},
	} {
		certificate, err := loadCertificate(one.file, flags.stationKeyFile)
		if err == nil {
			*one.target = certificate
			err = security.Validate()
		}

		if err != nil {
			return fmt.Errorf("--%s and --%s: %w", one.flag, flagStationKeyFile, err)
		}
	}

	return nil
}

// mustSecurity is newSecurity, but it exits with a configuration error.
func mustSecurity(flags *runFlagsT) api.Security {
	security, err := newSecurity(flags)
	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: %v\n", err)
	}

	return security
}

// loadCertificate reads a client certificate of the station and its private key.
// It returns nil when certFile is empty.
func loadCertificate(certFile, keyFile string) (*tls.Certificate, error) {
	if certFile == emptyFlagValue {
		return nil, nil //nolint:nilnil // nil means no certificate, as in api.Security
	}

	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	return &certificate, nil
}

// checkEndpoint checks that endpoint is empty or a URL with one of schemes
// and a host.
func checkEndpoint(endpoint string, schemes ...string) error {
	if endpoint == emptyFlagValue {
		return nil
	}

	parsed, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	for _, scheme := range schemes {
		if parsed.Scheme == scheme && parsed.Host != emptyFlagValue {
			return nil
		}
	}

	return fmt.Errorf("%w: want %v", errEndpointScheme, schemes)
}

// loadRoots reads the CAs of a PEM file. It returns nil, which means the CAs
// of the system, when path is empty.
func loadRoots(path string) (*x509.CertPool, error) {
	if path == emptyFlagValue {
		return nil, nil //nolint:nilnil // nil means the CAs of the system, as in crypto/tls
	}

	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(data) {
		return nil, fmt.Errorf("%w: %q", errNoCertificate, path)
	}

	return roots, nil
}
