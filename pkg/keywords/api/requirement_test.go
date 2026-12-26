// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package api_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

func TestBrokenRequirements(t *testing.T) {
	t.Parallel()

	serial := &api.RequirementError{Requirement: "A00.FR.508", Err: errors.New("no serial number")}
	owner := &api.RequirementError{Requirement: "A00.FR.509", Err: errors.New("no owner")}

	for name, test := range map[string]struct {
		err  error
		want []string
	}{
		"no error":  {err: nil, want: nil},
		"no rule":   {err: errors.New("no answer"), want: nil},
		"wrapped":   {err: fmt.Errorf("station: %w", serial), want: []string{"A00.FR.508"}},
		"two rules": {err: fmt.Errorf("server: %w", errors.Join(serial, owner)), want: []string{"A00.FR.508", "A00.FR.509"}},
	} {
		if got := api.BrokenRequirements(test.err); !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}

	if !errors.Is(serial, serial.Err) || serial.Error() != "no serial number" {
		t.Errorf("the error hides its cause: %v", serial)
	}
}
