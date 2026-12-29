// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// stationPasswordEnv names the environment variable that holds the password
// of the stations: a text, or the hexadecimal form of the configuration key
// AuthorizationKey (ADR 0027, ADR 0048).
const stationPasswordEnv = "OCTANE_STATION_PASSWORD"

// usageCAFile is the help of --csms-ca-file.
const usageCAFile = "PEM file with the CAs that stations trust on TLS connections (default: the CAs of the system)"

// Names of the flags for security profiles (ADR 0027, ADR 0028,
// ADR 0037, ADR 0041, ADR 0048).
const (
	flagSecurityProfile = "security-profile"
	flagStationID       = "station-id"
	flagOwnStations     = "own-stations"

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

	errUserInURL       = errors.New("the URL has a user; give the password in " + stationPasswordEnv)
	errNeedsPlainURL   = errors.New("has no TLS, but the address is a wss URL; use 2")
	errNeedsWSURL      = errors.New("needs a ws URL in --" + flagCSMSEndpoint)
	errNeedsTLSURL     = errors.New("needs a wss URL in --" + flagCSMSEndpoint)
	errNeedsPassword   = errors.New("needs a station password; set " + stationPasswordEnv)
	errNeedsShared     = errors.New("the certificate names one station; run without --" + flagOwnStations)
	errNeedsShortID    = errors.New("must have at most 39 characters with --" + flagOwnStations)
	errNeedsStationKey = errors.New("needs --" + flagStationCertFile + " and --" + flagStationKeyFile)
)

// registerRunIdentityFlags registers the flags of "octane run" that say how a
// station proves its identity (ADR 0048).
func registerRunIdentityFlags(cmd *cobra.Command, flags *runFlagsT) {
	registerSecurityProfileFlag(cmd, flags)

	cmd.Flags().StringVar(
		&flags.stationID,
		flagStationID,
		"",
		"identity that the CSMS knows for the station CP01 of the stories (default: CP01)",
	)
}

// registerSecurityProfileFlag registers --security-profile (ADR 0048).
func registerSecurityProfileFlag(cmd *cobra.Command, flags *runFlagsT) {
	cmd.Flags().IntVar(
		&flags.securityProfile,
		flagSecurityProfile,
		api.SecurityProfileNone,
		"security profile of a station when the story names none (ADR 0048): 0 without credentials, "+
			"1 with a password, 2 with TLS and a password, 3 with TLS and a client certificate; "+
			"station password from "+stationPasswordEnv,
	)
}

// registerRunSecurityFlags registers the flags of "octane run" for
// connections with an OCPP 1.6 security profile.
func registerRunSecurityFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.csmsBasicAuthEndpoint,
		flagBasicAuthEndpoint,
		"",
		`base WebSocket URL for security profile 1 (default: --csms-endpoint); `+
			`station password from `+stationPasswordEnv,
	)

	cmdFlags.StringVar(
		&flags.csmsTLSEndpoint,
		flagTLSEndpoint,
		"",
		`base WebSocket URL for security profile 2 (e.g. "wss://localhost:9443")`,
	)

	cmdFlags.StringVar(
		&flags.csmsCAFile,
		flagCAFile,
		"",
		usageCAFile,
	)
}

// registerStationCertificateFlags registers the flags for the client certificate
// of the station (ADR 0028).
func registerStationCertificateFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.stationCertFile,
		flagStationCertFile,
		"",
		"PEM file with the client certificate of the station for security profile 3; "+
			"its commonName is the serial number of the station",
	)

	cmdFlags.StringVar(
		&flags.stationKeyFile,
		flagStationKeyFile,
		"",
		"PEM file with the private key of --station-cert-file",
	)
}

