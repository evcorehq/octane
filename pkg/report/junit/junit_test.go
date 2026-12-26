// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package junit

import (
	"bytes"
	"encoding/xml"
	"maps"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/report/internal/testutil"
	"github.com/evcorehq/octane/pkg/report/model"
)

// read returns the document that Write gives for rep.
func read(t *testing.T, rep *model.Report) testSuites {
	t.Helper()

	var (
		out  bytes.Buffer
		root testSuites
	)

	err := Write(&out, rep)
	if err != nil {
		t.Fatal(err)
	}

	err = xml.Unmarshal(out.Bytes(), &root)
	if err != nil {
		t.Fatalf("not well-formed: %v", err)
	}

	return root
}

// find returns the test case with this class and name.
func find(t *testing.T, root testSuites, class, name string) testCase {
	t.Helper()

	for _, suite := range root.Suites {
		for _, one := range suite.Cases {
			if one.Class == class && one.Name == name {
				return one
			}
		}
	}

	t.Fatalf("no test case %s %s", class, name)

	return testCase{}
}

func TestWrite_Counts(t *testing.T) {
	t.Parallel()

	root := read(t, testutil.Report())

	if root.Tests != 7 || root.Failures != 2 || root.Errors != 1 || root.Time != "8.500" {
		t.Errorf("tests %d, failures %d, errors %d, time %s", root.Tests, root.Failures, root.Errors, root.Time)
	}

	if len(root.Suites) != 2 {
		t.Fatalf("got %d suites, want one for each OCPP version", len(root.Suites))
	}

	first := root.Suites[0]
	if first.Name != "OCPP 1.6 (shard 1/4)" || first.Tests != 6 || first.Failures != 1 || first.Errors != 1 ||
		first.Skipped != 1 || first.Time != "1.500" || first.Timestamp != "2024-01-15T10:00:00" {
		t.Errorf("first suite = %+v", first)
	}

	if root.Suites[1].Name != "OCPP 2.0.1 (shard 1/4)" {
		t.Errorf("second suite = %q", root.Suites[1].Name)
	}
}

func TestWrite_Outcomes(t *testing.T) {
	t.Parallel()

	root := read(t, testutil.Report())

	if one := find(t, root, "OCPP 1.6.Core", "boot_accepted (CP01)"); one.Failure != nil || one.Error != nil ||
		one.Skipped != nil || one.Time != "0.250" {
		t.Errorf("passed story = %+v", one)
	}

	failed := find(t, root, "OCPP 2.0.1.Provisioning", "boot_accepted (CP01)")
	if failed.Failure == nil || failed.Failure.Type != "wire" ||
		!strings.HasSuffix(failed.Failure.Text, "\nsecond failure") {
		t.Fatalf("failed story = %+v", failed.Failure)
	}

	if want := strings.ReplaceAll(testutil.Hostile, "\x01", "\uFFFD"); failed.Failure.Message != want {
		t.Errorf("message = %q, want %q", failed.Failure.Message, want)
	}

	if !strings.Contains(failed.SystemOut, "info: retry-interval 30") {
		t.Errorf("system-out = %q, want the notes too", failed.SystemOut)
	}

	if !strings.Contains(failed.SystemOut, "requirements: B01.FR.02, B01.FR.03\n") {
		t.Errorf("system-out = %q, want each requirement once", failed.SystemOut)
	}

	setup := find(t, root, "OCPP 1.6.Core", "meter_values (CP01)")
	if setup.Error == nil || setup.Failure != nil || setup.Error.Type != "setup" || setup.SystemErr == "" {
		t.Errorf("story with a wrong setup = %+v, want an error", setup)
	}

	// A person decided to skip it, which counts as a failure (ADR 0038).
	skip := find(t, root, "OCPP 1.6.Smart charging", "profile_set (CP01)")
	if skip.Failure == nil || skip.Failure.Type != "skip" {
		t.Errorf("recorded skip = %+v, want a failure", skip)
	}

	blocked := find(t, root, "OCPP 1.6.Reservation", "reservation_accepted (CP01)")
	if blocked.Skipped == nil || !strings.Contains(blocked.SystemOut, "cause: meter_values, boot_accepted") {
		t.Errorf("skipped story = %+v", blocked)
	}
}

// A CI system knows a test by its suite, class and name. They are unique in a run,
// and the class and the name do not depend on the run or on the shard.
func TestWrite_Identity(t *testing.T) {
	t.Parallel()

	names := func(runID, shard string) map[string]bool {
		result, options := testutil.Result(), testutil.Options()
		options.Shard = shard

		for index, story := range result.Stories {
			if story.ScopeKey == result.RunID {
				result.Stories[index].ScopeKey = runID
			}
		}

		result.RunID = runID
		seen, unique := map[string]bool{}, map[string]bool{}

		for _, suite := range read(t, model.FromRunner(result, options)).Suites {
			for _, one := range suite.Cases {
				if key := suite.Name + "|" + one.Class + "|" + one.Name; unique[key] {
					t.Errorf("two test cases are %s", key)
				} else {
					unique[key] = true
				}

				seen[one.Class+"|"+one.Name] = true
			}
		}

		return seen
	}

	first, second := names("run-1", "1/4"), names("run-2", "2/4")
	if !maps.Equal(first, second) {
		t.Errorf("the names differ between runs:\n%v\n%v", first, second)
	}

	if !first["OCPP 1.6.Helper|csms_reachable (run)"] {
		t.Errorf("no story with the scope of the run: %v", first)
	}
}

func TestWrite_Empty(t *testing.T) {
	t.Parallel()

	root := read(t, testutil.Empty())
	if root.Tests != 0 || len(root.Suites) != 0 {
		t.Errorf("empty run = %+v", root)
	}
}
