// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

const (
	patternConnectProfile = "station {station:string} connects to the CSMS with security profile {profile:int}"
	patternTry            = "station {station:string} tries to connect to the CSMS with security profile {profile:int}"
	patternTryNone        = patternTry + " and no password"
	patternTryWrong       = patternTry + " and a wrong password"
	patternNoCertificate  = patternTry + " and no certificate"
	patternUnknownCert    = patternTry + " and an unknown certificate"
	patternExpiredCert    = patternTry + " and an expired certificate"
	patternOtherCert      = patternTry + " and the certificate of another station"
	patternRefused        = "the CSMS refuses the connection"
	patternCertificate    = "the CSMS presents a valid server certificate"
	patternCipherSuite    = "the CSMS supports cipher suite {suite:string}"
	patternOldTLS         = "the CSMS refuses TLS versions older than 1.2"
	patternWithProfile    = " with security profile {profile:int}"

	stationPassword = "00112233445566778899aabbccddeeff"
	serverHost      = "localhost"
)

// requirePassword upgrades a request with the identity and the password of
// the station. It answers status without credentials or with wrong ones.
func requirePassword(t *testing.T, password string, status int) http.Handler {
	t.Helper()

	want, err := hex.DecodeString(password)
	if err != nil {
		t.Fatal(err)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, got, _ := r.BasicAuth()
		if user != stationHandle || got != string(want) {
			w.WriteHeader(status)

			return
		}

		_, _ = websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{subprotocolOCPP16}})
	})
}

// run runs one step for the station.
func run(t *testing.T, state *mock.State, pattern string, args map[string]any) error {
	t.Helper()

	if args == nil {
		args = map[string]any{}
	}

	args["station"] = stationHandle

	return resolveFunc(t, pattern)(context.Background(), state, api.NewArgs(args))
}

func profileArgs(profile int) map[string]any {
	return map[string]any{"profile": profile}
}

// basicAuthState returns a state whose CSMS serves profile 1.
func basicAuthState(t *testing.T, status int) *mock.State {
	t.Helper()

	server := httptest.NewServer(requirePassword(t, stationPassword, status))
	t.Cleanup(server.Close)

	state := mock.NewMockState()
	state.SetCSMSBaseURL("ws" + strings.TrimPrefix(server.URL, "http"))
	state.SetSecurity(api.Security{StationPassword: stationPassword})

	return state
}

func Test_lifecycle_security_basicAuthConnects(t *testing.T) {
	t.Parallel()

	state := basicAuthState(t, http.StatusUnauthorized)

	if err := run(t, state, patternConnectProfile, profileArgs(1)); err != nil {
		t.Fatalf("connect: %v", err)
	}

	if err := run(t, state, patternHandshake, map[string]any{"timeout": handshakeTimeout}); err != nil {
		t.Errorf("the handshake step does not follow the connect step: %v", err)
	}
}

func Test_lifecycle_security_refusedConnections(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		pattern string
		profile int
		status  int
		refused bool
	}{
		"no password":     {patternTryNone, 1, http.StatusUnauthorized, true},
		"wrong password":  {patternTryWrong, 1, http.StatusUnauthorized, true},
		"without profile": {patternTry, 0, http.StatusForbidden, true},
		"right password":  {patternTry, 1, http.StatusUnauthorized, false},
		"server error":    {patternTryNone, 1, http.StatusInternalServerError, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			state := basicAuthState(t, test.status)

			if err := run(t, state, test.pattern, profileArgs(test.profile)); err != nil {
				t.Fatalf("try step: %v", err)
			}

			if err := run(t, state, patternRefused, nil); (err == nil) != test.refused {
				t.Errorf("refused step: error %v, want refused %t", err, test.refused)
			}
		})
	}
}

func Test_lifecycle_security_refusedNeedsATry(t *testing.T) {
	t.Parallel()

	if err := run(t, mock.NewMockState(), patternRefused, nil); err == nil {
		t.Error("refused step without a try: no error")
	}
}

// After SetStationPassword the station uses the new password.
func Test_lifecycle_security_newPassword(t *testing.T) {
	t.Parallel()

	state := basicAuthState(t, http.StatusUnauthorized)
	lifecycle.SetStationPassword(state, stationHandle, state.Security().NextPassword())

	for range 2 {
		if err := run(t, state, patternTry, profileArgs(1)); err != nil {
			t.Fatalf("try step: %v", err)
		}

		if err := run(t, state, patternRefused, nil); err != nil {
			t.Errorf("the station did not use the new password: %v", err)
		}
	}
}