// registerRunCertificateFlags registers the flags of "octane run" for
// security profile 3.
func registerRunCertificateFlags(cmd *cobra.Command, flags *runFlagsT) {
	cmdFlags := cmd.Flags()

	cmdFlags.StringVar(
		&flags.csmsClientCertificateEndpoint,
		flagClientCertificateEndpoint,
		"",
		"base WebSocket URL for security profile 3 (default: --csms-tls-endpoint)",
	)

	registerStationCertificateFlags(cmd, flags)

	cmdFlags.StringVar(
		&flags.stationExpiredCertFile,
		flagStationExpiredCertFile,
		"",
		"PEM file with an expired certificate of the station, from the same CA and for the key in --station-key-file",
	)

	cmdFlags.StringVar(
		&flags.stationOtherCertFile,
		flagStationOtherCertFile,
		"",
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
		"",
		"base WebSocket URL for security profile 2 where the CSMS presents its ECDSA certificate "+
			"(default: --csms-tls-endpoint)",
	)

	cmdFlags.StringVar(
		&flags.csmsClientCertificateECDSAEndpoint,
		flagClientCertificateECDSAEndpoint,
		"",
		"base WebSocket URL for security profile 3 where the CSMS presents its ECDSA certificate "+
			"(default: --csms-client-certificate-endpoint, or --csms-tls-ecdsa-endpoint without it)",
	)
}

