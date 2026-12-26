// SPDX-License-Identifier: MIT

//go:build !functional && !integration

// Unit tests of the rules of the Robot Framework output.xml schema, version
// 5 (Robot Framework 7.x), that the emitter must keep (ADR 0024). The schema
// is doc/schema/result.xsd in the Robot Framework repository.
package robotxml

import (
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/report/model"
)

// Element and attribute names of the schema that the tests look for.
const (
	elemRobot  = "robot"
	elemStatus = "status"
	elemMsg    = "msg"
	elemKw     = "kw"
	elemStat   = "stat"
	attrStatus = "status"
	attrStart  = "start"
	attrTime   = "time"
	attrLevel  = "level"
)

// schemaStatuses is the StatusValue enumeration of the schema.
func schemaStatuses() []string {
	return []string{"PASS", "FAIL", "SKIP", "NOT RUN"}
}

// schemaLevels is the MessageLevel enumeration of the schema.
func schemaLevels() []string {
	return []string{"TRACE", "DEBUG", "INFO", "WARN", "ERROR", "FAIL", "SKIP"}
}

// schemaTime returns the fixed start of the report under test plus offset.
func schemaTime(offset time.Duration) time.Time {
	return time.Date(2024, time.January, 15, 10, 0, 0, 0, time.UTC).Add(offset)
}

// schemaReport returns a report with a passed story that has a trace, a
// failed story with two findings, a skipped story and a story with a status
// OCTANE does not know.
func schemaReport() *model.Report {
	return &model.Report{
		SchemaVersion: 1,
		OctaneVersion: "dev",
		Suite:         "Suite",
		RunID:         "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		StartedAt:     schemaTime(0),
		FinishedAt:    schemaTime(30 * time.Second),
		Stories: []model.StoryReport{
			{
				TestID:     "tc_boot",
				Scope:      "CP01",
				Tags:       []string{"wire-only"},
				Status:     "passed",
				StartedAt:  schemaTime(0),
				FinishedAt: schemaTime(1500 * time.Millisecond),
				Trace: &model.Trace{Frames: []model.Frame{
					{Raw: []byte(`[2,"a","Heartbeat",{}]`)},
					{Raw: []byte(`[3,"a",{}]`)},
				}},
			},
			{
				TestID:     "tc_heartbeat",
				Status:     "failed",
				StartedAt:  schemaTime(10 * time.Second),
				FinishedAt: schemaTime(20 * time.Second),
				Findings: []model.Finding{
					{Message: "interval: got 600, want 300", Severity: "error"},
					{Message: "response took 250ms", Severity: "warning"},
				},
			},
			{
				TestID:     "tc_skipped",
				Status:     "skipped",
				StartedAt:  schemaTime(20 * time.Second),
				FinishedAt: schemaTime(20 * time.Second),
			},
			{
				TestID:     "tc_unknown",
				Status:     "unknown",
				StartedAt:  schemaTime(20 * time.Second),
				FinishedAt: schemaTime(20 * time.Second),
			},
		},
	}
}

// schemaElement is one element of the marshaled document, with the name of
// its parent.
type schemaElement struct {
	name   string
	parent string
	attrs  map[string]string
}

// schemaElements marshals the document of schemaReport and returns its
// elements in document order.
func schemaElements(t *testing.T) []schemaElement {
	t.Helper()

	root := buildRobotXML(schemaReport())

	data, err := xml.Marshal(root)
	if err != nil {
		t.Fatalf("xml.Marshal: %v", err)
	}

	var (
		out   []schemaElement
		stack []string
	)

	dec := xml.NewDecoder(strings.NewReader(string(data)))

	for {
		tok, tokErr := dec.Token()
		if errors.Is(tokErr, io.EOF) {
			return out
		}

		if tokErr != nil {
			t.Fatalf("decoding the document: %v", tokErr)
		}

		switch elem := tok.(type) {
		case xml.StartElement:
			parent := ""
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}

			attrs := make(map[string]string, len(elem.Attr))
			for _, attr := range elem.Attr {
				attrs[attr.Name.Local] = attr.Value
			}

			out = append(out, schemaElement{name: elem.Name.Local, parent: parent, attrs: attrs})
			stack = append(stack, elem.Name.Local)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		default:
			// Text, comments and directives carry no schema rule here.
		}
	}
}

// requireRobotTime fails the test when value is not an xs:dateTime in the
// form the emitter writes.
func requireRobotTime(t *testing.T, where, value string) {
	t.Helper()

	_, err := time.Parse(robotTimeLayout, value)
	if err != nil {
		t.Errorf("%s = %q, want an ISO 8601 date and time: %v", where, value, err)
	}
}

// The Status type of the schema is simple content: text and attributes. A
// child element, such as the <msg> that rebot 7 refused, is not allowed.
func TestSchema_StatusHasNoChildElement(t *testing.T) {
	t.Parallel()

	statuses := 0

	for _, elem := range schemaElements(t) {
		if elem.parent == elemStatus {
			t.Errorf("<%s> is a child of <status>; the schema allows text only", elem.name)
		}

		if elem.name == elemStatus {
			statuses++
		}
	}

	// 1 suite, 4 tests, 2 frame keywords and 1 findings keyword.
	const wantStatuses = 8
	if statuses != wantStatuses {
		t.Errorf("got %d <status> elements, want %d", statuses, wantStatuses)
	}
}

