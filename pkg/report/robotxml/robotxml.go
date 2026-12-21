// SPDX-License-Identifier: MIT

// Package robotxml implements the Robot Framework output.xml emitter for
// OCTANE run reports.
//
// Task: T-007-30.
package robotxml

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/evcorehq/octane/pkg/report"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// outputFileName is the name of the Robot XML file written into the output
// directory.
const outputFileName = "output.xml"

// xmlHeader is written verbatim before the marshaled XML body.
const xmlHeader = `<?xml version="1.0" encoding="UTF-8"?>` + "\n"

// octaneGenerator is the generator string embedded in the <robot> element.
const octaneGenerator = "octane/0.1.0"

// defaultSuiteName is used when RobotXMLOptions.SuiteName is empty.
const defaultSuiteName = "OCTANE Conformance"

// suiteID is the fixed ID for the outer <suite> element.
const suiteID = "s1"

// dirMode is the permission bits for the report output directory.
const dirMode = 0o700

// fileMode is the permission bits for the report output file.
const fileMode = 0o600

// emptySource is the empty string used for XML Source attributes.
const emptySource = ""

// emptyLen is the sentinel zero used in len() == 0 guards and make() calls.
const emptyLen = 0

// severityMajor is the severity threshold at which a finding is mapped to an
// ERROR-level message. Findings with severity "error" meet this threshold;
// "warning" and "info" become WARN-level messages.
const severityMajor = "error"

// schemaVersion is the version of the Robot Framework output.xml schema that
// the emitter follows: 5, the schema of Robot Framework 7.x (ADR 0024).
const schemaVersion = 5

// keywordOwner is the owner attribute of every <kw> element that OCTANE
// writes. Robot Framework uses it for the library that owns a keyword.
const keywordOwner = "octane"

// traceKeywordName is the name of the <kw> element that holds one wire frame.
const traceKeywordName = "trace.frame"

// findingsKeywordName is the name of the <kw> element that holds the
// findings of a story, one <msg> each.
const findingsKeywordName = "findings"

// totalStatName is the text of the <stat> element with the totals of the
// run. Robot Framework writes the same text.
const totalStatName = "All Tests"

// Message levels of the Robot Framework schema that the emitter uses.
const (
	levelInfo  = "INFO"
	levelWarn  = "WARN"
	levelError = "ERROR"
)

// findingSeparator joins the finding messages in the text of a test <status>.
const findingSeparator = "\n"

// ---------------------------------------------------------------------------
// XML struct types
// ---------------------------------------------------------------------------

// xmlRobot is the root <robot> element.
type xmlRobot struct {
	XMLName       xml.Name      `xml:"robot"`
	Generator     string        `xml:"generator,attr"`
	Generated     string        `xml:"generated,attr"`
	RPA           bool          `xml:"rpa,attr"`
	SchemaVersion int           `xml:"schemaversion,attr"`
	Suite         xmlSuite      `xml:"suite"`
	Stats         xmlStatistics `xml:"statistics"`
	Errors        xmlEmpty      `xml:"errors"`
}

// xmlEmpty represents an empty XML element with no attributes or children.
type xmlEmpty struct{}

// xmlSuite is the <suite> element wrapping all test cases.
type xmlSuite struct {
	ID     string    `xml:"id,attr"`
	Name   string    `xml:"name,attr"`
	Tests  []xmlTest `xml:"test"`
	Status xmlStatus `xml:"status"`
}

// xmlTest is a single <test> element representing one story execution.
type xmlTest struct {
	ID       string    `xml:"id,attr"`
	Name     string    `xml:"name,attr"`
	Keywords []xmlKw   `xml:"kw,omitempty"`
	Status   xmlStatus `xml:"status"`
}

// xmlKw is a <kw> element: one wire frame, or the findings of a story. Its
// messages come before its status, the order Robot Framework writes.
type xmlKw struct {
	Name     string    `xml:"name,attr"`
	Owner    string    `xml:"owner,attr"`
	Messages []xmlMsg  `xml:"msg"`
	Status   xmlStatus `xml:"status"`
}

// xmlStatus is the <status> element of a suite, a test or a keyword. The
// schema allows it attributes and text only, never child elements. Text is
// the failure message that Robot Framework tools show beside the status.
type xmlStatus struct {
	Status  string `xml:"status,attr"`
	Start   string `xml:"start,attr"`
	Elapsed string `xml:"elapsed,attr"`
	Text    string `xml:",chardata"`
}

