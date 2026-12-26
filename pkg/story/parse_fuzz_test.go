// SPDX-License-Identifier: MIT

//go:build !functional && !integration

// Package story_test — fuzz test for the story parser (T-001-43).
//
// FuzzParse feeds random byte sequences to Parse and asserts that it returns a
// story, or an error that names its line and column.
package story_test

import (
	"reflect"
	"regexp"
	"testing"

	"github.com/evcorehq/octane/pkg/story"
)

// FuzzParse is a property-based fuzz test: any byte sequence gives a story or a
// error with its position, never both, and the same one each time.
// The corpus seeds are representative slices of the .story DSL grammar.
func FuzzParse(f *testing.F) {
	// Seed corpus: minimal valid story.
	f.Add([]byte(
		"Meta\n" +
			"    Name: x\n" +
			"    Id:   x\n" +
			"    Tags: helper\n" +
			"    Stations: 1\n\n" +
			"Scenario: s\n" +
			"    When action\n",
	))

	// Seed corpus: empty input.
	f.Add([]byte(""))

	// Seed corpus: comment-only file.
	f.Add([]byte("# just a comment\n"))

	// Seed corpus: depends block.
	f.Add([]byte(
		"Meta\n" +
			"    Name:     Boot\n" +
			"    Id:       boot\n" +
			"    Spec-Ref: OCPP 1.6 -B01\n" +
			"    Tags:     core\n" +
			"    Stations: 1\n" +
			"    Depends:\n" +
			"      - id:    other\n" +
			"        scope: per-station\n\n" +
			"Scenario: s\n" +
			"    Given precondition\n",
	))

	// Seed corpus: binary noise.
	f.Add([]byte{0x00, 0xff, 0x80, 0x01, 0x7f})

	// Seed corpus: lines that only start with a keyword.
	f.Add([]byte("Metaphor: x\n"))
	f.Add([]byte("Meta\n    Name: x\n    Id: x\n    Tags: helper\n    Stations: 1\nScenario x\n    Whenever action\n"))

	position := regexp.MustCompile(`^fuzz\.story:[1-9]\d*:[1-9]\d*: `)

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := story.Parse("fuzz.story", data)
		if (got == nil) == (err == nil) || (err != nil && !position.MatchString(err.Error())) {
			t.Fatalf("Parse(%q) = %v, %v; want a story, or an error with its position", data, got, err)
		}

		again, errAgain := story.Parse("fuzz.story", data)
		if !reflect.DeepEqual(got, again) || !reflect.DeepEqual(err, errAgain) {
			t.Fatalf("Parse(%q) gives another result the second time", data)
		}

		if got != nil && len(got.Scenarios) == 0 {
			t.Fatalf("Parse(%q) gives a story without a scenario", data)
		}
	})
}
