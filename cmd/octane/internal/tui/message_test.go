// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/runner"
)

func TestNewMessage(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		version, raw, kind, action, content string
	}{
		{"1.6", `[2,"a","Heartbeat",{}]`, kindCall, "Heartbeat", "{}"},
		{"1.6", `[3,"1",{}]`, kindResult, "Reset", "{}"},
		{"1.6", `[4,"1","NotImplemented","no",{}]`, kindError, "Reset", "NotImplemented: no"},
		{"2.0.1", `[2,"a","Heartbeat",{}]`, kindCall, "Heartbeat", "{}"},
		{"2.0.1", `[3,"1",{}]`, kindResult, "Reset", "{}"},
		{"2.0.1", `[4,"1","NotImplemented","",{}]`, kindError, "Reset", "NotImplemented"},
		{"2.1", `[2,"a","Heartbeat",{}]`, kindCall, "Heartbeat", "{}"},
		{"2.1", `[3,"1",{}]`, kindResult, "Reset", "{}"},
		{"2.1", `[4,"1","NotImplemented","",{}]`, kindError, "Reset", "NotImplemented"},
		{"2.1", `[5,"1","FormatViolation","bad",{}]`, kindResultError, "Reset", "FormatViolation: bad"},
		{"2.1", `[6,"b","NotifyPeriodicEventStream",{}]`, kindSend, "NotifyPeriodicEventStream", "{}"},
		{"1.6", `hello`, kindUnknown, "", "hello"},
	} {
		t.Run(test.version+" "+test.raw, func(t *testing.T) {
			t.Parallel()

			got := newMessage([]byte(test.raw), test.version, "CP01", names{"CP01 1": "Reset"})
			if got.kind != test.kind || got.action != test.action || got.content != test.content {
				t.Errorf("got %+v", got.envelope)
			}

			if !strings.Contains(got.pretty(), strings.Trim(test.raw, "[]")[:1]) {
				t.Errorf("pretty %q", got.pretty())
			}
		})
	}
}

// A CSMS cannot change the terminal with its texts.
func TestClean(t *testing.T) {
	t.Parallel()

	if got := oneLine("a\x1b[2J\n b\u202e"); got != "a\ufffd[2J b\ufffd" {
		t.Errorf("got %q", got)
	}
}

func TestHowLong(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]string{"0s": "0.0s", "1240ms": "1.2s", "65s": "1m5s"} {
		took, err := time.ParseDuration(text)
		if err != nil {
			t.Fatal(err)
		}

		if got := howLong(took); got != want {
			t.Errorf("%v: got %q, want %q", took, got, want)
		}
	}
}

func TestRecord_Reason(t *testing.T) {
	t.Parallel()

	findings := []runner.Finding{
		{Severity: "info", Message: "a log line"},
		{Severity: "warning", Message: `step "a": cannot run against this CSMS`},
		{Severity: "error", Message: `step "Disconnect station \"CP01\"": not connected`},
	}

	for status, want := range map[runner.Status]string{
		runner.StatusPassed:  "not connected",
		runner.StatusFailed:  "not connected",
		runner.StatusSkipped: "cannot run against this CSMS",
	} {
		got := fromResult(&runner.StoryResult{Status: status, Findings: findings}).reason()
		if got != want {
			t.Errorf("%v: got %q, want %q", status, got, want)
		}
	}
}