// The Status type allows the attributes status (required, an enumeration),
// start (xs:dateTime) and elapsed (xs:float), and no other.
func TestSchema_StatusAttributes(t *testing.T) {
	t.Parallel()

	for _, elem := range schemaElements(t) {
		if elem.name != elemStatus {
			continue
		}

		for name := range elem.attrs {
			if name != attrStatus && name != attrStart && name != "elapsed" {
				t.Errorf("<status> has attribute %q; the schema does not allow it", name)
			}
		}

		if !slices.Contains(schemaStatuses(), elem.attrs[attrStatus]) {
			t.Errorf("<status status=%q> is not a status of the schema", elem.attrs[attrStatus])
		}

		requireRobotTime(t, "<status start>", elem.attrs[attrStart])

		elapsed, err := strconv.ParseFloat(elem.attrs["elapsed"], 64)
		if err != nil || elapsed < 0 {
			t.Errorf("<status elapsed=%q>, want a float of zero or more (%v)", elem.attrs["elapsed"], err)
		}
	}
}

// The Message type requires the attributes time (xs:dateTime) and level (an
// enumeration). OCTANE writes messages in keywords only.
func TestSchema_MessageAttributes(t *testing.T) {
	t.Parallel()

	var levels []string

	for _, elem := range schemaElements(t) {
		if elem.name != elemMsg {
			continue
		}

		if elem.parent != elemKw {
			t.Errorf("<msg> is a child of <%s>, want <kw>", elem.parent)
		}

		requireRobotTime(t, "<msg time>", elem.attrs[attrTime])

		if !slices.Contains(schemaLevels(), elem.attrs[attrLevel]) {
			t.Errorf("<msg level=%q> is not a level of the schema", elem.attrs[attrLevel])
		}

		levels = append(levels, elem.attrs[attrLevel])
	}

	// Two wire frames, then an error finding and a warning finding.
	want := []string{"INFO", "INFO", "ERROR", "WARN"}
	if !slices.Equal(levels, want) {
		t.Errorf("message levels = %v, want %v", levels, want)
	}
}

// The Robot type: generated is an xs:dateTime and schemaversion is the
// version of the schema, 5.
func TestSchema_RootAttributes(t *testing.T) {
	t.Parallel()

	elems := schemaElements(t)
	if len(elems) == 0 || elems[0].name != elemRobot {
		t.Fatalf("the first element is not <robot>: %+v", elems)
	}

	root := elems[0].attrs

	requireRobotTime(t, "<robot generated>", root["generated"])

	if root["schemaversion"] != "5" {
		t.Errorf("schemaversion = %q, want 5", root["schemaversion"])
	}

	if root["rpa"] != "false" {
		t.Errorf("rpa = %q, want false", root["rpa"])
	}

	if want := generatorName + schemaReport().OctaneVersion; root["generator"] != want {
		t.Errorf("generator = %q, want %q", root["generator"], want)
	}
}

// The Statistics type requires the children total, tag and suite. The counts
// follow rebot: a test that neither passed nor was skipped counts as failed.
func TestSchema_Statistics(t *testing.T) {
	t.Parallel()

	var (
		children []string
		stats    []schemaElement
	)

	for _, elem := range schemaElements(t) {
		if elem.parent == "statistics" {
			children = append(children, elem.name)
		}

		if elem.name == elemStat {
			stats = append(stats, elem)
		}
	}

	if want := []string{"total", "tag", "suite"}; !slices.Equal(children, want) {
		t.Errorf("children of <statistics> = %v, want %v", children, want)
	}

	// The total, the one tag of the passed story, and the suite.
	want := []struct{ parent, counts, id, name string }{
		{"total", "1/2/1", "", ""},
		{"tag", "1/0/0", "", ""},
		{"suite", "1/2/1", suiteID, "Suite"},
	}
	if len(stats) != len(want) {
		t.Fatalf("got %d <stat> elements, want %d", len(stats), len(want))
	}

	for index, stat := range stats {
		counts := stat.attrs["pass"] + "/" + stat.attrs["fail"] + "/" + stat.attrs["skip"]
		if stat.parent != want[index].parent || counts != want[index].counts ||
			stat.attrs["id"] != want[index].id || stat.attrs["name"] != want[index].name {
			t.Errorf("<%s><stat> = %v, want %+v", stat.parent, stat.attrs, want[index])
		}
	}
}