// A step that misses a setting cannot run, so the story ends as skipped.
func Test_lifecycle_security_missingSettings(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.SetCSMSBaseURL("ws://127.0.0.1:1")

	for name, step := range map[string]struct {
		pattern string
		args    map[string]any
	}{
		"password":     {patternConnectProfile, profileArgs(1)},
		"TLS endpoint": {patternConnectProfile, profileArgs(2)},
		"profile 3":    {patternTry, profileArgs(3)},
		"certificate":  {patternCertificate, nil},
		"cipher suite": {patternCipherSuite, map[string]any{"suite": "TLS_RSA_WITH_AES_128_GCM_SHA256"}},
		"old TLS":      {patternOldTLS, nil},
	} {
		if err := run(t, state, step.pattern, step.args); !errors.Is(err, api.ErrNotSupported) {
			t.Errorf("%s: error %v, want ErrNotSupported", name, err)
		}
	}
}

// newCertificate returns a self-signed server certificate for localhost.
func newCertificate(t *testing.T, subject pkix.Name, key crypto.Signer) (tls.Certificate, *x509.Certificate) {
	t.Helper()

	return newNamedCertificate(t, subject, key, serverHost)
}

// newNamedCertificate is newCertificate with names in the subjectAltName. Without
// names the certificate has none.
func newNamedCertificate(
	t *testing.T,
	subject pkix.Name,
	key crypto.Signer,
	names ...string,
) (tls.Certificate, *x509.Certificate) {
	t.Helper()

	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               subject,
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		DNSNames:              names,
		IsCA:                  true,
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}

	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, leaf
}

// tlsState returns a state whose CSMS serves profile 2 with an RSA and an
// ECDSA certificate for subject.
func tlsState(t *testing.T, subject pkix.Name, config *tls.Config) *mock.State {
	t.Helper()

	return tlsServerState(t, subject, config, requirePassword(t, stationPassword, http.StatusUnauthorized))
}

// tlsServerState is tlsState for a CSMS that answers with handler.
func tlsServerState(t *testing.T, subject pkix.Name, config *tls.Config, handler http.Handler) *mock.State {
	t.Helper()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	ecdsaKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	roots := x509.NewCertPool()

	rsaCert, rsaLeaf := newCertificate(t, subject, rsaKey)
	ecdsaCert, ecdsaLeaf := newCertificate(t, subject, ecdsaKey)
	config.Certificates = []tls.Certificate{ecdsaCert, rsaCert}

	roots.AddCert(rsaLeaf)
	roots.AddCert(ecdsaLeaf)

	state := mock.NewMockState()
	state.SetSecurity(api.Security{
		TLSURL:          startTLS(t, handler, config),
		RootCAs:         roots,
		StationPassword: stationPassword,
	})

	return state
}

// startTLS starts a server with config and returns its wss URL.
func startTLS(t *testing.T, handler http.Handler, config *tls.Config) string {
	t.Helper()

	server := httptest.NewUnstartedServer(handler)
	server.TLS = config
	server.StartTLS()
	t.Cleanup(server.Close)

	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	return "wss://" + net.JoinHostPort(serverHost, port)
}

func validSubject() pkix.Name {
	return pkix.Name{CommonName: serverHost, Organization: []string{"EVCore"}}
}

// requiredSuites returns the four cipher suites of A00.FR.317. A Go server
// offers the two without forward secrecy only when it lists them.
func requiredSuites() []uint16 {
	return []uint16{
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
	}
}

// Security profile 2 of a CSMS that follows the whitepaper.
func Test_lifecycle_security_tls(t *testing.T) {
	t.Parallel()

	state := tlsState(t, validSubject(), &tls.Config{MinVersion: tls.VersionTLS12, CipherSuites: requiredSuites()})

	if err := run(t, state, patternConnectProfile, profileArgs(2)); err != nil {
		t.Errorf("connect: %v", err)
	}

	if err := run(t, state, patternCertificate, nil); err != nil {
		t.Errorf("certificate: %v", err)
	}

	if err := run(t, state, patternOldTLS, nil); err != nil {
		t.Errorf("old TLS versions: %v", err)
	}

	for _, suite := range requiredSuites() {
		args := map[string]any{"suite": tls.CipherSuiteName(suite)}
		if err := run(t, state, patternCipherSuite, args); err != nil {
			t.Errorf("cipher suite %s: %v", tls.CipherSuiteName(suite), err)
		}
	}

	if err := run(t, state, patternCipherSuite, map[string]any{"suite": "TLS_NO_SUCH_SUITE"}); err == nil {
		t.Error("an unknown cipher suite: no error")
	}
}

