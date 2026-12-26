// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package story_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
)

const (
	validMeta = "Meta\n    Name: A story\n    Id: a_story\n    Tags: helper\n    Stations: 1\n"
	validBody = "\nScenario: One\n    When one\n    Then two\n"
)

// A mistake in a story is an error with its place. Without one the author would
// not know that a part of the story does not run.
func TestParse_mistakes(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ src, text string }{
		"parallel without its end": {
			validMeta + "\nScenario: One\nParallel\n    When one\n\nTeardown\n    Disconnect\n",
			"s.story:11:1: unexpected Teardown, expected End-Parallel",
		},
		"parallel at the end of the file": {
			validMeta + "\nScenario: One\nParallel\n    When one\n",
			"s.story:10:1: unexpected EOF, expected End-Parallel",
		},
		"badly indented step in a parallel": {
			validMeta + "\nScenario: One\nParallel\n    When one\n  Then two\nEnd-Parallel\n",
			"s.story:10:1: unexpected Illegal, expected End-Parallel",
		},
		"empty name":     {strings.Replace(validMeta, "A story", "", 1) + validBody, `missing required key "Name"`},
		"empty id":       {strings.Replace(validMeta, "a_story", "", 1) + validBody, `missing required key "Id"`},
		"empty spec-ref": {strings.Replace(validMeta, "helper", "core\n    Spec-Ref:", 1) + validBody, "missing Spec-Ref"},
		"negative timeout": {
			validMeta + "    Timeout: -5s\n" + validBody,
			`s.story:6:14: want a duration above zero: Timeout value "-5s"`,
		},
		"zero cache time": {
			validMeta + "    Cache-TTL: 0s\n" + validBody,
			`s.story:6:16: want a duration above zero: Cache-TTL value "0s"`,
		},
		"repeated key": {
			validMeta + "    Id: other\n" + validBody,
			`s.story:6:5: the Meta section has a key twice: "Id"`,
		},
		"dependency on the line of the key": {
			validMeta + "    Depends: other\n" + validBody,
			"s.story:6:14: malformed Depends entry [0]: a value on the line of the key",
		},
		"dependency that is not indented": {
			validMeta + "    Depends:\n    - id: other\n" + validBody,
			"s.story:7:5: malformed Depends entry [0]: the entry has the indent of a Meta key",
		},
		"dependency without a dash": {
			validMeta + "    Depends:\n        id: other\n" + validBody,
			"s.story:7:9: malformed Depends entry [0]: no '-' before the first field",
		},
		"dependency without a colon": {
			validMeta + "    Depends:\n      - other\n" + validBody,
			"s.story:7:",
		},
		"parameter with a type": {
			validMeta + "    Parameters: n\n\nScenario: One\n    When {n:int}\n",
			"s.story:9:5: unbound parameter(s) {n:int}",
		},
		"column of a value": {
			strings.Replace(validMeta, "Stations: 1", "Stations:   x", 1) + validBody,
			"s.story:5:17: stations value is not a valid integer",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := story.Parse("s.story", []byte(test.src))
			if err == nil || !strings.Contains(err.Error(), test.text) {
				t.Errorf("Parse: error %v, want %q", err, test.text)
			}
		})
	}
}

// Comments and empty lines change nothing, also between the lines of a section.
func TestParse_commentsAnywhere(t *testing.T) {
	t.Parallel()

	const depends = "    Depends:\n      - id: first\n        scope: per-run\n"

	src := validMeta + depends + "\nBackground\n    Given zero\n" + validBody +
		"Parallel\n    And three\n      and more\nEnd-Parallel\n\nTeardown\n    Disconnect\n"

	want, err := story.Parse("s.story", []byte(src))
	if err != nil {
		t.Fatal(err)
	}

	for _, line := range []string{"# comment", "  # comment", "    # a: comment", "        # comment", "  ", "    ", "        "} {
		got, err := story.Parse("s.story", []byte(strings.ReplaceAll(src, "\n", "\n"+line+"\n")))
		if err != nil {
			t.Errorf("with the line %q: %v", line, err)

			continue
		}

		if !reflect.DeepEqual(texts(got), texts(want)) || !reflect.DeepEqual(got.Meta.Tags, want.Meta.Tags) ||
			len(got.Meta.Depends) != 1 || got.Meta.Depends[0].Scope != want.Meta.Depends[0].Scope {
			t.Errorf("with the line %q the story is %+v, want %+v", line, got, want)
		}
	}
}

// texts returns the text of each step.
func texts(parsed *ast.Story) []string {
	steps := slices.Concat(parsed.Background, parsed.Scenarios[0].Steps, parsed.Teardown)
	result := make([]string, len(steps))

	for index, step := range steps {
		result[index] = step.Text
	}

	return result
}
