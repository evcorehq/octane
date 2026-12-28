// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package story_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/diag"
)

// Read a story. An error has the line and a hint to correct it.
func ExampleParse() {
	const text = `Meta
    Name:      The station waits
    Id:        station_waits
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Wait for nothing
    When  wait 0s
`

	parsed, err := story.Parse("waits.story", []byte(text))
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(parsed.Meta.ID, parsed.Meta.Timeout)

	for _, scenario := range parsed.Scenarios {
		for _, step := range scenario.Steps {
			fmt.Println(step.Position.Line, step.Text)
		}
	}

	_, err = story.Parse("empty.story", []byte("Meta\n    Name: No id\n"))

	var missing *diag.MissingKeyError
	if errors.As(err, &missing) {
		fmt.Println(missing)
	}
	// Output:
	// station_waits 10s
	// 9 wait 0s
	// empty.story:1:1: missing required key "Id"; add 'Id: <snake_case_id>' to the Meta section
}