// twoAddressState returns a state whose CSMS presents its RSA certificate at
// one address, with only the two RSA suites, and its ECDSA certificate, for
// subject, at another with ecdsaConfig.
func twoAddressState(t *testing.T, subject pkix.Name, ecdsaConfig *tls.Config) *mock.State {
	t.Helper()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	ecdsaKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	rsaCert, rsaLeaf := newCertificate(t, validSubject(), rsaKey)
	ecdsaCert, ecdsaLeaf := newCertificate(t, subject, ecdsaKey)
	ecdsaConfig.Certificates = []tls.Certificate{ecdsaCert}

	roots := x509.NewCertPool()
	roots.AddCert(rsaLeaf)
	roots.AddCert(ecdsaLeaf)

	handler := requirePassword(t, stationPassword, http.StatusUnauthorized)

	state := mock.NewMockState()
	state.SetSecurity(api.Security{
		TLSURL: startTLS(t, handler, &tls.Config{
			MinVersion: tls.VersionTLS12, CipherSuites: requiredSuites()[2:],
			Certificates: []tls.Certificate{rsaCert},
		}),
		TLSECDSAURL:     startTLS(t, handler, ecdsaConfig),
		RootCAs:         roots,
		StationPassword: stationPassword,
	})

	return state
}

// A CSMS may present its two certificates at two addresses.
func Test_lifecycle_security_twoAddresses(t *testing.T) {
	t.Parallel()

	state := twoAddressState(t, validSubject(), &tls.Config{
		MinVersion: tls.VersionTLS12, CipherSuites: requiredSuites()[:2],
	})

	if err := run(t, state, patternConnectProfile, profileArgs(2)); err != nil {
		t.Errorf("connect: %v", err)
	}

	for _, pattern := range []string{patternCertificate, patternOldTLS} {
		if err := run(t, state, pattern, nil); err != nil {
			t.Errorf("%s: %v", pattern, err)
		}
	}

	for _, suite := range requiredSuites() {
		args := map[string]any{"suite": tls.CipherSuiteName(suite)}
		if err := run(t, state, patternCipherSuite, args); err != nil {
			t.Errorf("cipher suite %s: %v", tls.CipherSuiteName(suite), err)
		}
	}

	// Without the second address, the first one must offer every suite.
	security := state.Security()
	security.TLSECDSAURL = ""
	state.SetSecurity(security)

	args := map[string]any{"suite": tls.CipherSuiteName(requiredSuites()[0])}
	if err := run(t, state, patternCipherSuite, args); err == nil {
		t.Error("an ECDSA suite at the RSA address: no error")
	}
}

// The second address must follow the same rules as the first one.
func Test_lifecycle_security_ecdsaAddressBroken(t *testing.T) {
	t.Parallel()

	unnamed := twoAddressState(t, pkix.Name{CommonName: serverHost}, &tls.Config{MinVersion: tls.VersionTLS12})

	broken := api.BrokenRequirements(run(t, unnamed, patternCertificate, nil))
	if !slices.Contains(broken, "A00.FR.509") {
		t.Errorf("a certificate without an organization breaks %q, want A00.FR.509", broken)
	}

	oldTLS := twoAddressState(t, validSubject(), &tls.Config{ //nolint:gosec // the server under test must be broken
		MinVersion: tls.VersionTLS10,
	})
	if err := run(t, oldTLS, patternOldTLS, nil); err == nil {
		t.Error("an address that accepts TLS 1.0: no error")
	}
}

// cutAnswer closes the connection after the first line of an answer.
func cutAnswer(t *testing.T, w http.ResponseWriter) {
	t.Helper()

	connection, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		t.Errorf("hijack: %v", err)

		return
	}

	_, _ = connection.Write([]byte("HTTP/1.1 401 Unauthorized\r\n"))
	_ = connection.Close()
}

// certificateState returns a state whose CSMS serves profile 3: it asks for
// a client certificate as auth says, and answers 401 without one. With
// [tls.RequestClientCert] it closes the connection of any other certificate,
// and with [tls.RequireAnyClientCert] it does so in the middle of its answer.
func certificateState(t *testing.T, auth tls.ClientAuthType) *mock.State {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	certificate, leaf := newCertificate(t, pkix.Name{CommonName: "SN-0001", Organization: []string{"EVCore"}}, key)

	authorities := x509.NewCertPool()
	authorities.AddCert(leaf)

	state := tlsServerState(t, validSubject(), &tls.Config{
		MinVersion: tls.VersionTLS12, CipherSuites: requiredSuites(), ClientAuth: auth, ClientCAs: authorities,
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent := r.TLS.PeerCertificates
		if auth == tls.RequestClientCert && (len(sent) == 0 || !sent[0].Equal(leaf)) {
			// Closes the connection without an answer.
			panic(http.ErrAbortHandler)
		}

		if auth == tls.RequireAnyClientCert && !sent[0].Equal(leaf) {
			cutAnswer(t, w)

			return
		}

		if len(sent) == 0 {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		_, _ = websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{subprotocolOCPP16}})
	}))

	security := state.Security()
	security.StationCertificate = &certificate
	state.SetSecurity(security)

	return state
}

