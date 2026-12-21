// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"testing"

	"github.com/evcorehq/octane/pkg/control"
)

func TestNewControlClient(t *testing.T) {
	t.Setenv(controlTokenEnv, "secret")

	if got := newControlClient(""); got != nil {
		t.Errorf("newControlClient(\"\") = %v, want nil", got)
	}

	if _, ok := newControlClient("http://localhost:9300").(*control.Client); !ok {
		t.Error("newControlClient: want a *control.Client for a valid endpoint")
	}
}
