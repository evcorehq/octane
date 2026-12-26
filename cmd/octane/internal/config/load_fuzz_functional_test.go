// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/config"
)

// FuzzLoad reads any configuration file. A file that Load refuses gives the zero
// Config, not a part of the file.
func FuzzLoad(f *testing.F) {
	for _, seed := range []string{
		"", "cacheDir: x\n", "maxParallel: many\n", "cacheDir: x\nlockTimeout: 5\nmaxParallel: many\n", "a: &a [*a]\n", "[", "null\n",
	} {
		f.Add([]byte(seed))
	}

	path := filepath.Join(f.TempDir(), "octane.yml")

	f.Fuzz(func(t *testing.T, text []byte) {
		if err := os.WriteFile(path, text, 0o600); err != nil {
			t.Fatal(err)
		}

		if got, err := config.Load(path); err != nil && !reflect.DeepEqual(got, config.Config{}) {
			t.Fatalf("Load = %+v with error %v", got, err)
		}
	})
}