// Security profile 3. A CSMS may refuse a station without a certificate in
// the TLS handshake or with an HTTP status.
func Test_lifecycle_security_clientCertificate(t *testing.T) {
	t.Parallel()

	for name, auth := range map[string]tls.ClientAuthType{
		"handshake": tls.RequireAndVerifyClientCert,
		"status":    tls.VerifyClientCertIfGiven,
		"closed":    tls.RequestClientCert,
		"cut":       tls.RequireAnyClientCert,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			state := certificateState(t, auth)

			for _, step := range []struct {
				pattern string
				args    map[string]any
			}{
				{patternOldTLS + patternWithProfile, profileArgs(3)},
				{
					patternCipherSuite + patternWithProfile,
					map[string]any{"profile": 3, "suite": "TLS_RSA_WITH_AES_128_GCM_SHA256"},
				},
				{patternNoCertificate, profileArgs(3)},
				{patternRefused, nil},
				{patternUnknownCert, profileArgs(3)},
				{patternRefused, nil},
				{patternConnectProfile, profileArgs(3)},
			} {
				if err := run(t, state, step.pattern, step.args); err != nil {
					t.Errorf("%s: %v", step.pattern, err)
				}
			}
		})
	}
}

// The station sends the certificates that the operator gave. The CSMS of the
// test accepts only one certificate, so it refuses them.
func Test_lifecycle_security_invalidCertificates(t *testing.T) {
	t.Parallel()

	state := certificateState(t, tls.RequireAndVerifyClientCert)
	security := state.Security()

	for _, pattern := range []string{patternExpiredCert, patternOtherCert} {
		if err := run(t, state, pattern, profileArgs(3)); !errors.Is(err, api.ErrNotSupported) {
			t.Errorf("%s without the certificate: error %v, want ErrNotSupported", pattern, err)
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	owner := []string{"EVCore"}
	expired, leaf := newCertificate(t, pkix.Name{CommonName: "SN-0001", Organization: owner}, key)
	other, _ := newCertificate(t, pkix.Name{CommonName: "SN-0002", Organization: owner}, key)
	security.ExpiredCertificate, security.OtherCertificate = &expired, &other
	state.SetSecurity(security)

	if err := run(t, state, patternExpiredCert, profileArgs(3)); !errors.Is(err, api.ErrNotExpired) {
		t.Errorf("a valid certificate as the expired one: error %v, want ErrNotExpired", err)
	}

	state.SetNow(leaf.NotAfter.Add(time.Second))

	for _, pattern := range []string{patternExpiredCert, patternRefused, patternOtherCert, patternRefused} {
		if err := run(t, state, pattern, profileArgs(3)); err != nil {
			t.Errorf("%s: %v", pattern, err)
		}
	}
}

// A station that got a new certificate uses it for each later connection.
func Test_lifecycle_security_newCertificate(t *testing.T) {
	t.Parallel()

	state := certificateState(t, tls.RequireAndVerifyClientCert)
	security := state.Security()

	lifecycle.SetStationCertificate(state, "CP01", security.StationCertificate)

	security.StationCertificate = nil
	state.SetSecurity(security)

	for range 2 {
		if err := run(t, state, patternConnectProfile, profileArgs(3)); err != nil {
			t.Error(err)
		}
	}
}

// Without a station certificate the steps for profile 3 cannot run.
func Test_lifecycle_security_noClientCertificate(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.SetSecurity(api.Security{TLSURL: "wss://127.0.0.1:1"})

	for _, pattern := range []string{patternConnectProfile, patternOldTLS + patternWithProfile} {
		if err := run(t, state, pattern, profileArgs(3)); !errors.Is(err, api.ErrNotSupported) {
			t.Errorf("%s: error %v, want ErrNotSupported", pattern, err)
		}
	}
}

// A CSMS that breaks a rule of the whitepaper fails the step for that rule.
func Test_lifecycle_security_tlsBroken(t *testing.T) {
	t.Parallel()

	oneSuite := []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}

	for name, test := range map[string]struct {
		subject pkix.Name
		config  *tls.Config
		pattern string
		args    map[string]any
	}{
		"no organization": {
			pkix.Name{CommonName: serverHost}, &tls.Config{MinVersion: tls.VersionTLS12}, patternCertificate, nil,
		},
		"other name": {
			pkix.Name{CommonName: "example.com", Organization: []string{"EVCore"}},
			&tls.Config{MinVersion: tls.VersionTLS12},
			patternCertificate, nil,
		},
		"missing cipher suite": {
			validSubject(), &tls.Config{MinVersion: tls.VersionTLS12, CipherSuites: oneSuite},
			patternCipherSuite,
			map[string]any{"suite": "TLS_RSA_WITH_AES_128_GCM_SHA256"},
		},
		"accepts TLS 1.0": {
			validSubject(), &tls.Config{MinVersion: tls.VersionTLS10}, patternOldTLS, nil, //nolint:gosec // the server under test must be broken
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			state := tlsState(t, test.subject, test.config)

			err := run(t, state, test.pattern, test.args)
			if err == nil || errors.Is(err, api.ErrNotSupported) {
				t.Errorf("error %v, want a failure", err)
			}
		})
	}
}