// The text of a test <status> is the finding messages, one per line, and the
// findings keyword has the status of its test.
func TestBuildTest_Findings(t *testing.T) {
	t.Parallel()

	failed := buildTest(2, schemaReport().Stories[1])

	if want := "interval: got 600, want 300\nresponse took 250ms"; failed.Status.Text != want {
		t.Errorf("status text = %q, want %q", failed.Status.Text, want)
	}

	if failed.ID != "s1-t2" || failed.Name != "tc_heartbeat" {
		t.Errorf("id and name = %q, %q", failed.ID, failed.Name)
	}

	if len(failed.Keywords) != 1 {
		t.Fatalf("got %d keywords, want the findings keyword only", len(failed.Keywords))
	}

	findings := failed.Keywords[0]
	if findings.Name != findingsKeywordName || findings.Owner != keywordOwner {
		t.Errorf("keyword name and owner = %q, %q", findings.Name, findings.Owner)
	}

	if findings.Status.Status != robotStatusFail {
		t.Errorf("findings keyword status = %q, want %q", findings.Status.Status, robotStatusFail)
	}

	if want := "2024-01-15T10:00:20.000000"; findings.Messages[0].Time != want {
		t.Errorf("finding time = %q, want the story's finish time %q", findings.Messages[0].Time, want)
	}
}

// A story without findings has no findings keyword and no status text.
func TestBuildTest_NoFindings(t *testing.T) {
	t.Parallel()

	passed := buildTest(1, schemaReport().Stories[0])

	if passed.Status.Text != "" {
		t.Errorf("status text = %q, want none", passed.Status.Text)
	}

	if passed.Name != "tc_boot (CP01)" {
		t.Errorf("name = %q, want the scope in parentheses", passed.Name)
	}

	const wantFrames = 2
	if len(passed.Keywords) != wantFrames {
		t.Fatalf("got %d keywords, want %d wire frames", len(passed.Keywords), wantFrames)
	}

	for _, kw := range passed.Keywords {
		if kw.Name != traceKeywordName || kw.Status.Status != robotStatusPass {
			t.Errorf("keyword %q with status %q, want a passed wire frame", kw.Name, kw.Status.Status)
		}
	}

	if got := passed.Keywords[1].Messages[0].Text; got != `[3,"a",{}]` {
		t.Errorf("second frame = %q", got)
	}

	if passed.Status.Elapsed != "1.500000" {
		t.Errorf("elapsed = %q, want 1.500000", passed.Status.Elapsed)
	}
}

func TestStatusString(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"passed":   "PASS",
		"failed":   "FAIL",
		"skipped":  "SKIP",
		"unknown":  "NOT RUN",
		"bypassed": "NOT RUN",
		"":         "NOT RUN",
	}

	for status, want := range cases {
		if got := statusString(status); got != want {
			t.Errorf("statusString(%q) = %q, want %q", status, got, want)
		}
	}
}

func TestSuiteStatus(t *testing.T) {
	t.Parallel()

	if got := suiteStatus(schemaReport().Stories); got != robotStatusFail {
		t.Errorf("suite with a failed story = %q, want FAIL", got)
	}

	if got := suiteStatus(schemaReport().Stories[:1]); got != robotStatusPass {
		t.Errorf("suite with passed stories only = %q, want PASS", got)
	}

	// Robot Framework gives the same status to a suite without a test that ran.
	skipped := []model.StoryReport{{Status: model.StatusSkipped}}
	if got := suiteStatus(skipped); got != robotStatusSkip {
		t.Errorf("suite with skipped stories only = %q, want SKIP", got)
	}

	if got := suiteStatus(nil); got != robotStatusSkip {
		t.Errorf("empty suite = %q, want SKIP", got)
	}
}

func TestRobotTime_IsUTCWithMicroseconds(t *testing.T) {
	t.Parallel()

	east := time.FixedZone("east", 2*60*60)
	local := time.Date(2026, time.April, 26, 10, 0, 1, 123456789, east)

	if got, want := robotTime(local), "2026-04-26T08:00:01.123456"; got != want {
		t.Errorf("robotTime = %q, want %q", got, want)
	}
}

func TestRobotElapsed(t *testing.T) {
	t.Parallel()

	start := schemaTime(0)

	cases := []struct {
		name string
		end  time.Time
		want string
	}{
		{name: "zero", end: start, want: "0.000000"},
		{name: "microsecond", end: start.Add(time.Microsecond), want: "0.000001"},
		{name: "seconds", end: start.Add(90*time.Second + 250*time.Millisecond), want: "90.250000"},
		{name: "end before start", end: start.Add(-time.Second), want: "0.000000"},
	}

	for _, tc := range cases {
		if got := robotElapsed(model.StoryReport{StartedAt: start, FinishedAt: tc.end}.Duration()); got != tc.want {
			t.Errorf("%s: robotElapsed = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestBuildRobotXML_Suite(t *testing.T) {
	t.Parallel()

	rep := schemaReport()
	rep.OctaneVersion = "1.2.3"
	root := buildRobotXML(rep)

	if root.Generator != "octane/1.2.3" {
		t.Errorf("generator = %q, want the version of the report", root.Generator)
	}

	if root.Suite.Name != "Suite" || root.Stats.Suite.Stat.Name != "Suite" {
		t.Errorf("suite name = %q, statistics name = %q", root.Suite.Name, root.Stats.Suite.Stat.Name)
	}

	if root.Suite.Status.Elapsed != "30.000000" || root.Suite.Status.Status != robotStatusFail {
		t.Errorf("suite status = %+v", root.Suite.Status)
	}
}
