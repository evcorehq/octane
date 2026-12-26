// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package compare_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/report/compare"
)

// readFixture reads a report from testdata.
func readFixture(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}

	return data
}

// lines renders differences as their String form.
func lines(diffs []compare.Difference) []string {
	out := make([]string, len(diffs))

	for idx, diff := range diffs {
		out[idx] = diff.String()
	}

	return out
}

// TestCompare_freeValuesIgnored checks two runs that differ only in free
// values: message ids, timestamps, transactionId, interval, key order,
// cache status and durations.
func TestCompare_freeValuesIgnored(t *testing.T) {
	t.Parallel()

	diffs, err := compare.Compare(
		readFixture(t, "base.json"),
		readFixture(t, "same.json"),
		compare.Options{},
	)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}

	if len(diffs) != 0 {
		t.Errorf("Compare: want no difference, got %q", lines(diffs))
	}
}

// The scope of a per-run story is the id of the run, which every run has of its
// own.
func TestCompare_perRunStory(t *testing.T) {
	t.Parallel()

	run := func(id, status string) []byte {
		return []byte(`{"schemaVersion": 1, "runId": "` + id + `", "stories": [{"testId": "s", "scopeKey": "` + id +
			`", "status": "` + status + `"}]}`)
	}

	diffs, err := compare.Compare(run("r1", "passed"), run("r2", "failed"), compare.Options{})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"s/run: status is passed in base, failed in other"}
	if got := lines(diffs); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestCompare_differences checks the differences between the base fixture
// and a run with another status, another payload value, a missing story,
// an extra story and a missing trace.
func TestCompare_differences(t *testing.T) {
	t.Parallel()

	diffs, err := compare.Compare(
		readFixture(t, "base.json"),
		readFixture(t, "differs.json"),
		compare.Options{},
	)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}

	want := []string{
		"boot_notification_accepted/CP01: status is passed in base, failed in other",
		`boot_notification_accepted/CP01: frame 2: CALLRESULT BootNotification: ` +
			`payload.status is "Accepted" in base, "Pending" in other`,
		"heartbeat_accepted/CP01: story is only in other",
		"transaction_pluginfirst_accepted/CP01: story is only in base",
	}

	if got := lines(diffs); !slices.Equal(got, want) {
		t.Errorf("Compare:\n got %q\nwant %q", got, want)
	}
}

// report builds a one-story report that passed, with the given frames.
func report(frames ...string) []byte {
	trace := ""
	if frames != nil {
		trace = `, "trace": {"frames": [` + strings.Join(frames, ",") + `]}`
	}

	return []byte(`{"schemaVersion": 1, "stories": [{"testId": "s", "scopeKey": "CP01", ` +
		`"status": "passed", "tracePresent": ` +
		map[bool]string{true: "true", false: "false"}[frames != nil] + trace + `}]}`)
}

