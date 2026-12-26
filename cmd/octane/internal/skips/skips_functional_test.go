// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package skips_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/evcorehq/octane/cmd/octane/internal/skips"
)

const written = `# Stories that a person decided not to run (ADR 0038). Each one counts as failed.
# "octane skip" and "octane tui" write this file.
skips:
  - story: a_story
    reason: 'not built: yet'
    by: Ana
    at: 2026-12-26T09:00:00Z
  - story: b_story
`

func TestSet_SaveAndLoad(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "octane-skips.yaml")
	at := time.Date(2026, time.December, 26, 9, 0, 0, 0, time.UTC)
	set := skips.Set{"b_story": {}, "a_story": {Reason: "not built: yet", By: "Ana", At: at}}

	err := set.Save(path)
	if err != nil {
		t.Fatal(err)
	}

	text, err := os.ReadFile(path)
	if err != nil || string(text) != written {
		t.Errorf("%v, got\n%s\nwant\n%s", err, text, written)
	}

	got, err := skips.Load(path)
	if err != nil || !maps.Equal(got, set) {
		t.Errorf("Load = %+v, %v, want %+v", got, err, set)
	}

	left, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(left) != 1 {
		t.Errorf("%d files, %v, want only the skips", len(left), err)
	}
}

func TestSet_SaveFails(t *testing.T) {
	t.Parallel()

	err := skips.Set{}.Save(filepath.Join(t.TempDir(), "missing", "skips.yaml"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Save = %v", err)
	}
}

func TestLoad_Wrong(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		text string
		want error
	}{
		"no story":  {text: "skips:\n  - reason: x\n", want: skips.ErrNoStory},
		"twice":     {text: "skips:\n  - story: x\n  - story: x\n", want: skips.ErrTwice},
		"wrong key": {text: "skips:\n  - id: x\n"},
	} {
		path := filepath.Join(t.TempDir(), "skips.yaml")

		err := os.WriteFile(path, []byte(test.text), 0o600)
		if err != nil {
			t.Fatal(err)
		}

		_, err = skips.LoadOrEmpty(path)
		if err == nil || (test.want != nil && !errors.Is(err, test.want)) {
			t.Errorf("%s: error %v, want %v", name, err, test.want)
		}
	}
}

func TestLoad_NoFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "skips.yaml")

	_, err := skips.Load(path)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load = %v", err)
	}

	set, err := skips.LoadOrEmpty(path)
	if err != nil || set == nil || len(set) != 0 {
		t.Errorf("LoadOrEmpty = %v, %v", set, err)
	}
}

func TestPathFor(t *testing.T) {
	t.Parallel()

	for profile, want := range map[string]string{
		"":                           "octane-skips.yaml",
		"connections/citrineos.yaml": "connections/citrineos.skips.yaml",
	} {
		if got := skips.PathFor(profile); got != want {
			t.Errorf("PathFor(%q) = %q, want %q", profile, got, want)
		}
	}
}
