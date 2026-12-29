// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"crypto/tls"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/runner"
)

// runCached runs cfg and returns the results of its stories by id.
func runCached(t *testing.T, cfg runner.Config) map[string]runner.StoryResult {
	t.Helper()

	result, err := runner.Run(t.Context(), cfg)
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}

	stories := make(map[string]runner.StoryResult, len(result.Stories))
	for _, one := range result.Stories {
		stories[one.TestID] = one
	}

	return stories
}

// A failed story runs again: the cache never turns it into a pass.
func Test_runner_CacheDoesNotKeepFailedStory(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, filepath.Join(storyDir, "cache_prereq.story"),
		strings.Replace(storyPrereq, "wait 0s", "do what no keyword does", 1))

	cfg := cachedCfg(storyDir, t.TempDir())

	for range 2 {
		got := runCached(t, cfg)["cache_prereq"]
		if got.Status != runner.StatusFailed || got.CacheStatus != runner.CacheMiss {
			t.Errorf("status %s, cache %s, want failed, miss", got.Status, got.CacheStatus)
		}
	}
}

// A result counts only for the settings that it was made with.
func Test_runner_CacheMissWhenSettingsChange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		change func(cfg *runner.Config)
	}{
		{"CSMS endpoint", func(cfg *runner.Config) { cfg.CSMSEndpoint = "ws://other:9000" }},
		{"TLS endpoint", func(cfg *runner.Config) { cfg.Security.TLSURL = "wss://other:9443" }},
		{"TLS endpoint with ECDSA", func(cfg *runner.Config) { cfg.Security.TLSECDSAURL = "wss://other:9445" }},
		{"client certificate endpoint with ECDSA", func(cfg *runner.Config) {
			cfg.Security.ClientCertificateECDSAURL = "wss://other:9446"
		}},
		{"station certificate", func(cfg *runner.Config) {
			cfg.Security = api.Security{
				StationCertificate: &tls.Certificate{Certificate: [][]byte{[]byte("other")}},
			}
		}},
		{"expired certificate", func(cfg *runner.Config) {
			cfg.Security.ExpiredCertificate = &tls.Certificate{Certificate: [][]byte{[]byte("expired")}}
		}},
		{"certificate of another station", func(cfg *runner.Config) {
			cfg.Security.OtherCertificate = &tls.Certificate{Certificate: [][]byte{[]byte("other")}}
		}},
		{"trusted CAs", func(cfg *runner.Config) { cfg.Security.RootCAsHash = "other" }},
		{"parameter", func(cfg *runner.Config) { cfg.Parameters = map[string]string{"idTag": "B"} }},
		{"value", func(cfg *runner.Config) {
			cfg.Values = map[string]json.RawMessage{"tariff": json.RawMessage(`1`)}
		}},
		{"Octane version", func(cfg *runner.Config) { cfg.OctaneVersion = "v0.0.2" }},
		{"OCPP version", func(cfg *runner.Config) { cfg.OCPPVersion = "2.1" }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			storyDir := t.TempDir()
			writeFile(t, filepath.Join(storyDir, "cache_prereq.story"), storyPrereq)

			cfg := cachedCfg(storyDir, t.TempDir())
			runCached(t, cfg)

			test.change(&cfg)

			if got := runCached(t, cfg)["cache_prereq"]; got.CacheStatus != runner.CacheMiss {
				t.Errorf("cache %s after a change, want miss", got.CacheStatus)
			}

			if got := runCached(t, cfg)["cache_prereq"]; got.CacheStatus != runner.CacheHitPass {
				t.Errorf("cache %s without a change, want hit-pass", got.CacheStatus)
			}
		})
	}
}

// A change in a prerequisite also runs the stories that depend on it.
func Test_runner_CacheMissWhenPrerequisiteChanges(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	prerequisite := filepath.Join(storyDir, "cache_prereq.story")

	writeFile(t, prerequisite, storyPrereq)
	writeFile(t, filepath.Join(storyDir, "cache_dependent.story"), storyDependent)

	cfg := cachedCfg(storyDir, t.TempDir())
	runCached(t, cfg)

	writeFile(t, prerequisite, strings.Replace(storyPrereq, "wait 0s", "wait 1ms", 1))

	for id, got := range runCached(t, cfg) {
		if got.CacheStatus != runner.CacheMiss {
			t.Errorf("%s: cache %s, want miss", id, got.CacheStatus)
		}
	}
}

// The same stories in another folder, as in a CI job, keep their results.
func Test_runner_CacheHitInAnotherFolder(t *testing.T) {
	t.Parallel()

	cacheDir := t.TempDir()

	for _, want := range []runner.CacheStatus{runner.CacheMiss, runner.CacheHitPass} {
		storyDir := t.TempDir()
		writeFile(t, filepath.Join(storyDir, "cache_prereq.story"), storyPrereq)

		if got := runCached(t, cachedCfg(storyDir, cacheDir))["cache_prereq"]; got.CacheStatus != want {
			t.Errorf("cache %s, want %s", got.CacheStatus, want)
		}
	}
}

// Without an adapter a new password can change each result, and the cache holds
// no password (ADR 0048).
func Test_runner_CacheNotUsedForAPassword(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		profile int
		control api.Controller
		want    runner.CacheStatus
	}{
		"no password":              {api.SecurityProfileNone, nil, runner.CacheHitPass},
		"password":                 {api.SecurityProfileBasicAuth, nil, runner.CacheBypassed},
		"password over TLS":        {api.SecurityProfileTLS, nil, runner.CacheBypassed},
		"certificate":              {api.SecurityProfileClientCertificate, nil, runner.CacheHitPass},
		"password from an adapter": {api.SecurityProfileBasicAuth, &mock.Controller{}, runner.CacheHitPass},
	} {
		storyDir := t.TempDir()
		writeFile(t, filepath.Join(storyDir, "cache_prereq.story"), storyPrereq)

		cfg := cachedCfg(storyDir, t.TempDir())
		cfg.Security.DefaultProfile = test.profile
		cfg.Control = test.control

		runCached(t, cfg)

		if got := runCached(t, cfg)["cache_prereq"]; got.CacheStatus != test.want {
			t.Errorf("%s: cache %s, want %s", name, got.CacheStatus, test.want)
		}
	}
}
