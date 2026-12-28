// SPDX-License-Identifier: MIT

// Package skips reads and writes the file of the recorded skips (ADR 0038):
// the stories that a person decided not to run against a CSMS.
//
// Each entry of the file has the id of a story. It can also have the reason, the
// person and the time:
//
//	skips:
//	  - story: chargepoint_boot_accepted
//	    reason: the CSMS adds this in the next release
//	    by: an operator
//
// [Load] reads the file, and [PathFor] gives the file of a connection profile.
package skips

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/evcorehq/octane/pkg/runner"
)

const (
	// DefaultFile holds the skips of a run without a connection profile.
	DefaultFile = "octane-skips.yaml"

	// extension follows the name of a connection profile.
	extension = ".skips.yaml"

	filePerm = 0o644
	indent   = 2

	header = "# Stories that a person decided not to run (ADR 0038). Each one counts as failed.\n" +
		"# \"octane skip\" and \"octane tui\" write this file.\n"
)

var (
	// ErrNoStory is returned for an entry that names no story.
	ErrNoStory = errors.New("an entry has no story")

	// ErrTwice is returned for a story with two entries.
	ErrTwice = errors.New("the story has two entries")
)

// Set holds the recorded skips by story id.
type Set map[string]runner.Skip

// file is the YAML document.
type file struct {
	Skips []entry `yaml:"skips"`
}

// entry is one recorded skip in the file.
type entry struct {
	Story  string    `yaml:"story"`
	Reason string    `yaml:"reason,omitempty"`
	By     string    `yaml:"by,omitempty"`
	At     time.Time `yaml:"at,omitempty"`
}

// PathFor returns the path of the skips for the connection profile at path, or
// [DefaultFile] when there is no profile.
func PathFor(profile string) string {
	if profile == "" {
		return DefaultFile
	}

	return strings.TrimSuffix(profile, filepath.Ext(profile)) + extension
}

// Load reads the skips at path. The error matches [fs.ErrNotExist] when there
// is no file.
func Load(path string) (Set, error) {
	text, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read skips: %w", err)
	}

	var read file

	decoder := yaml.NewDecoder(bytes.NewReader(text))
	decoder.KnownFields(true)

	err = decoder.Decode(&read)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read skips %s: %w", path, err)
	}

	set := make(Set, len(read.Skips))

	for _, one := range read.Skips {
		if one.Story == "" {
			return nil, fmt.Errorf("read skips %s: %w", path, ErrNoStory)
		}

		if _, ok := set[one.Story]; ok {
			return nil, fmt.Errorf("read skips %s: %s: %w", path, one.Story, ErrTwice)
		}

		set[one.Story] = runner.Skip{Reason: one.Reason, By: one.By, At: one.At}
	}

	return set, nil
}

// LoadOrEmpty is [Load], but a file that does not exist holds no skips.
func LoadOrEmpty(path string) (Set, error) {
	set, err := Load(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Set{}, nil
	}

	return set, err
}

// Save writes the skips to path, sorted by story. It replaces the file in one
// step, so a reader never sees a part of it.
func (s Set) Save(path string) error {
	written := file{Skips: make([]entry, 0, len(s))}
	for story, skip := range s {
		written.Skips = append(written.Skips, entry{
			Story: story, Reason: skip.Reason, By: skip.By, At: skip.At.UTC().Truncate(time.Second),
		})
	}

	slices.SortFunc(written.Skips, func(a, b entry) int { return cmp.Compare(a.Story, b.Story) })

	text := bytes.NewBufferString(header)
	encoder := yaml.NewEncoder(text)
	encoder.SetIndent(indent)

	err := encoder.Encode(written)
	if err != nil {
		return fmt.Errorf("write skips: %w", err)
	}

	err = replace(path, text.Bytes())
	if err != nil {
		return fmt.Errorf("write skips: %w", err)
	}

	return nil
}

// replace writes text to a new file and gives it the name path.
func replace(path string, text []byte) error {
	made, err := os.CreateTemp(filepath.Dir(path), ".octane-skips-*")
	if err != nil {
		return err //nolint:wrapcheck // Save wraps it
	}

	defer func() { _ = os.Remove(made.Name()) }() // fails once it has its name

	_, writeErr := made.Write(text)

	err = errors.Join(writeErr, made.Chmod(filePerm), made.Close())
	if err != nil {
		return err
	}

	return os.Rename(made.Name(), path) //nolint:wrapcheck // Save wraps it
}
