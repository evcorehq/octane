// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package strictness_test

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/evcorehq/octane/pkg/runner"
)

const (
	repositoryRoot = "../.."

	// prerequisiteMark is in the id of each copy of a prerequisite.
	prerequisiteMark = "_of_story_"
	storySuffix      = ".story"

	// parallelStories lets the stories that wait for the CSMS wait together. A
	// slow machine still answers each operator step in time.
	parallelStories = 48

	// leastFailedShare is the part of the stories, in percent, that must run
	// and fail. The others need a certificate or another part of a lab.
	leastFailedShare = 75
	percent          = 100
)

var (
	// storyID and dependsID match the id of a story and of a prerequisite.
	storyID   = regexp.MustCompile(`(?m)^    Id: +(\w+)`)
	dependsID = regexp.MustCompile(`(?m)^      - id: +(\w+)`)

	// stationName is the start of the name of a station, such as "CP01".
	stationName = regexp.MustCompile(`"CP`)

	// longWait is a step that only lets time pass.
	longWait = regexp.MustCompile(`wait \d+ seconds`)
)

// rightStories returns the stories that ask only for what the CSMS of the test does
// right: it opens connections, chooses a subprotocol and starts a station.
func rightStories() []string {
	return []string{
		"chargingstation_boot_accepted",
		"chargingstation_boot_accepted_ocpp21",
		"chargingstation_connection_established",
		"chargingstation_subprotocol_negotiated",
		"chargingstation_subprotocol_negotiated_ocpp21",
		"connector_status_available",
		"station_boot_accepted",
		"station_connection_established",
		"station_subprotocol_negotiated",
	}
}

// emptyAnswerStories returns the stories in which the right answer to each message
// is a payload without a field.
func emptyAnswerStories() []string {
	return []string{
		"boot_sequence_accepted",
		"connector_lock_problem",
		"customdata_received_accepted",
		"deralarm_undervoltage_reported",
		"externallimit_cleared_idle",
		"externallimit_set_notified",
		"metervalues_clock_idle",
		"monitoringevent_hardwired_accepted",
		"monitoringevent_periodic_accepted",
		"monitoringevent_periodic_repeated",
		"monitoringevent_threshold_cleared",
	}
}

// TestNoStoryPassesWithAWrongCSMS runs every story of the library against a CSMS
// that boots stations and then never does what a story asks for. A story that
// passes proves nothing about a CSMS.
func TestNoStoryPassesWithAWrongCSMS(t *testing.T) {
	t.Parallel()

	stories := isolatedStories(t)
	parameters := defaultParameters(t)

	for name, csms := range map[string]struct {
		answer answers
		passed []string
	}{
		// The payload has no field, also when a field is required.
		"empty payloads": {
			func(got call) []message { return result(got, `{}`) },
			slices.Concat(rightStories(), emptyAnswerStories()),
		},
		"CALLERROR": {
			func(got call) []message { return text(`[4,` + got.uniqueID + `,"InternalError","",{}]`) },
			rightStories(),
		},
	} {
		// One CSMS for each version: a story has the same stations in all of them.
		for _, version := range []string{"1.6", "2.0.1", "2.1"} {
			t.Run(name+" "+version, func(t *testing.T) {
				t.Parallel()

				endpoint, operator := startCSMS(t, startsRight(csms.answer))

				got, err := runner.Run(t.Context(), runner.Config{
					StoryPaths: []string{stories}, NoCache: true, CSMSEndpoint: endpoint, Control: operator,
					MaxParallel: parallelStories, Parameters: parameters, OCPPVersion: version,
				})
				if err != nil {
					t.Fatalf("run: %v", err)
				}

				checkAllFailed(t, got, csms.passed)
			})
		}
	}
}