// An old client offers old cipher suites too, so a CSMS that accepts TLS 1.1
// with one of those breaks the rule.
func Test_lifecycle_security_oldTLSWithOldSuite(t *testing.T) {
	t.Parallel()

	for name, suite := range map[string]uint16{
		"RSA key exchange": tls.TLS_RSA_WITH_AES_128_CBC_SHA,
		"3DES":             tls.TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			state := tlsState(t, validSubject(), &tls.Config{ //nolint:gosec // the server under test must be broken
				MinVersion: tls.VersionTLS10, CipherSuites: append(requiredSuites(), suite),
			})

			if err := run(t, state, patternOldTLS, nil); err == nil {
				t.Error("no error for a CSMS that accepts TLS 1.1")
			}
		})
	}
}

// A CSMS that no longer answers refused nothing.
func Test_lifecycle_security_oldTLSNoAnswer(t *testing.T) {
	t.Parallel()

	state := tlsState(t, validSubject(), &tls.Config{MinVersion: tls.VersionTLS12})
	security := state.Security()

	address, err := url.Parse(security.TLSURL)
	if err != nil {
		t.Fatal(err)
	}

	security.TLSURL = "wss://" + net.JoinHostPort(serverHost, answerOnce(t, address.Port()))
	state.SetSecurity(security)

	if err := run(t, state, patternOldTLS, nil); err == nil || !strings.Contains(err.Error(), "no answer") {
		t.Errorf("error %v, want no answer", err)
	}
}

// answerOnce returns the port of a server that passes its first connection on to
// port, and then stops listening.
func answerOnce(t *testing.T, port string) string {
	t.Helper()

	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", net.JoinHostPort(serverHost, "0"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		client, err := listener.Accept()
		if err != nil {
			return
		}

		_ = listener.Close()

		server, err := new(net.Dialer).DialContext(t.Context(), "tcp", net.JoinHostPort(serverHost, port))
		if err != nil {
			_ = client.Close()

			return
		}

		go func() { _, _ = io.Copy(server, client) }()

		_, _ = io.Copy(client, server)
		_ = client.Close()
	}()

	_, own, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	return own
}

// Without a server the version check proves nothing, so it fails.
func Test_lifecycle_security_oldTLSNeedsAServer(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	state.SetSecurity(api.Security{TLSURL: "wss://127.0.0.1:1"})

	if err := run(t, state, patternOldTLS, nil); err == nil {
		t.Error("no error without a server")
	}
}

// A step that cannot try to connect says why. It is no answer of the CSMS.
func Test_lifecycle_security_tryWithoutEndpoint(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()

	if err := run(t, state, patternTry, profileArgs(0)); err == nil || !strings.Contains(err.Error(), "endpoint") {
		t.Errorf("error %v, want one about the endpoint", err)
	}
}

// A suite of TLS 1.3 cannot be offered with TLS 1.2, so a CSMS that does not
// get it did nothing wrong.
func Test_lifecycle_security_suiteOfTLS13(t *testing.T) {
	t.Parallel()

	err := run(t, mock.NewMockState(), patternCipherSuite, map[string]any{"suite": "TLS_AES_128_GCM_SHA256"})
	if err == nil || !strings.Contains(err.Error(), "unknown TLS 1.2 cipher suite") {
		t.Errorf("error %v, want an unknown TLS 1.2 cipher suite", err)
	}
}
