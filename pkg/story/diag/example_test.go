// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package diag_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/octane/pkg/story/diag"
)

// Find the place of a mistake, to show it in an editor. The error comes from
// story.Parse.
func ExampleMissingSpecRefError() {
	var err error = &diag.MissingSpecRefError{
		File:       "boot.story",
		Line:       1,
		Column:     1,
		Suggestion: "add 'Spec-Ref: <section>' to the Meta section",
	}

	var missing *diag.MissingSpecRefError
	if errors.As(err, &missing) {
		fmt.Println(missing.File, missing.Line, missing.Column)
		fmt.Println(missing.Suggestion)
	}
	// Output:
	// boot.story 1 1
	// add 'Spec-Ref: <section>' to the Meta section
}
