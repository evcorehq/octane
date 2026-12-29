// SPDX-License-Identifier: MIT

// Package robotxml implements the Robot Framework output.xml emitter for
// OCTANE run reports.
//
// Tools that read the results of Robot Framework, such as rebot and the CI
// plugins for it, can read this file. Each story is a test. The messages of the
// story, and its findings, are the keywords of that test.
package robotxml

import (
	"encoding/xml"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/score"
)

// generatorName starts the generator attribute of the <robot> element. The
// version of OCTANE follows.
const generatorName = "octane/"

// suiteID is the fixed ID for the outer <suite> element.
const suiteID = "s1"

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
	Meta   []xmlMeta `xml:"meta"`
	Status xmlStatus `xml:"status"`
}

// xmlMeta is a <meta> element: one fact about the run.
type xmlMeta struct {
	Name string `xml:"name,attr"`
	Text string `xml:",chardata"`
}

// xmlTest is a single <test> element representing one story execution.
type xmlTest struct {
	ID       string    `xml:"id,attr"`
	Name     string    `xml:"name,attr"`
	Keywords []xmlKw   `xml:"kw,omitempty"`
	Doc      string    `xml:"doc,omitempty"`
	Tags     []string  `xml:"tag"`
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
// children.
type xmlStatistics struct {
	Total xmlStatGroup `xml:"total"`
	Tag   xmlTagStats  `xml:"tag"`
	Suite xmlStatGroup `xml:"suite"`
}

// xmlStatGroup is the <total> or the <suite> element of <statistics>, with
// its one <stat> child.
type xmlStatGroup struct {
	Stat xmlStat `xml:"stat"`
}

// xmlTagStats is the <tag> element of <statistics>, with one <stat> child for each
// tag.
type xmlTagStats struct {
	Stats []xmlStat `xml:"stat"`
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

// Write writes rep to out as a Robot Framework 7.x output.xml (schema version 5,
// ADR 0024).
func Write(out io.Writer, rep *model.Report) error {
	data, err := xml.MarshalIndent(buildRobotXML(rep), "", "  ")
	if err != nil {
		return fmt.Errorf("report: marshal XML: %w", err)
	}

	_, err = io.WriteString(out, xml.Header+string(data)+"\n")
	if err != nil {
		return fmt.Errorf("report: write XML: %w", err)
	}

	return nil
}

// buildRobotXML constructs the xmlRobot document from a model.Report.
func buildRobotXML(rep *model.Report) xmlRobot {
	tests := buildTests(rep.Stories)

	suite := xmlSuite{
		ID:    suiteID,
		Name:  rep.Suite,
		Tests: tests,
		Meta:  buildMeta(rep),
		Status: xmlStatus{
			Status:  suiteStatus(rep.Stories),
			Start:   robotTime(rep.StartedAt),
			Elapsed: robotElapsed(rep.Duration()),
		},
	}

	return xmlRobot{
		XMLName:       xml.Name{},
		Generator:     generatorName + rep.OctaneVersion,
		Generated:     robotTime(rep.StartedAt),
		RPA:           false,
		SchemaVersion: schemaVersion,
		Suite:         suite,
		Stats:         buildStatistics(rep.Suite, tests),
		Errors:        xmlEmpty{},
	}
}

// buildStatistics counts the tests per Robot Framework status, as rebot does:
// a test that neither passed nor was skipped counts as failed.
func buildStatistics(suiteName string, tests []xmlTest) xmlStatistics {
	total := xmlStat{Text: totalStatName}
	tags := map[string]*xmlStat{}

	for _, test := range tests {
		total.count(test.Status.Status)

		for _, tag := range test.Tags {
			if tags[tag] == nil {
				tags[tag] = &xmlStat{Text: tag}
			}

			tags[tag].count(test.Status.Status)
		}
	}

	var perTag xmlTagStats
	for _, tag := range slices.Sorted(maps.Keys(tags)) {
		perTag.Stats = append(perTag.Stats, *tags[tag])
	}

	perSuite := total
	perSuite.ID = suiteID
	perSuite.Name = suiteName
	perSuite.Text = suiteName

	return xmlStatistics{
		Total: xmlStatGroup{Stat: total},
		Tag:   perTag,
		Suite: xmlStatGroup{Stat: perSuite},
	}
}

// count adds a test with a Robot Framework status.
func (s *xmlStat) count(status string) {
	switch status {
	case robotStatusPass:
		s.Pass++
	case robotStatusSkip:
		s.Skip++
	default:
		s.Fail++
	}
}

// metaFacts is the number of facts that every run has.
const metaFacts = 10

// buildMeta returns the facts about the run that Robot Framework has no element
// for.
func buildMeta(rep *model.Report) []xmlMeta {
	meta := make([]xmlMeta, 0, metaFacts+len(rep.Scores))
	meta = append(meta, []xmlMeta{
		{Name: "OCTANE version", Text: rep.OctaneVersion},
		{Name: "Report schema version", Text: strconv.Itoa(rep.SchemaVersion)},
		{Name: "Run", Text: rep.RunID},
		{Name: "OCPP versions", Text: strings.Join(rep.OCPPVersions, ", ")},
		{Name: "CSMS", Text: rep.Target},
		{Name: "Shard", Text: rep.Shard},
		{Name: "Pass rate", Text: fmt.Sprintf("%.1f %%", rep.Summary.PassRate)},
		{Name: "Setup errors", Text: strconv.Itoa(rep.Summary.Errors)},
		{Name: "Cache hits", Text: strconv.Itoa(rep.Summary.CacheHits)},
		{Name: "Cache misses", Text: strconv.Itoa(rep.Summary.CacheMisses)},
	}...)

	if len(rep.Scores) > 0 {
		meta = append(meta, xmlMeta{
			Name: "OCTANE score",
			Text: fmt.Sprintf("%d of 1000, grade %s", rep.Score, rep.Grade),
		})
	}

	for _, one := range rep.Scores {
		meta = append(meta, xmlMeta{
			Name: "Score for OCPP " + one.OCPPVersion,
			Text: fmt.Sprintf("%s, complete areas %d of %d, stories passed %d of %d",
				score.Percent(one.Score), one.AreasPassed, len(one.Areas), one.StoriesPassed, one.Stories),
		})
	}

	return slices.DeleteFunc(meta, func(one xmlMeta) bool { return one.Text == "" })
}

// buildDoc returns the documentation of a test: the facts about the story that
// Robot Framework has no element for, one paragraph each.
func buildDoc(story model.StoryReport) string {
	var facts []string

	for _, fact := range []struct{ name, value string }{
		{"", story.Name},
		{"OCPP version: ", story.OCPPVersion},
		{"Category: ", story.Category},
		{"Spec-Ref: ", story.SpecRef},
		{"Failure: ", story.Failure},
		{"Cache: ", story.CacheStatus},
		{"Cause: ", strings.Join(story.CauseChain, ", ")},
	} {
		if fact.value != "" {
			facts = append(facts, fact.name+fact.value)
		}
	}

	return strings.Join(facts, "\n\n")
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
	if len(story.Findings) > 0 {
		kws = append(kws, buildFindingsKeyword(story, status))
	}

	return xmlTest{
		ID:       fmt.Sprintf("%s-t%d", suiteID, idx),
		Name:     story.Label(),
		Keywords: kws,
		Doc:      buildDoc(story),
		Tags:     story.Tags,
		Status: xmlStatus{
			Status:  status,
			Start:   robotTime(story.StartedAt),
			Elapsed: robotElapsed(story.Duration()),
			Text:    findingsText(story.Findings),
		},
	}
}

// findingsText joins the finding messages, one per line, for the text of a
// test <status>. It is empty when the story has no findings.
func findingsText(findings []model.Finding) string {
	texts := make([]string, 0, len(findings))

	for _, finding := range findings {
		texts = append(texts, finding.Message)
	}

	return strings.Join(texts, findingSeparator)
}

// buildFindingsKeyword puts the findings of a story in one <kw> element, one
// <msg> per finding, stamped with the time the story finished. The keyword
// has the status of its test.
func buildFindingsKeyword(story model.StoryReport, status string) xmlKw {
	at := robotTime(story.FinishedAt)

	return xmlKw{
		Name:     findingsKeywordName,
		Owner:    keywordOwner,
		Messages: buildMessages(story.Findings, at),
		Status: xmlStatus{
			Status:  status,
			Start:   at,
			Elapsed: robotElapsed(0),
		},
	}
}

// buildMessages converts story findings to <msg> elements with the given
// time. Findings with severity "error" become ERROR-level; all others become
// WARN-level.
func buildMessages(findings []model.Finding, at string) []xmlMsg {
	out := make([]xmlMsg, 0, len(findings))

	for _, finding := range findings {
		level := levelWarn
		if finding.Severity == model.SeverityError {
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
	if story.Trace == nil || len(story.Trace.Frames) == 0 {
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
				Elapsed: robotElapsed(0),
			},
		}
	}

	return out
}
