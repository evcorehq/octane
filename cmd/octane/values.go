// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

// flagValuesFile is the flag that names the file with the values of the run
// (ADR 0031).
const flagValuesFile = "values-file"

var errNoValues = errors.New("the file must hold one JSON object")

// registerRunValuesFlag registers the flag of "octane run" for the values of
// the run.
func registerRunValuesFlag(cmd *cobra.Command, flags *runFlagsT) {
	cmd.Flags().StringVar(
		&flags.valuesFile,
		flagValuesFile,
		emptyFlagValue,
		"JSON file with the values of this run, one object with a value for each name; "+
			"a story that needs a missing value is skipped",
	)
}

// loadValues reads the values of the run. It returns nil when path is empty.
func loadValues(path string) (map[string]json.RawMessage, error) {
	if path == emptyFlagValue {
		return nil, nil //nolint:nilnil // nil means no values, as in runner.Config
	}

	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil || values == nil {
		return nil, fmt.Errorf("%q: %w", path, errors.Join(errNoValues, err))
	}

	return values, nil
}

// mustValues is loadValues, but it exits with a configuration error.
func mustValues(path string) map[string]json.RawMessage {
	values, err := loadValues(path)
	if err != nil {
		dieErrf(exitcode.ConfigError, "octane: --%s: %v\n", flagValuesFile, err)
	}

	return values
}
