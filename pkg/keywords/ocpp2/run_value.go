// SPDX-License-Identifier: MIT

package ocpp2

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// runHasValue implements:
//
//	the run has the value {name:string}
//
// It gives the story the value that the operator set for this run, under the
// name in angle brackets (ADR 0031). When the run has no such value, the story
// cannot run and ends as skipped.
func runHasValue(_ context.Context, state api.State, args api.Args) error {
	name := args.String("name")

	text, ok := state.RunValue(name)
	if !ok {
		return fmt.Errorf("%w: no value %q; give it with --values-file", api.ErrNotSupported, name)
	}

	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return fmt.Errorf("the value %q of the run: %w", name, err)
	}

	keepValue(state, name, value)

	return nil
}
