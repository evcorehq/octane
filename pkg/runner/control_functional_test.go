// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

func TestRunnerStateControl(t *testing.T) {
	t.Parallel()

	if got := newRunnerState(clock.Real(), "", nil, api.Security{}, nil).Control(); got != nil {
		t.Errorf("Control() = %v, want nil without a control endpoint", got)
	}

	controller := &mock.Controller{}
	if got := newRunnerState(clock.Real(), "", controller, api.Security{}, nil).Control(); got != controller {
		t.Errorf("Control() = %v, want the configured controller", got)
	}
}

// TestRunnerStateRunValue checks that a story reads the values of Config.Values.
func TestRunnerStateRunValue(t *testing.T) {
	t.Parallel()

	values := map[string]json.RawMessage{"name": json.RawMessage(`1`)}
	state := newRunnerState(clock.Real(), "", nil, api.Security{}, values)

	if got, ok := state.RunValue("name"); !ok || string(got) != "1" {
		t.Errorf("RunValue(name) = %s, %t; want 1", got, ok)
	}

	if got, ok := state.RunValue("other"); ok {
		t.Errorf("RunValue(other) = %s, want none", got)
	}
}
