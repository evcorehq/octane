// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package strictness_test tests OCTANE as OCTANE tests a CSMS: it runs stories
// against a CSMS with a known defect and checks that they fail.
package strictness_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/ocpp16"
	"github.com/evcorehq/octane/pkg/keywords/ocpp201"
	"github.com/evcorehq/octane/pkg/keywords/ocpp21"
	"github.com/evcorehq/octane/pkg/keywords/primitive"
	"github.com/evcorehq/octane/pkg/runner"
)

const storyMode = 0o600

func TestMain(m *testing.M) {
	primitive.Register()
	lifecycle.Register()
	ocpp16.Register()
	ocpp201.Register()
	ocpp21.Register()
	m.Run()
}

// bootStories returns, for each version, a function that writes the story of a
// boot and a heartbeat with a number.
func bootStories() map[string]func(number int) string {
	version2 := func(tag string) func(int) string {
		return func(number int) string { return fmt.Sprintf(storyBoot2, number, tag) }
	}

	return map[string]func(int) string{
		"1.6":   func(number int) string { return fmt.Sprintf(storyBoot16, number) },
		"2.0.1": version2("ocpp2.0.1"),
		"2.1":   version2("ocpp2.1"),
	}
}

// runCases runs one story for each case, all at once, against a CSMS that boots
// stations and answers the Heartbeat of station CP<n> with case n. It returns
// the result of each case.
func runCases(t *testing.T, write func(number int) string, cases []defect) []runner.StoryResult {
	t.Helper()

	dir := t.TempDir()

	for number := range cases {
		path := filepath.Join(dir, fmt.Sprintf("heartbeat_%d.story", number))
		if err := os.WriteFile(path, []byte(write(number)), storyMode); err != nil {
			t.Fatalf("write the story: %v", err)
		}
	}

	endpoint, operator := startCSMS(t, func(got call) []message {
		number, err := strconv.Atoi(strings.TrimPrefix(got.station, "CP"))
		if got.action != actionHeartbeat || err != nil {
			return boots(got)
		}

		return cases[number].answer(got)
	})

	got, err := runner.Run(t.Context(), runner.Config{
		StoryPaths: []string{dir}, NoCache: true, CSMSEndpoint: endpoint, Control: operator, MaxParallel: len(cases),
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(got.Stories) != len(cases) {
		t.Fatalf("%d results, want %d", len(got.Stories), len(cases))
	}

	results := make([]runner.StoryResult, len(cases))

	for _, story := range got.Stories {
		number, err := strconv.Atoi(strings.TrimPrefix(story.TestID, "heartbeat_"))
		if err != nil {
			t.Fatalf("result of an unknown story %q", story.TestID)
		}

		results[number] = story
	}

	return results
}
