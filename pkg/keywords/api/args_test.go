// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package api_test

import (
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

func TestArgs(t *testing.T) {
	t.Parallel()

	args := api.NewArgs(map[string]any{
		"text": "a", "number": 1, "decimal": 1.5, "flag": true, "wait": time.Second, "station": "CP01",
	})

	if args.String("text") != "a" || args.Int("number") != 1 || args.Float("decimal") != 1.5 ||
		!args.Bool("flag") || args.Duration("wait") != time.Second || args.Station("station") != "CP01" ||
		args.Any("number") != 1 {
		t.Error("an accessor does not return the value of its argument")
	}

	if !args.Has("text") || args.Has("other") || args.Len() != 6 || api.NewArgs(nil).Len() != 0 {
		t.Error("Has or Len is wrong")
	}
}

// A missing key or another type is a bug in a keyword registration, so the
// accessor panics.
func TestArgsPanic(t *testing.T) {
	t.Parallel()

	args := api.NewArgs(map[string]any{"list": []int{1}})

	for name, access := range map[string]func(key string){
		"String":   func(key string) { args.String(key) },
		"Int":      func(key string) { args.Int(key) },
		"Float":    func(key string) { args.Float(key) },
		"Bool":     func(key string) { args.Bool(key) },
		"Duration": func(key string) { args.Duration(key) },
		"Station":  func(key string) { args.Station(key) },
	} {
		if !panics(func() { access("missing") }) || !panics(func() { access("list") }) {
			t.Errorf("%s does not panic for a missing key or another type", name)
		}
	}

	if !panics(func() { args.Any("missing") }) {
		t.Error("Any does not panic for a missing key")
	}
}

func panics(call func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()

	call()

	return false
}

func TestNames(t *testing.T) {
	t.Parallel()

	for got, want := range map[string]string{
		api.LayerPrimitive.String():     "primitive",
		api.LayerDomain.String():        "domain",
		api.OCPP16.String():             "1.6",
		api.Layer(0).String() + "layer": "unknownlayer",
		api.OCPPVersion(0).String():     "unknown",
	} {
		if got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}