// startsRight returns the answers of a CSMS that does the start of a station right,
// so that the prerequisites of a story pass: each BootNotification, and the first
// message after it of each other action that they send. It gives every other
// message the wrong answer.
func startsRight(wrong answers) answers {
	var (
		mu   sync.Mutex
		seen = map[string][]string{}
	)

	return func(got call) []message {
		mu.Lock()
		defer mu.Unlock()

		if got.action == actionBoot {
			seen[got.station] = nil

			return boots(got)
		}

		if !slices.Contains(seen[got.station], got.action) {
			seen[got.station] = append(seen[got.station], got.action)

			switch got.action {
			case actionHeartbeat:
				return result(got, `{"currentTime":"`+now()+`"}`)
			case "StatusNotification", "NotifyEvent":
				return result(got, `{}`)
			default:
			}
		}

		return wrong(got)
	}
}

// checkAllFailed checks that the stories passed passed and no other, and that most
// of the others ran and failed because of the wire.
func checkAllFailed(t *testing.T, got *runner.RunResult, passed []string) {
	t.Helper()

	var stories, failed int

	for _, story := range got.Stories {
		if strings.Contains(story.TestID, prerequisiteMark) {
			continue
		}

		stories++

		id, _, _ := strings.Cut(story.TestID, "@")
		if slices.Contains(passed, id) {
			if story.Status != runner.StatusPassed {
				t.Errorf("%s: status %v, want passed: %v", story.TestID, story.Status, story.Findings)
			}

			continue
		}

		switch story.Status {
		case runner.StatusPassed:
			t.Errorf("%s passed with a CSMS that does nothing right", story.TestID)
		case runner.StatusFailed:
			failed++

			if story.Failure != runner.FailureWire {
				t.Errorf("%s: failure %q, want %q: %v", story.TestID, story.Failure, runner.FailureWire, story.Findings)
			}
		case runner.StatusSkipped:
		default:
			t.Errorf("%s: unknown status %v", story.TestID, story.Status)
		}
	}

	if failed*percent < stories*leastFailedShare {
		t.Errorf("only %d of %d stories ran and failed, want %d%%", failed, stories, leastFailedShare)
	}
}

// isolatedStories copies the story library to a directory, each story with
// stations and prerequisites of its own, so that no story changes the result of
// another one. It returns the directory.
func isolatedStories(t *testing.T) string {
	t.Helper()

	library := map[string]string{}

	root := os.DirFS(filepath.Join(repositoryRoot, "scenarios"))

	err := fs.WalkDir(root, ".", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, storySuffix) {
			return err
		}

		content, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}

		id := storyID.FindSubmatch(content)
		library[string(id[1])] = string(content)

		return nil
	})
	if err != nil {
		t.Fatalf("read the stories: %v", err)
	}

	target := t.TempDir()

	for number, id := range slices.Sorted(maps.Keys(library)) {
		isolate(t, library, target, id, "", number)
	}

	return target
}

// isolate writes the story id, with suffix after its id, to the directory target.
// Its stations have the number in their name, and so have its prerequisites, which
// it writes too.
func isolate(t *testing.T, library map[string]string, target, id, suffix string, number int) {
	t.Helper()

	content := longWait.ReplaceAllString(library[id], "wait 1 seconds")
	content = stationName.ReplaceAllString(content, fmt.Sprintf(`"S%dCP`, number))
	content = storyID.ReplaceAllString(content, "${0}"+suffix)

	ofStory := prerequisiteMark + strconv.Itoa(number)

	for _, needed := range dependsID.FindAllStringSubmatch(content, -1) {
		isolate(t, library, target, needed[1], ofStory, number)
	}

	content = dependsID.ReplaceAllString(content, "${0}"+ofStory)

	if err := os.WriteFile(filepath.Join(target, id+suffix+storySuffix), []byte(content), storyMode); err != nil {
		t.Fatalf("copy the stories: %v", err)
	}
}

// defaultParameters returns the story parameters of octane.yml.
func defaultParameters(t *testing.T) map[string]string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(repositoryRoot, "octane.yml"))
	if err != nil {
		t.Fatalf("read octane.yml: %v", err)
	}

	var config struct {
		Parameters map[string]string `yaml:"parameters"`
	}

	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatalf("read octane.yml: %v", err)
	}

	// The stories that let a station wait for its driver need not wait long.
	config.Parameters["connectionTimeOut"] = "1s"

	return config.Parameters
}
