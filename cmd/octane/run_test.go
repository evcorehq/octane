// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/config"
)

func TestParseParameterOverrides(t *testing.T) {
	t.Parallel()

	got, err := parseParameterOverrides([]string{
		"valid_idTag=AABBCC",
		"meterStart=0",
	})
	if err != nil {
		t.Fatalf("parseParameterOverrides: %v", err)
	}

	if got["valid_idTag"] != "AABBCC" {
		t.Errorf("valid_idTag: want %q, got %q", "AABBCC", got["valid_idTag"])
	}

	if got["meterStart"] != "0" {
		t.Errorf("meterStart: want %q, got %q", "0", got["meterStart"])
	}
}

func TestParseParameterOverridesRejectsMalformedValue(t *testing.T) {
	t.Parallel()

	_, err := parseParameterOverrides([]string{"valid_idTag"})
	if err == nil {
		t.Fatal("parseParameterOverrides: want malformed value error, got nil")
	}
}

func Test_applyRunFlagOverrides_noFlagsKeepsConfig(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		StoriesDir:         "stories",
		CacheDir:           "/file/cache",
		MaxParallel:        3,
		OCPPVersion:        "1.6",
		LockTimeout:        time.Minute,
		InsecureSkipVerify: true,
		FailOn:             "major",
		Parameters:         map[string]string{"meterStart": "1"},
	}

	got := applyRunFlagOverrides(cfg, &globalFlagsT{}, &runFlagsT{})
	if !reflect.DeepEqual(got, cfg) {
		t.Errorf("applyRunFlagOverrides = %+v, want %+v", got, cfg)
	}
}

func Test_applyRunFlagOverrides_everyFlagWins(t *testing.T) {
	t.Parallel()

	cfg := config.Default()
	cfg.OCPPVersion = "1.6"
	cfg.Parameters = map[string]string{"meterStart": "1", "vendor": "ACME"}

	got := applyRunFlagOverrides(cfg, &globalFlagsT{cacheDir: "/flag/cache"}, &runFlagsT{
		maxParallel:        3,
		ocppVersion:        "2.1",
		lockTimeout:        time.Second,
		failOn:             "major",
		insecureSkipVerify: true,
		params:             []string{"meterStart=2"},
		changed:            func(string) bool { return true },
	})

	want := config.Config{
		StoriesDir:         "scenarios",
		CacheDir:           "/flag/cache",
		MaxParallel:        3,
		OCPPVersion:        "2.1",
		LockTimeout:        time.Second,
		InsecureSkipVerify: true,
		FailOn:             "major",
		Parameters:         map[string]string{"meterStart": "2", "vendor": "ACME"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("applyRunFlagOverrides = %+v, want %+v", got, want)
	}
}

func Test_applyRunFlagOverrides_zeroValueWins(t *testing.T) {
	t.Parallel()

	cfg := config.Default()
	cfg.InsecureSkipVerify = true

	flags := &runFlagsT{}
	cmd := &cobra.Command{}
	registerRunExecutionFlags(cmd, flags)

	err := cmd.ParseFlags([]string{"--max-parallel", "0", "--lock-timeout", "0", "--insecure-skip-verify=false"})
	if err != nil {
		t.Fatal(err)
	}

	got := applyRunFlagOverrides(cfg, &globalFlagsT{}, flags)
	if got.MaxParallel != 0 || got.LockTimeout != 0 || got.InsecureSkipVerify {
		t.Errorf("applyRunFlagOverrides = %+v, want the zero values of the flags", got)
	}
}

func Test_applyRunFlagOverrides_allMeansEveryVersion(t *testing.T) {
	t.Parallel()

	cfg := config.Default()
	cfg.OCPPVersion = "1.6"

	got := applyRunFlagOverrides(cfg, &globalFlagsT{}, &runFlagsT{ocppVersion: allVersions})
	if got.OCPPVersion != "" {
		t.Errorf("OCPPVersion = %q, want none", got.OCPPVersion)
	}
}
