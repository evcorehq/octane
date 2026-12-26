// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package report_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/report"
	"github.com/evcorehq/octane/pkg/report/internal/testutil"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// FuzzFormats puts any text of a CSMS in the message of a finding, and any bytes in
// the trace. Each report stays a file that its readers can read.
func FuzzFormats(f *testing.F) {
	for _, seed := range []string{
		"", "<script>alert(1)</script>", "]]>", "\x00\x1b[31m\xff\uFFFE", "=1+1", "a\r\nb,\"c\"", "```\n# title", "{{.}}",
	} {
		f.Add(seed, []byte(`[2,"1","Heartbeat",{}]`))
	}

	f.Add("", []byte(`not JSON`))
	f.Add("", []byte(``))
	f.Add("", []byte(`[3,"1",{"cost":1e400,"a":"</script>\u2028"}]`))

	f.Fuzz(func(t *testing.T, message string, frame []byte) {
		result := testutil.Result()
		result.Stories[0].Status = runner.StatusFailed
		result.Stories[0].Findings = []runner.Finding{{Message: message, Severity: model.SeverityError}}
		result.Stories[0].Trace = &runner.Trace{Frames: [][]byte{frame}}

		rep := model.FromRunner(result, testutil.Options())

		for _, format := range report.Formats() {
			var out bytes.Buffer
			if err := format.Write(&out, rep); err != nil {
				t.Fatalf("%s: %v", format.Name, err)
			}

			if err := check(format.Name, out.Bytes()); err != nil {
				t.Fatalf("%s: %v\n%s", format.Name, err, out.Bytes())
			}
		}
	})
}

var errMarkup = errors.New("the text of the CSMS is markup")

// check reads a report as the tools of its format do.
func check(format string, text []byte) error {
	switch format {
	case "json":
		return json.Unmarshal(text, &struct{}{})
	case "junit", "robot":
		return readXML(text)
	case "csv":
		_, err := csv.NewReader(bytes.NewReader(text)).ReadAll()

		return err
	case "html":
		if strings.Contains(string(text), "<script>alert") {
			return errMarkup
		}
	default:
		// Any text is Markdown.
	}

	return nil
}

func readXML(text []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(text))

	for {
		if _, err := decoder.Token(); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
	}
}
