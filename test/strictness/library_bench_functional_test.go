// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package strictness_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/story"
)

// BenchmarkParseLibrary parses every story of the library.
func BenchmarkParseLibrary(b *testing.B) {
	texts := readLibrary(b)

	for b.Loop() {
		for path, text := range texts {
			if _, err := story.Parse(path, text); err != nil {
				b.Fatal(err)
			}
		}
	}
}

// BenchmarkResolveLibrary finds the keyword of every scenario step of the library
// for OCPP 1.6. The run does it before each step, while the CSMS waits.
func BenchmarkResolveLibrary(b *testing.B) {
	var steps []string

	for path, text := range readLibrary(b) {
		if !strings.HasPrefix(path, "v16/") {
			continue
		}

		parsed, err := story.Parse(path, text)
		if err != nil {
			b.Fatal(err)
		}

		for _, scenario := range parsed.Scenarios {
			for _, step := range scenario.Steps {
				// A step with a parameter resolves only after the run fills it in.
				if _, err := registry.Resolve(step.Text, api.OCPP16); err == nil {
					steps = append(steps, step.Text)
				}
			}
		}
	}

	if len(steps) == 0 {
		b.Fatal("no step resolves")
	}

	for b.Loop() {
		for _, step := range steps {
			if _, err := registry.Resolve(step, api.OCPP16); err != nil {
				b.Fatal(err)
			}
		}
	}

	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(steps)), "ns/step")
}

// readLibrary returns the text of each story in scenarios by its path.
func readLibrary(b *testing.B) map[string][]byte {
	b.Helper()

	library := os.DirFS(filepath.Join(repositoryRoot, "scenarios"))
	texts := map[string][]byte{}

	err := fs.WalkDir(library, ".", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, storySuffix) {
			return err
		}

		texts[path], err = fs.ReadFile(library, path)

		return err
	})
	if err != nil {
		b.Fatalf("read the library: %v", err)
	}

	return texts
}
