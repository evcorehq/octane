// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package markdown_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/report/internal/testutil"
	"github.com/evcorehq/octane/pkg/report/markdown"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// commentLimit is the number of characters that a GitHub comment may have.
const commentLimit = 65536

func write(t *testing.T, rep *model.Report) string {
	t.Helper()

	var out strings.Builder

	err := markdown.Write(&out, rep)
	if err != nil {
		t.Fatal(err)
	}

	return out.String()
}

func TestWrite(t *testing.T) {
	t.Parallel()

	got := write(t, testutil.Report())

	for _, want := range []string{
		"**3 of 7 stories passed (42.8%).** Failed: 2. Setup errors: 1. Skipped: 1.\n",
		"| 1.6 | Core | 2 | 0 | 1 | 0 | 3 |\n",
		"| 2.0.1 | Provisioning | 0 | 1 | 0 | 0 | 1 |\n",
		"- `profile_set (CP01)`, OCPP 1.6, `OCPP 1.6 -5.16 Set Charging Profile`\\\n  `skipped on purpose by Dana: no smart charging`\n",
		", broke B01.FR.02, B01.FR.03\\\n",
		"\n## Setup errors\n\n- `meter_values (CP01)`",
		"\n## Skipped\n\n- `reservation_accepted (CP01)`",
		"- CSMS: `wss://csms.example.com:8443`\n",
		"- Shard: `1/4`\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the report lacks %q:\n%s", want, got)
		}
	}
}

// Text of the CSMS stays in one code span, so it can make no heading, no HTML and
// no mention.
func TestWrite_HostileText(t *testing.T) {
	t.Parallel()

	const want = "\\\n  ```` =1+1 <script>alert(\"x\")</script> & ]]> | `code` ``` @everyone # title € ````\n"

	if got := write(t, testutil.Report()); !strings.Contains(got, want) {
		t.Errorf("the report lacks %q:\n%s", want, got)
	}
}

func TestWrite_Empty(t *testing.T) {
	t.Parallel()

	got := write(t, testutil.Empty())
	if !strings.Contains(got, "**0 of 0 stories passed") || strings.Contains(got, "## Results") {
		t.Errorf("report of a run without stories:\n%s", got)
	}
}

// A run in which everything fails still fits in a comment.
func TestWrite_Limit(t *testing.T) {
	t.Parallel()

	result := &runner.RunResult{RunID: testutil.RunID}

	for index := range 300 {
		story := runner.StoryResult{
			TestID: fmt.Sprintf("story_%03d", index), ScopeKey: "CP01", OCPPVersion: "2.0.1",
			SpecRef: "OCPP 2.0.1 Part 2 -B01 Cold Boot Charging Station", Status: runner.StatusFailed,
			Findings: []runner.Finding{{Message: strings.Repeat("long ", 1000), Severity: "error"}},
		}

		switch index % 3 {
		case 0:
			story.Failure = runner.FailureSetup
		case 1:
			story.Status = runner.StatusSkipped
		default:
			story.Failure = runner.FailureWire
		}

		result.Stories = append(result.Stories, story)
	}

	got := write(t, model.FromRunner(result, model.Options{}))
	if length := len([]rune(got)); length > commentLimit {
		t.Errorf("the report has %d characters, want at most %d", length, commentLimit)
	}

	if strings.Count(got, "\nNot shown: 75. The other reports have all stories.\n") != 3 {
		t.Error("the report does not say how many stories it leaves out")
	}
}