// TestCompare_frames covers each kind of frame difference.
func TestCompare_frames(t *testing.T) {
	t.Parallel()

	const (
		boot        = `[2, "1", "BootNotification", {"chargePointModel": "M", "chargePointVendor": "V"}]`
		bootResult  = `[3, "1", {"currentTime": "2026-12-20T10:00:00Z", "interval": 300, "status": "Accepted"}]`
		heartbeat   = `[2, "1", "Heartbeat", {}]`
		authorize   = `[2, "2", "Authorize", {"idTag": "A"}]`
		resultOther = `[3, "2", {"currentTime": "2026-12-20T10:00:00Z", "interval": 300, "status": "Accepted"}]`
	)

	tests := []struct {
		name  string
		base  []byte
		other []byte
		opts  compare.Options
		want  []string
	}{
		{
			name:  "action differs",
			base:  report(boot),
			other: report(heartbeat),
			want:  []string{"s/CP01: frame 1: CALL BootNotification in base, CALL Heartbeat in other"},
		},
		{
			name:  "result answers another call",
			base:  report(boot, authorize, bootResult),
			other: report(boot, authorize, resultOther),
			want: []string{
				"s/CP01: frame 3: CALLRESULT BootNotification in base, CALLRESULT Authorize in other",
			},
		},
		{
			name:  "message id reused differently",
			base:  report(`[2, "1", "Heartbeat", {}]`, `[2, "2", "Heartbeat", {}]`),
			other: report(`[2, "1", "Heartbeat", {}]`, `[2, "1", "Heartbeat", {}]`),
			want:  []string{"s/CP01: frame 2: CALL Heartbeat: message id is id #2 in base, id #1 in other"},
		},
		{
			name:  "error code differs, description ignored",
			base:  report(boot, `[4, "1", "NotImplemented", "a", {}]`),
			other: report(boot, `[4, "1", "NotSupported", "b", {"x": 1}]`),
			want: []string{
				"s/CP01: frame 2: CALLERROR BootNotification: error code NotImplemented in base, NotSupported in other",
			},
		},
		{
			name:  "error description and details ignored",
			base:  report(boot, `[4, "1", "NotImplemented", "a", {}]`),
			other: report(boot, `[4, "1", "NotImplemented", "b", {"x": 1}]`),
		},
		{
			name:  "result with no call",
			base:  report(`[3, "9", {}]`),
			other: report(`[3, "9", {"a": 1}]`),
			want:  []string{`s/CP01: frame 1: CALLRESULT: payload.a is only in other`},
		},
		{
			name:  "field only in base",
			base:  report(`[2, "1", "Authorize", {"idTag": "A", "x": 1}]`),
			other: report(`[2, "1", "Authorize", {"idTag": "A"}]`),
			want:  []string{"s/CP01: frame 1: CALL Authorize: payload.x is only in base"},
		},
		{
			name: "transaction id keeps its link",
			base: report(
				`[3, "1", {"idTagInfo": {"status": "Accepted"}, "transactionId": 17}]`,
				`[2, "2", "StopTransaction", {"meterStop": 10, "timestamp": "2026-12-20T10:00:00Z", "transactionId": 17}]`,
			),
			other: report(
				`[3, "1", {"idTagInfo": {"status": "Accepted"}, "transactionId": 4242}]`,
				`[2, "2", "StopTransaction", {"meterStop": 10, "timestamp": "2026-12-21T10:00:00Z", "transactionId": 4242}]`,
			),
		},
		{
			name: "transaction id link broken",
			base: report(
				`[3, "1", {"idTagInfo": {"status": "Accepted"}, "transactionId": 17}]`,
				`[2, "2", "RemoteStopTransaction", {"transactionId": 17}]`,
			),
			other: report(
				`[3, "1", {"idTagInfo": {"status": "Accepted"}, "transactionId": 4242}]`,
				`[2, "2", "RemoteStopTransaction", {"transactionId": 99}]`,
			),
			want: []string{
				`s/CP01: frame 2: CALL RemoteStopTransaction: payload.transactionId is ` +
					`"<transactionId #1>" in base, "<transactionId #2>" in other`,
			},
		},
		{
			name:  "ignored field",
			base:  report(`[2, "1", "Authorize", {"idTag": "A"}]`),
			other: report(`[2, "1", "Authorize", {"idTag": "B"}]`),
			opts:  compare.Options{IgnoreFields: []string{"idTag"}},
		},
		{
			name:  "nested array value",
			base:  report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": [1, {"k": "a"}]}]`),
			other: report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": [1, {"k": "b"}]}]`),
			want:  []string{`s/CP01: frame 1: CALL DataTransfer: payload.data[1].k is "a" in base, "b" in other`},
		},
		{
			name:  "equal arrays",
			base:  report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": [1, "2020-01-01T00:00:00Z"]}]`),
			other: report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": [1, "2021-06-01T00:00:00Z"]}]`),
		},
		{
			name:  "array length",
			base:  report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": [1]}]`),
			other: report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": [1, 2]}]`),
			want:  []string{"s/CP01: frame 1: CALL DataTransfer: payload.data has 1 items in base, 2 in other"},
		},
		{
			name:  "object against array",
			base:  report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": {}}]`),
			other: report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": []}]`),
			want:  []string{"s/CP01: frame 1: CALL DataTransfer: payload.data is {} in base, [] in other"},
		},
		{
			name:  "array against object",
			base:  report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": []}]`),
			other: report(`[2, "1", "DataTransfer", {"vendorId": "V", "data": {}}]`),
			want:  []string{"s/CP01: frame 1: CALL DataTransfer: payload.data is [] in base, {} in other"},
		},
		{
			name:  "numbers stay exact",
			base:  report(`[2, "1", "MeterValues", {"connectorId": 1, "v": 10000000000000001}]`),
			other: report(`[2, "1", "MeterValues", {"connectorId": 1, "v": 10000000000000002}]`),
			want: []string{
				"s/CP01: frame 1: CALL MeterValues: payload.v is 10000000000000001 in base, 10000000000000002 in other",
			},
		},
		{
			name:  "invalid frames equal",
			base:  report(`[9, "1"]`),
			other: report(`[9,  "1"]`),
		},
		{
			name:  "invalid frames differ",
			base:  report(`[9, "1"]`),
			other: report(`[9, "2"]`),
			want:  []string{`s/CP01: frame 1: invalid frame: [9,"1"] in base, [9,"2"] in other`},
		},
		{
			name:  "extra frame",
			base:  report(boot),
			other: report(boot, bootResult),
			want:  []string{"s/CP01: trace has 1 frames in base, 2 in other"},
		},
		{
			name:  "trace only in base",
			base:  report(boot),
			other: report(),
			want:  []string{"s/CP01: trace is only in base"},
		},
		{
			name:  "trace only in other",
			base:  report(),
			other: report(boot),
			want:  []string{"s/CP01: trace is only in other"},
		},
		{
			name:  "no traces",
			base:  report(),
			other: report(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			diffs, err := compare.Compare(tc.base, tc.other, tc.opts)
			if err != nil {
				t.Fatalf("Compare: %v", err)
			}

			if got := lines(diffs); !slices.Equal(got, tc.want) {
				t.Errorf("Compare:\n got %q\nwant %q", got, tc.want)
			}
		})
	}
}

