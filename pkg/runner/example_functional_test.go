// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/evcorehq/octane/pkg/runner"
)

// Run the stories of a folder. This story sends nothing, so it needs no CSMS.
// A program registers the keywords first, with the Register function of each
// package of keywords. Here TestMain has done so.
func ExampleRun() {
	const story = `Meta
    Name:      The station waits
    Id:        station_waits
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Wait for nothing
    When  wait 0s
`

	const ownerOnly = 0o600

	dir, err := os.MkdirTemp("", "stories")
	if err != nil {
		fmt.Println(err)

		return
	}

	defer func() { _ = os.RemoveAll(dir) }()

	err = os.WriteFile(
		filepath.Join(dir, "waits.story"), []byte(story), ownerOnly,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	result, err := runner.Run(context.Background(), runner.Config{
		StoryPaths: []string{dir},
		NoCache:    true,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, story := range result.Stories {
		fmt.Println(story.TestID, story.Status)
	}
	// Output:
	// station_waits passed
}
