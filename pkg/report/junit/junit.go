// SPDX-License-Identifier: MIT

// Package junit writes junit.xml, the report that CI systems read (ADR 0043).
//
// The file has one <testsuite> for each OCPP version and one <testcase> for each
// story. It keeps the strictest schema in use, that of the Jenkins xUnit plugin.
// That schema allows no properties in a <testcase>, so the facts about a story are
// in <system-out>.
package junit

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/score"
)

// timeLayout is the form of a timestamp: ISO 8601 without a zone. It is UTC.
const timeLayout = "2006-01-02T15:04:05"

// secondDecimals and floatBits say how a duration is written.
const (
	secondDecimals = 3
	floatBits      = 64
)

// testSuites is the root element.
type testSuites struct {
	XMLName  xml.Name    `xml:"testsuites"`
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Errors   int         `xml:"errors,attr"`
	Time     string      `xml:"time,attr"`
	Suites   []testSuite `xml:"testsuite"`
}

// testSuite holds the stories of one OCPP version.
type testSuite struct {
	Name       string     `xml:"name,attr"`
	Tests      int        `xml:"tests,attr"`
	Failures   int        `xml:"failures,attr"`
	Errors     int        `xml:"errors,attr"`
	Skipped    int        `xml:"skipped,attr"`
	Time       string     `xml:"time,attr"`
	Timestamp  string     `xml:"timestamp,attr"`
	Properties []property `xml:"properties>property"`
	Cases      []testCase `xml:"testcase"`
}

// property is one fact about the run.
type property struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

// testCase is one story. At most one of Failure, Error and Skipped is set.
type testCase struct {
	Name      string  `xml:"name,attr"`
	Class     string  `xml:"classname,attr"`
	Time      string  `xml:"time,attr"`
	Failure   *result `xml:"failure"`
	Error     *result `xml:"error"`
	Skipped   *result `xml:"skipped"`
	SystemOut string  `xml:"system-out,omitempty"`
	SystemErr string  `xml:"system-err,omitempty"`
}

// result says why a story did not pass.
type result struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr,omitempty"`
	Text    string `xml:",chardata"`
}

// Write writes rep to out as JUnit XML.
func Write(out io.Writer, rep *model.Report) error {
	data, err := xml.MarshalIndent(build(rep), "", "  ")
	if err != nil {
		return fmt.Errorf("report: marshal JUnit XML: %w", err)
	}

	_, err = io.WriteString(out, xml.Header+string(data)+"\n")
	if err != nil {
		return fmt.Errorf("report: write JUnit XML: %w", err)
	}

	return nil
}

// build returns the document for rep.
func build(rep *model.Report) testSuites {
	root := testSuites{
		Name:     rep.Suite,
		Tests:    len(rep.Stories),
		Failures: rep.Summary.Failures(),
		Errors:   rep.Summary.Errors,
		Time:     seconds(rep.Duration()),
	}

	for _, version := range rep.OCPPVersions {
		root.Suites = append(root.Suites, buildSuite(rep, version))
	}

	return root
}

// buildSuite returns the suite with the stories of one OCPP version.
func buildSuite(rep *model.Report, version string) testSuite {
	suite := testSuite{
		Name:       suiteName(version, rep.Shard),
		Timestamp:  rep.StartedAt.UTC().Format(timeLayout),
		Properties: buildProperties(rep, version),
	}

	var total time.Duration

	for _, story := range rep.Stories {
		if story.OCPPVersion != version {
			continue
		}

		suite.Tests++
		suite.Cases = append(suite.Cases, buildCase(story))
		total += story.Duration()

		switch story.Outcome() {
		case model.StatusFailed:
			suite.Failures++
		case model.OutcomeError:
			suite.Errors++
		case model.StatusSkipped:
			suite.Skipped++
		default:
		}
	}

	suite.Time = seconds(total)

	return suite
}

// suiteName returns the name of a suite. A prerequisite can run in more than one
// shard, so the shard is part of it.
func suiteName(version, shard string) string {
	name := "OCPP " + version
	if shard != "" {
		name += " (shard " + shard + ")"
	}

	return name
}

