// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package runner_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/story/ast"
)

func TestFilterMatch(t *testing.T) {
	t.Parallel()

	specRef := "OCPP 2.1 Part 2 -K01 SetChargingProfile, -5.13 ReserveNow, -14.2 Log"
	story := &ast.Story{
		Path: "scenarios/v21/profile.story",
		Meta: ast.Meta{
			Name:    "Set a charging profile",
			ID:      "chargingprofile_set_accepted@2.1",
			SpecRef: &specRef,
			Tags:    []string{"smartcharging", "wire-only"},
		},
	}

	tests := []struct {
		name   string
		filter runner.Filter
		want   bool
	}{
		{"nothing set", runner.Filter{}, true},
		{"id", runner.Filter{IDs: []string{"other", "chargingprofile_set_accepted@2.1"}}, true},
		{"id of another version", runner.Filter{IDs: []string{"chargingprofile_set_accepted"}}, false},
		{"id pattern", runner.Filter{IDs: []string{"chargingprofile_*"}}, true},
		{"broken id pattern", runner.Filter{IDs: []string{"["}}, false},
		{"all tags", runner.Filter{Tags: []string{"WIRE-ONLY", "smartcharging"}}, true},
		{"one tag missing", runner.Filter{Tags: []string{"wire-only", "boot"}}, false},
		{"part of a tag", runner.Filter{Tags: []string{"smart"}}, false},
		{"use case", runner.Filter{Specs: []string{"k01"}}, true},
		{"block", runner.Filter{Specs: []string{"K"}}, true},
		{"letter that starts a word only", runner.Filter{Specs: []string{"R"}}, false},
		{"section", runner.Filter{Specs: []string{"5.13"}}, true},
		{"chapter", runner.Filter{Specs: []string{"5"}}, true},
		{"start of a number", runner.Filter{Specs: []string{"5.1"}}, false},
		{"end of a number", runner.Filter{Specs: []string{"4.2"}}, false},
		{"one of two sections", runner.Filter{Specs: []string{"9.9", "14.2"}}, true},
		{"text of the reference", runner.Filter{Specs: []string{"reservenow"}}, true},
		{"words from two fields", runner.Filter{Words: []string{"PROFILE", "v21"}}, true},
		{"one word missing", runner.Filter{Words: []string{"profile", "firmware"}}, false},
		{"fields together", runner.Filter{Tags: []string{"wire-only"}, Specs: []string{"K02"}}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.filter.Match(story); got != test.want {
				t.Errorf("Match = %t, want %t", got, test.want)
			}
		})
	}
}

// A helper has no Spec-Ref, so a filter by section never selects it.
func TestFilterMatchWithoutSpecRef(t *testing.T) {
	t.Parallel()

	helper := &ast.Story{Meta: ast.Meta{ID: "connect"}}

	if (runner.Filter{Specs: []string{"K"}}).Match(helper) {
		t.Error("a story without Spec-Ref matches a section")
	}

	if !(runner.Filter{Words: []string{"connect"}}).Match(helper) {
		t.Error("a story without Spec-Ref does not match a word")
	}
}
