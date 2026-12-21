// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner

import (
	"testing"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

func TestRunnerStateControl(t *testing.T) {
	t.Parallel()

	if got := newRunnerState(clock.Real(), "", nil).Control(); got != nil {
		t.Errorf("Control() = %v, want nil without a control endpoint", got)
	}

	controller := &mock.Controller{}
	if got := newRunnerState(clock.Real(), "", controller).Control(); got != controller {
		t.Errorf("Control() = %v, want the configured controller", got)
	}
}