// buildProperties returns the facts about the run.
func buildProperties(rep *model.Report, version string) []property {
	properties := []property{
		{Name: "octane.schemaVersion", Value: strconv.Itoa(rep.SchemaVersion)},
		{Name: "octane.version", Value: rep.OctaneVersion},
		{Name: "octane.runId", Value: rep.RunID},
		{Name: "octane.startedAt", Value: rep.StartedAt.UTC().Format(time.RFC3339)},
		{Name: "octane.finishedAt", Value: rep.FinishedAt.UTC().Format(time.RFC3339)},
		{Name: "octane.passRate", Value: fmt.Sprintf("%.1f", rep.Summary.PassRate)},
		{Name: "octane.cacheHits", Value: strconv.Itoa(rep.Summary.CacheHits)},
		{Name: "octane.cacheMisses", Value: strconv.Itoa(rep.Summary.CacheMisses)},
		{Name: "ocpp.version", Value: version},
	}

	if rep.Target != "" {
		properties = append(properties, property{Name: "octane.target", Value: rep.Target})
	}

	if rep.Shard != "" {
		properties = append(properties, property{Name: "octane.shard", Value: rep.Shard})
	}

	if len(rep.Scores) > 0 {
		properties = append(properties,
			property{Name: "octane.score", Value: strconv.Itoa(rep.Score)},
			property{Name: "octane.grade", Value: rep.Grade},
		)
	}

	for _, one := range rep.Scores {
		if one.OCPPVersion == version {
			properties = append(properties,
				property{Name: "ocpp.score", Value: score.Percent(one.Score)},
				property{Name: "ocpp.areas", Value: strconv.Itoa(len(one.Areas))},
				property{Name: "ocpp.areasPassed", Value: strconv.Itoa(one.AreasPassed)},
			)
		}
	}

	return properties
}

// buildCase returns the test case of a story. A CI system knows a test by its
// class and its name, so both are the same in every run.
func buildCase(story model.StoryReport) testCase {
	one := testCase{
		Name:      story.Label(),
		Class:     "OCPP " + story.OCPPVersion + "." + story.Category,
		Time:      seconds(story.Duration()),
		SystemOut: details(story),
	}

	why := &result{Message: story.Reason(), Type: story.Failure, Text: findings(story)}

	switch story.Outcome() {
	case model.StatusPassed:
	case model.OutcomeError:
		one.Error = why
		one.SystemErr = why.Text
	case model.StatusSkipped:
		one.Skipped = why
	default:
		one.Failure = why
	}

	return one
}

// findings returns the findings that are more than a note, one on each line.
func findings(story model.StoryReport) string {
	var lines []string

	for _, finding := range story.Findings {
		if finding.Severity != model.SeverityInfo {
			lines = append(lines, finding.Message)
		}
	}

	return strings.Join(lines, "\n")
}

// details returns the facts about a story and all its findings, one on each line.
func details(story model.StoryReport) string {
	var lines []string

	for _, fact := range []struct{ name, value string }{
		{"name", story.Name},
		{"specRef", story.SpecRef},
		{"requirements", strings.Join(story.Requirements(), ", ")},
		{"tags", strings.Join(story.Tags, ", ")},
		{"startedAt", story.StartedAt.UTC().Format(time.RFC3339)},
		{"finishedAt", story.FinishedAt.UTC().Format(time.RFC3339)},
		{"cache", story.CacheStatus},
		{"cause", strings.Join(story.CauseChain, ", ")},
	} {
		if fact.value != "" {
			lines = append(lines, fact.name+": "+fact.value)
		}
	}

	for _, finding := range story.Findings {
		lines = append(lines, finding.Severity+": "+finding.Message)
	}

	return strings.Join(lines, "\n")
}

// seconds writes a duration in seconds with three decimals.
func seconds(value time.Duration) string {
	return strconv.FormatFloat(value.Seconds(), 'f', secondDecimals, floatBits)
}
