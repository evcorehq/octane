// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package report_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/report"
	"github.com/evcorehq/octane/pkg/report/internal/testutil"
	"github.com/evcorehq/octane/pkg/report/model"
)

// requireXmllintEnv makes the schema test fail, instead of skip, when xmllint is
// missing. make test-coverage and CI set it.
const requireXmllintEnv = "OCTANE_REQUIRE_XMLLINT"

// render returns rep in one format.
func render(t *testing.T, format report.Format, rep *model.Report) string {
	t.Helper()

	var out bytes.Buffer

	err := format.Write(&out, rep)
	if err != nil {
		t.Fatalf("%s: %v", format.Name, err)
	}

	return out.String()
}

// Every format keeps these rules. A new format is in the test as soon as it is in
// Formats.
func TestFormats(t *testing.T) {
	t.Parallel()

	for _, format := range report.Formats() {
		t.Run(format.Name, func(t *testing.T) {
			t.Parallel()

			got := render(t, format, testutil.Report())

			if got != render(t, format, testutil.Report()) {
				t.Error("the same run gives two different reports")
			}

			for _, secret := range testutil.Secrets {
				if strings.Contains(got, secret) {
					t.Errorf("the report holds the secret %q", secret)
				}
			}

			for _, want := range []string{"boot_accepted", "meter_values", "profile_set", "reservation_accepted", "2.0.1"} {
				if !strings.Contains(got, want) {
					t.Errorf("the report lacks %q", want)
				}
			}

			if render(t, format, testutil.Empty()) == "" {
				t.Error("a run without stories gives no report")
			}
		})
	}
}

// The XML reports follow the schemas of their readers, also for text that has a
// meaning in XML and for a run without stories.
func TestFormats_Schema(t *testing.T) {
	t.Parallel()

	_, err := exec.LookPath("xmllint")
	if err != nil {
		if os.Getenv(requireXmllintEnv) == "1" {
			t.Fatalf("xmllint is required (%s=1): %v", requireXmllintEnv, err)
		}

		t.Skipf("xmllint is not available, skipping: %v", err)
	}

	formats, err := report.Select([]string{"junit", "robot"})
	if err != nil {
		t.Fatal(err)
	}

	schemas := map[string]string{"junit.xml": "junit-10.xsd", "output.xml": "robot-output-5.xsd"}

	for name, rep := range map[string]*model.Report{"sample": testutil.Report(), "empty": testutil.Empty()} {
		dir := t.TempDir()

		err := report.WriteFiles(dir, rep, formats)
		if err != nil {
			t.Fatal(err)
		}

		for file, schema := range schemas {
			//nolint:gosec // the arguments are fixed paths of the test
			out, err := exec.CommandContext(t.Context(), "xmllint", "--nonet", "--noout",
				"--schema", filepath.Join("testdata", "schema", schema), filepath.Join(dir, file)).CombinedOutput()
			if err != nil {
				t.Errorf("%s of the %s run: %v\n%s", file, name, err, out)
			}
		}
	}
}

func TestSelect(t *testing.T) {
	t.Parallel()

	for names, want := range map[string]string{
		"":           "json",
		"junit":      "json junit",
		"robot,json": "json robot",
	} {
		formats, err := report.Select(strings.FieldsFunc(names, func(r rune) bool { return r == ',' }))
		if err != nil {
			t.Fatal(err)
		}

		got := make([]string, 0, len(formats))
		for _, format := range formats {
			got = append(got, format.Name)
		}

		if strings.Join(got, " ") != want {
			t.Errorf("Select(%q) = %v, want %s", names, got, want)
		}
	}

	all, err := report.Select([]string{"all"})
	if err != nil || len(all) != len(report.Formats()) {
		t.Errorf("Select(all) = %d formats, %v", len(all), err)
	}

	_, err = report.Select([]string{"pdf"})
	if !errors.Is(err, report.ErrFormat) {
		t.Errorf("Select(pdf) = %v, want ErrFormat", err)
	}
}

// A format that fails does not stop the others, and leaves no part of a file.
func TestWriteFiles_OneFormatFails(t *testing.T) {
	t.Parallel()

	errBroken := errors.New("broken")
	broken := report.Format{Name: "broken", File: "broken.txt", Write: func(out io.Writer, _ *model.Report) error {
		_, _ = io.WriteString(out, "half")

		return errBroken
	}}
	dir := filepath.Join(t.TempDir(), "run")

	err := report.WriteFiles(dir, testutil.Report(), append([]report.Format{broken}, report.Formats()...))
	if !errors.Is(err, errBroken) {
		t.Errorf("WriteFiles = %v, want the error of the format", err)
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != len(report.Formats()) {
		t.Errorf("got %d files, want one for each format that works", len(files))
	}
}

// Every format has the same number of stories for each outcome.
func TestFormats_Agree(t *testing.T) {
	t.Parallel()

	patterns := map[string]map[string]int{
		"json": {
			`"status": "passed"`: 3, `"failure": "(wire|skip)"`: 2, `"status": "failed",\s+"failure": "setup"`: 1,
			`"status": "skipped"`: 1,
		},
		"junit":    {`<testcase `: 7, `<failure `: 2, `<error `: 1, `<skipped `: 1},
		"robot":    {`<test `: 7, `<stat pass="3" fail="3" skip="1"[^>]*>All Tests<`: 1},
		"html":     {`"story passed"`: 3, `"story failed"`: 2, `"story error"`: 1, `"story skipped"`: 1},
		"markdown": {`\*\*3 of 7 stories passed .*Failed: 2\. Setup errors: 1\. Skipped: 1\.`: 1},
		"csv":      {`,passed,,`: 3, `,failed,(wire|skip),`: 2, `,failed,setup,`: 1, `,skipped,setup,`: 1},
	}

	for _, format := range report.Formats() {
		text := render(t, format, testutil.Report())

		if len(patterns[format.Name]) == 0 {
			t.Errorf("%s: the test does not know this format", format.Name)
		}

		for pattern, want := range patterns[format.Name] {
			if got := len(regexp.MustCompile(pattern).FindAllString(text, -1)); got != want {
				t.Errorf("%s: %s is %d times in the report, want %d", format.Name, pattern, got, want)
			}
		}
	}
}
