// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/spf13/cobra/doc"
)

// manDir holds the golden man pages. UPDATE_GOLDEN=1 writes them again.
const manDir = "testdata/man"

// readPages returns the files of a directory by name.
func readPages(t *testing.T, dir string) map[string]string {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		t.Fatal(err)
	}

	pages := make(map[string]string, len(paths))

	for _, path := range paths {
		text, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			t.Fatal(err)
		}

		pages[filepath.Base(path)] = string(text)
	}

	return pages
}

// Test_octane_ManGolden compares the man pages of the command tree with the
// golden files: the same pages, with the same text.
func Test_octane_ManGolden(t *testing.T) {
	t.Parallel()

	// A fixed date, so that the pages do not depend on the day of the test.
	date := time.Date(2026, time.June, 29, 0, 0, 0, 0, time.UTC)
	header := &doc.GenManHeader{Title: "OCTANE", Section: "1", Date: &date}

	root := newRootCmd()
	escapeAngles(root)

	dir := t.TempDir()
	if err := doc.GenManTree(root, header, dir); err != nil {
		t.Fatalf("GenManTree: %v", err)
	}

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.RemoveAll(manDir); err != nil {
			t.Fatal(err)
		}

		if err := os.CopyFS(manDir, os.DirFS(dir)); err != nil {
			t.Fatal(err)
		}
	}

	got, want := readPages(t, dir), readPages(t, manDir)

	names := slices.Sorted(maps.Keys(got))
	if wantNames := slices.Sorted(maps.Keys(want)); !slices.Equal(names, wantNames) {
		t.Errorf("man pages %q, want %q; UPDATE_GOLDEN=1 writes them again", names, wantNames)
	}

	for _, name := range names {
		if got[name] != want[name] {
			t.Errorf("%s differs from its golden file; UPDATE_GOLDEN=1 writes it again", name)
		}
	}
}
