// SPDX-License-Identifier: MIT

// Package report writes the reports of a run (ADR 0043). Each format has its own
// package with one function, and each function reads the same [model.Report], so
// all files of a run agree. A new format is one package and one line in [Formats].
package report

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	reportcsv "github.com/evcorehq/octane/pkg/report/csv"
	"github.com/evcorehq/octane/pkg/report/html"
	reportjson "github.com/evcorehq/octane/pkg/report/json"
	"github.com/evcorehq/octane/pkg/report/junit"
	"github.com/evcorehq/octane/pkg/report/markdown"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/report/robotxml"
)

// The permissions of the report directory and of its files. A trace is for the
// person who ran the stories.
const (
	dirPerm  = 0o700
	filePerm = 0o600
)

// allFormats is the name that stands for every format.
const allFormats = "all"

// ErrFormat is returned for a format that OCTANE does not know.
var ErrFormat = errors.New("unknown report format")

// Format is a kind of report.
type Format struct {
	// Name is how a person selects the format, and File the name of its file.
	Name, File string

	// Write writes a report to out.
	Write func(out io.Writer, rep *model.Report) error
}

// native is the report that the other commands of OCTANE read. Every run has it.
var native = Format{Name: "json", File: "octane.json", Write: reportjson.Write}

// Formats returns every format, octane.json first.
func Formats() []Format {
	return []Format{
		native,
		{Name: "junit", File: "junit.xml", Write: junit.Write},
		{Name: "robot", File: "output.xml", Write: robotxml.Write},
		{Name: "html", File: "report.html", Write: html.Write},
		{Name: "markdown", File: "report.md", Write: markdown.Write},
		{Name: "csv", File: "report.csv", Write: reportcsv.Write},
	}
}

// DefaultFormats returns the names of the formats that a run writes when nobody
// selects any.
func DefaultFormats() []string {
	return []string{"json", "junit", "robot"}
}

// Select returns the formats with these names. The name "all" stands for every
// format. The result always has octane.json, because the other commands of OCTANE
// read it.
func Select(names []string) ([]Format, error) {
	formats := Formats()
	known := make([]string, len(formats))

	for index, format := range formats {
		known[index] = format.Name
	}

	for _, name := range names {
		if name != allFormats && !slices.Contains(known, name) {
			return nil, fmt.Errorf("%w: %q, want %s or %s", ErrFormat, name, strings.Join(known, ", "), allFormats)
		}
	}

	return slices.DeleteFunc(formats, func(format Format) bool {
		return format.Name != native.Name && !slices.Contains(names, format.Name) && !slices.Contains(names, allFormats)
	}), nil
}

// WriteFiles writes rep to dir, one file for each format. It makes the directory
// when there is none. A format that fails does not stop the others, and leaves no
// part of a file.
func WriteFiles(dir string, rep *model.Report, formats []Format) error {
	err := os.MkdirAll(dir, dirPerm)
	if err != nil {
		return fmt.Errorf("report: create directory: %w", err)
	}

	var failed []error

	for _, format := range formats {
		err := writeFile(filepath.Join(dir, format.File), rep, format)
		if err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", format.File, err))
		}
	}

	return errors.Join(failed...)
}

// writeFile writes rep to the file at path.
func writeFile(path string, rep *model.Report, format Format) error {
	var text bytes.Buffer

	err := format.Write(&text, rep)
	if err != nil {
		return err
	}

	return os.WriteFile(path, text.Bytes(), filePerm)
}
