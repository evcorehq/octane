// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package story_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/diag"
)

// Each story in testdata/negative breaks one rule. The error has the type of
// that rule, and its text names the place, the problem and the solution.
func TestParse_invalidStories(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		kind error
		text string
	}{
		"missing_name": {
			kind: &diag.MissingKeyError{},
			text: `missing_name.story:1:1: missing required key "Name"; add 'Name: <test name>' to the Meta section`,
		},
		"missing_id": {
			kind: &diag.MissingKeyError{},
			text: `missing_id.story:1:1: missing required key "Id"; add 'Id: <snake_case_id>' to the Meta section`,
		},
		"missing_stations": {
			kind: &diag.MissingKeyError{},
			text: `missing_stations.story:1:1: missing required key "Stations"; add 'Stations: 1' to the Meta section`,
		},
		"missing_tags": {
			kind: &diag.MissingKeyError{},
			text: `missing_tags.story:1:1: missing required key "Tags"; add 'Tags: <comma-separated tags>' to the Meta section`,
		},
		"missing_spec_ref": {
			kind: &diag.MissingSpecRefError{},
			text: `missing_spec_ref.story:1:1: missing Spec-Ref; add 'Spec-Ref: <section>' or add the 'helper' tag`,
		},
		"spec_ref_on_helper": {
			kind: &diag.SpecRefOnHelperError{},
			text: `spec_ref_on_helper.story:4:14: helper story must not have Spec-Ref "OCPP 2.0.1 -B01 BootNotification"; remove the Spec-Ref key from helper stories`,
		},
		"malformed_depends_no_id": {
			kind: &diag.MalformedDependsError{},
			text: `malformed_depends_no_id.story:8:7: malformed Depends entry [0]: missing id field; add '  - id: <story-id>' to the Depends block`,
		},
		"malformed_depends_bad_scope": {
			kind: &diag.MalformedDependsError{},
			text: `malformed_depends_bad_scope.story:9:15: malformed Depends entry [0]: unknown scope value: "once-per-universe"; scope must be per-station, per-run, or global`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			file := name + ".story"

			src, err := os.ReadFile(filepath.Join("testdata", "negative", file))
			if err != nil {
				t.Fatal(err)
			}

			_, err = story.Parse(file, src)
			if reflect.TypeOf(err) != reflect.TypeOf(test.kind) || err.Error() != test.text {
				t.Errorf("Parse = %T %q, want %T %q", err, err, test.kind, test.text)
			}
		})
	}
}