// xmlMsg is a <msg> element inside a <kw>. The schema requires both
// attributes.
type xmlMsg struct {
	Time  string `xml:"time,attr"`
	Level string `xml:"level,attr"`
	Text  string `xml:",chardata"`
}

// xmlStatistics is the <statistics> element. The schema requires its three
// children; OCTANE has no tags, so <tag> is empty.
type xmlStatistics struct {
	Total xmlStatGroup `xml:"total"`
	Tag   xmlEmpty     `xml:"tag"`
	Suite xmlStatGroup `xml:"suite"`
}

// xmlStatGroup is the <total> or the <suite> element of <statistics>, with
// its one <stat> child.
type xmlStatGroup struct {
	Stat xmlStat `xml:"stat"`
}

// xmlStat is a <stat> element: the number of tests per status. ID and Name
// are set for the suite statistics only.
type xmlStat struct {
	Pass int    `xml:"pass,attr"`
	Fail int    `xml:"fail,attr"`
	Skip int    `xml:"skip,attr"`
	ID   string `xml:"id,attr,omitempty"`
	Name string `xml:"name,attr,omitempty"`
	Text string `xml:",chardata"`
}

// ---------------------------------------------------------------------------
// Public entry point
// ---------------------------------------------------------------------------

// WriteRobotXML projects result into a [model.Report], builds a Robot
// Framework 7.x output.xml structure (schema version 5, ADR 0024), and
// writes it to dir/output.xml.
// The directory is created with os.MkdirAll when it does not already exist.
func WriteRobotXML(
	result *runner.RunResult,
	dir string,
	opts report.RobotXMLOptions,
) error {
	rep := model.FromRunner(result, emptySource)

	root := buildRobotXML(rep, opts)

	data, err := xml.MarshalIndent(root, emptySource, "  ")
	if err != nil {
		return fmt.Errorf("report: marshal XML: %w", err)
	}

	err = os.MkdirAll(dir, dirMode)
	if err != nil {
		return fmt.Errorf("report: create output dir: %w", err)
	}

	outPath := filepath.Join(dir, outputFileName)

	payload := make([]byte, emptyLen, len(xmlHeader)+len(data)+1)
	payload = append(payload, xmlHeader...)
	payload = append(payload, data...)
	payload = append(payload, '\n')

	err = os.WriteFile(outPath, payload, fileMode)
	if err != nil {
		return fmt.Errorf("report: write output file: %w", err)
	}

	return nil
}

// ---------------------------------------------------------------------------
// Build helpers
// ---------------------------------------------------------------------------

// buildRobotXML constructs the xmlRobot document from a model.Report.
func buildRobotXML(rep *model.Report, opts report.RobotXMLOptions) xmlRobot {
	suiteName := opts.SuiteName
	if suiteName == emptySource {
		suiteName = defaultSuiteName
	}

	tests := buildTests(rep.Stories)

	suite := xmlSuite{
		ID:    suiteID,
		Name:  suiteName,
		Tests: tests,
		Status: xmlStatus{
			Status:  suiteStatus(rep.Stories),
			Start:   robotTime(rep.StartedAt),
			Elapsed: robotElapsed(rep.StartedAt, rep.FinishedAt),
			Text:    emptySource,
		},
	}

	return xmlRobot{
		XMLName:       xml.Name{Space: emptySource, Local: emptySource},
		Generator:     octaneGenerator,
		Generated:     robotTime(rep.StartedAt),
		RPA:           false,
		SchemaVersion: schemaVersion,
		Suite:         suite,
		Stats:         buildStatistics(suiteName, tests),
		Errors:        xmlEmpty{},
	}
}

// buildStatistics counts the tests per Robot Framework status, as rebot does:
// a test that neither passed nor was skipped counts as failed.
func buildStatistics(suiteName string, tests []xmlTest) xmlStatistics {
	total := xmlStat{
		Pass: emptyLen,
		Fail: emptyLen,
		Skip: emptyLen,
		ID:   emptySource,
		Name: emptySource,
		Text: totalStatName,
	}

	for _, test := range tests {
		switch test.Status.Status {
		case robotStatusPass:
			total.Pass++
		case robotStatusSkip:
			total.Skip++
		default:
			total.Fail++
		}
	}

	perSuite := total
	perSuite.ID = suiteID
	perSuite.Name = suiteName
	perSuite.Text = suiteName

	return xmlStatistics{
		Total: xmlStatGroup{Stat: total},
		Tag:   xmlEmpty{},
		Suite: xmlStatGroup{Stat: perSuite},
	}
}

