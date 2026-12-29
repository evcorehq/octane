// SPDX-License-Identifier: MIT

// Package html writes report.html, the report for people (ADR 0043). It is one
// file without scripts and without links to other files, so it opens from a disk,
// a mail or the artifacts of a CI job.
//
// The command octane run writes it with --report-format html. A program that
// has a [model.Report] calls [Write].
package html

import (
	_ "embed" // The template and the style are files.
	"fmt"
	"html/template"
	"io"
	"time"

	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/score"
)

// page is the template of the report.
//
//go:embed report.html.tmpl
var page string

// style is the style of the report. It is inside the page.
//
//go:embed report.css
var style string

// view is what the template reads.
type view struct {
	*model.Report

	Style template.CSS
}

// Write writes rep to out as one HTML page. The template escapes every text.
func Write(out io.Writer, rep *model.Report) error {
	parsed, err := template.New("report").Funcs(template.FuncMap{
		"time":    func(value time.Time) string { return value.UTC().Format(time.RFC3339) },
		"text":    func(raw []byte) string { return string(raw) },
		"percent": score.Percent,
	}).Parse(page)
	if err != nil {
		return fmt.Errorf("report: parse the HTML template: %w", err)
	}

	//nolint:gosec // the style is a file of this package
	err = parsed.Execute(out, view{Report: rep, Style: template.CSS(style)})
	if err != nil {
		return fmt.Errorf("report: write HTML: %w", err)
	}

	return nil
}