// The version of a story says how its messages are read.
func TestCompare_versions(t *testing.T) {
	t.Parallel()

	of := func(version string, frames ...string) []byte {
		return []byte(strings.Replace(string(report(frames...)),
			`"testId": "s"`, `"testId": "s", "ocppVersion": "`+version+`"`, 1))
	}

	const (
		call   = `[2, "1", "NotifyPeriodicEventStream", {}]`
		send   = `[6, "2", "NotifyPeriodicEventStream", {"id": 1}]`
		other  = `[6, "2", "NotifyPeriodicEventStream", {"id": 2}]`
		broken = `[5, "1", "FormatViolation", "a", {}]`
		wrong  = `[5, "2", "InternalError", "b", {}]`
	)

	for name, test := range map[string]struct {
		version, base, other string
		want                 []string
	}{
		"SEND": {
			"2.1", send, other,
			[]string{"s/CP01: frame 2: SEND NotifyPeriodicEventStream: payload.id is 1 in base, 2 in other"},
		},
		"CALLRESULTERROR": {
			"2.1", broken, wrong,
			[]string{
				"s/CP01: frame 2: CALLRESULTERROR NotifyPeriodicEventStream in base, CALLRESULTERROR in other",
			},
		},
		"error code that only 2.0.1 has": {
			"2.0.1", `[4, "1", "FormatViolation", "a", {}]`, `[4, "1", "FormatViolation", "b", {}]`, nil,
		},
		"message type that 2.0.1 does not have": {
			"2.0.1", send, other,
			[]string{
				`s/CP01: frame 2: invalid frame: [6,"2","NotifyPeriodicEventStream",{"id":1}] in base, ` +
					`[6,"2","NotifyPeriodicEventStream",{"id":2}] in other`,
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			diffs, err := compare.Compare(
				of(test.version, call, test.base), of(test.version, call, test.other), compare.Options{},
			)
			if err != nil {
				t.Fatal(err)
			}

			if got := lines(diffs); !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

// TestCompare_invalidReports checks the errors for reports Compare cannot
// read.
func TestCompare_invalidReports(t *testing.T) {
	t.Parallel()

	valid := report()

	twice := []byte(`{"schemaVersion": 1, "stories": [{"testId": "a"}, {"testId": "a"}]}`)

	tests := []struct {
		name       string
		base       []byte
		other      []byte
		wantSchema bool
		wantTwice  bool
	}{
		{name: "base not JSON", base: []byte("{"), other: valid},
		{name: "other not JSON", base: valid, other: []byte("{")},
		{name: "base schema 2", base: []byte(`{"schemaVersion": 2}`), other: valid, wantSchema: true},
		{name: "other schema 0", base: valid, other: []byte(`{}`), wantSchema: true},
		{name: "a story twice", base: twice, other: valid, wantTwice: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := compare.Compare(tc.base, tc.other, compare.Options{})
			if err == nil {
				t.Fatal("Compare: want an error")
			}

			if got := errors.Is(err, compare.ErrSchemaVersion); got != tc.wantSchema {
				t.Errorf("errors.Is(err, ErrSchemaVersion) = %v, want %v (%v)", got, tc.wantSchema, err)
			}

			if got := errors.Is(err, compare.ErrDuplicateStory); got != tc.wantTwice {
				t.Errorf("errors.Is(err, ErrDuplicateStory) = %v, want %v (%v)", got, tc.wantTwice, err)
			}
		})
	}
}