// newSecurity returns the settings for security profiles from the flags and
// the environment.
func newSecurity(flags *runFlagsT) (api.Security, error) {
	security := api.Security{
		DefaultProfile: flags.securityProfile,
		StationID:      flags.stationID,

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
		return api.Security{}, fmt.Errorf("%s: %w", settingOf(err, flags), err)
	}

	if err := checkEndpoint(flags.csmsEndpoint, csmsSchemes()...); err != nil {
		return api.Security{}, fmt.Errorf("--%s: %w", flagCSMSEndpoint, err)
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

	if err := loadRoots(&security, flags.csmsCAFile); err != nil {
		return api.Security{}, fmt.Errorf("--%s: %w", flagCAFile, err)
	}

	if err := loadStationCertificates(&security, flags); err != nil {
		return api.Security{}, err
	}

	if err := applyDefaultProfile(&security, flags); err != nil {
		return api.Security{}, fmt.Errorf("--%s %d: %w", flagSecurityProfile, security.DefaultProfile, err)
	}

	if err := checkOwnStations(security, flags); err != nil {
		return api.Security{}, err
	}

	return security, nil
}

// checkOwnStations checks that each story can have its own stations with the
// identity and the default security profile of the run (ADR 0048).
func checkOwnStations(security api.Security, flags *runFlagsT) error {
	// A story adds a hyphen and 8 digits to the identity (ADR 0046).
	longest := api.Security{StationID: security.StationID + "-00000000"}

	switch {
	case !flags.ownStations:
		return nil
	case security.DefaultProfile == api.SecurityProfileClientCertificate:
		return fmt.Errorf("--%s %d: %w", flagSecurityProfile, security.DefaultProfile, errNeedsShared)
	case longest.Validate() != nil:
		return fmt.Errorf("--%s: %w", flagStationID, errNeedsShortID)
	default:
		return nil
	}
}

// settingOf returns the setting that an error of [api.Security.Validate] is
// about, before any certificate is loaded.
func settingOf(err error, flags *runFlagsT) string {
	switch {
	case errors.Is(err, api.ErrInvalidSecurityProfile):
		return "--" + flagSecurityProfile
	case errors.Is(err, api.ErrInvalidStationID):
		return "--" + flagStationID
	default:
		return cmp.Or(flags.stationPasswordEnv, stationPasswordEnv)
	}
}

// applyDefaultProfile makes a wss address in --csms-endpoint the address for the
// default security profile, and checks that a station can connect with this
// profile. Without the check, each story would end as skipped.
func applyDefaultProfile(security *api.Security, flags *runFlagsT) error {
	profile := security.DefaultProfile
	if profile == api.SecurityProfileNone {
		return nil
	}

	if hasScheme(flags.csmsEndpoint, "wss") {
		useForDefault(security, flags.csmsEndpoint)
	}

	endpoint, err := security.Endpoint(profile, flags.csmsEndpoint)

	switch {
	case err != nil:
		return errNeedsTLSURL
	case profile == api.SecurityProfileBasicAuth && hasScheme(endpoint, "wss"):
		return errNeedsPlainURL
	case profile == api.SecurityProfileBasicAuth && !hasScheme(endpoint, "ws"):
		return errNeedsWSURL
	default:
	}

	if err := checkCredentials(*security); err != nil {
		return err
	}

	return checkNoUser(
		flags.csmsEndpoint, security.BasicAuthURL, security.TLSURL, security.ClientCertificateURL,
		security.TLSECDSAURL, security.ClientCertificateECDSAURL,
	)
}

// useForDefault makes endpoint, a wss address, the address for the default security
// profile, unless this profile has an address.
func useForDefault(security *api.Security, endpoint string) {
	switch security.DefaultProfile {
	case api.SecurityProfileTLS:
		security.TLSURL = cmp.Or(security.TLSURL, endpoint)
	case api.SecurityProfileClientCertificate:
		security.ClientCertificateURL = cmp.Or(security.ClientCertificateURL, security.TLSURL, endpoint)
	default:
	}
}

// checkCredentials checks that the station has what its default security profile
// needs.
func checkCredentials(security api.Security) error {
	needsCertificate := security.DefaultProfile == api.SecurityProfileClientCertificate

	switch {
	case needsCertificate && security.StationCertificate == nil:
		return errNeedsStationKey
	case !needsCertificate && security.StationPassword == "":
		return errNeedsPassword
	default:
		return nil
	}
}

// checkNoUser refuses a user in an address: it would go to the CSMS on each
// connection, also on those that a story opens without a password.
func checkNoUser(addresses ...string) error {
	for _, address := range addresses {
		if parsed, err := url.Parse(address); err == nil && parsed.User != nil {
			return errUserInURL
		}
	}

	return nil
}

func hasScheme(address, scheme string) bool {
	parsed, err := url.Parse(address)

	return err == nil && parsed.Scheme == scheme
}

// loadStationCertificates reads the client certificates of the station.
func loadStationCertificates(security *api.Security, flags *runFlagsT) error {
	if flags.stationCertFile == "" && flags.stationKeyFile != "" {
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

// mustSecurity is newSecurity for a run of ocppVersion, but it exits with a
// configuration error. An empty version means every version.
func mustSecurity(flags *runFlagsT, ocppVersion string) api.Security {
	security, err := newSecurity(flags)

	// A run for OCPP 1.6 only cannot use a password that is too long for it.
	if version, isKnown := api.ParseOCPPVersion(ocppVersion); err == nil && isKnown && security.StationPassword != "" {
		_, err = security.Password(version)
	}

	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: %v\n", err)
	}

	return security
}

// loadCertificate reads a client certificate of the station and its private key.
// It returns nil when certFile is empty.
func loadCertificate(certFile, keyFile string) (*tls.Certificate, error) {
	if certFile == "" {
		return nil, nil //nolint:nilnil // nil means no certificate, as in api.Security
	}

	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	return &certificate, nil
}

// csmsSchemes returns the schemes of the address of the CSMS.
func csmsSchemes() []string { return []string{"ws", "wss", "http", "https"} }

// checkEndpoint checks that endpoint is empty or a URL with one of schemes
// and a host.
func checkEndpoint(endpoint string, schemes ...string) error {
	if endpoint == "" {
		return nil
	}

	parsed, err := url.Parse(endpoint)
	if err != nil {
		// Only the reason: the error has the whole URL, with its password.
		if invalid, ok := errors.AsType[*url.Error](err); ok {
			err = invalid.Err
		}

		return fmt.Errorf("invalid URL: %w", err)
	}

	if parsed.Host == "" || !slices.Contains(schemes, parsed.Scheme) {
		return fmt.Errorf("%w: want %v", errEndpointScheme, schemes)
	}

	return nil
}

// loadRoots adds the CAs of a PEM file to security. Without a path the stations
// trust the CAs of the system.
func loadRoots(security *api.Security, path string) error {
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(data) {
		return fmt.Errorf("%w: %q", errNoCertificate, path)
	}

	security.RootCAs = roots
	security.RootCAsHash = fmt.Sprintf("%x", sha256.Sum256(data))

	return nil
}