// buildTests converts a slice of model.StoryReport to a slice of xmlTest.
func buildTests(stories []model.StoryReport) []xmlTest {
	out := make([]xmlTest, len(stories))

	for idx, story := range stories {
		out[idx] = buildTest(idx+1, story)
	}

	return out
}

// buildTest converts a single model.StoryReport to an xmlTest element.
// The test ID is "s1-tN" where N is the one-based index. The wire frames
// come first, then the findings; the text of <status> is the finding
// messages, one per line.
func buildTest(idx int, story model.StoryReport) xmlTest {
	status := statusString(story.Status)

	kws := buildKeywords(story)
	if findings, ok := buildFindingsKeyword(story, status); ok {
		kws = append(kws, findings)
	}

	return xmlTest{
		ID:       fmt.Sprintf("%s-t%d", suiteID, idx),
		Name:     testName(story),
		Keywords: kws,
		Status: xmlStatus{
			Status:  status,
			Start:   robotTime(story.StartedAt),
			Elapsed: robotElapsed(story.StartedAt, story.FinishedAt),
			Text:    findingsText(story.Findings),
		},
	}
}

// testName formats the test display name. When ScopeKey is non-empty the
// format is "<test_id> (<scope_key>)", otherwise just "<test_id>".
func testName(story model.StoryReport) string {
	if story.ScopeKey == emptySource {
		return story.TestID
	}

	return fmt.Sprintf("%s (%s)", story.TestID, story.ScopeKey)
}

// findingsText joins the finding messages, one per line, for the text of a
// test <status>. It is empty when the story has no findings.
func findingsText(findings []model.Finding) string {
	texts := make([]string, emptyLen, len(findings))

	for _, finding := range findings {
		texts = append(texts, finding.Message)
	}

	return strings.Join(texts, findingSeparator)
}

// buildFindingsKeyword puts the findings of a story in one <kw> element, one
// <msg> per finding, stamped with the time the story finished. The keyword
// has the status of its test. The second result is false when the story has
// no findings: no keyword is written then.
func buildFindingsKeyword(story model.StoryReport, status string) (xmlKw, bool) {
	if len(story.Findings) == emptyLen {
		return xmlKw{
			Name:     emptySource,
			Owner:    emptySource,
			Messages: nil,
			Status: xmlStatus{
				Status:  emptySource,
				Start:   emptySource,
				Elapsed: emptySource,
				Text:    emptySource,
			},
		}, false
	}

	at := robotTime(story.FinishedAt)

	return xmlKw{
		Name:     findingsKeywordName,
		Owner:    keywordOwner,
		Messages: buildMessages(story.Findings, at),
		Status: xmlStatus{
			Status:  status,
			Start:   at,
			Elapsed: robotElapsed(story.FinishedAt, story.FinishedAt),
			Text:    emptySource,
		},
	}, true
}

// buildMessages converts story findings to <msg> elements with the given
// time. Findings with severity "error" become ERROR-level; all others become
// WARN-level.
func buildMessages(findings []model.Finding, at string) []xmlMsg {
	out := make([]xmlMsg, emptyLen, len(findings))

	for _, finding := range findings {
		level := levelWarn
		if finding.Severity == severityMajor {
			level = levelError
		}

		out = append(out, xmlMsg{
			Time:  at,
			Level: level,
			Text:  finding.Message,
		})
	}

	return out
}

// buildKeywords converts trace frames to <kw> elements. Each frame becomes a
// keyword named "trace.frame" with one INFO message containing the raw JSON.
// Returns nil when no trace is present.
func buildKeywords(story model.StoryReport) []xmlKw {
	if story.Trace == nil || len(story.Trace.Frames) == emptyLen {
		return nil
	}

	out := make([]xmlKw, len(story.Trace.Frames))
	frameTime := robotTime(story.StartedAt)

	for idx, frame := range story.Trace.Frames {
		out[idx] = xmlKw{
			Name:  traceKeywordName,
			Owner: keywordOwner,
			Messages: []xmlMsg{{
				Time:  frameTime,
				Level: levelInfo,
				Text:  string(frame.Raw),
			}},
			Status: xmlStatus{
				Status:  robotStatusPass,
				Start:   frameTime,
				Elapsed: robotElapsed(story.StartedAt, story.StartedAt),
				Text:    emptySource,
			},
		}
	}

	return out
}
