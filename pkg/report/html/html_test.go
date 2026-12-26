// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package html_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/report/html"
	"github.com/evcorehq/octane/pkg/report/internal/testutil"
	"github.com/evcorehq/octane/pkg/report/model"
)

func write(t *testing.T, rep *model.Report) string {
	t.Helper()

	var out strings.Builder

	err := html.Write(&out, rep)
	if err != nil {
		t.Fatal(err)
	}

	return out.String()
}

func TestWrite(t *testing.T) {
	t.Parallel()

	got := write(t, testutil.Report())

	for want, count := range map[string]int{
		"3 of 7 stories passed (42.8%)":        1,
		`<details class="story passed">`:       3,
		`<details class="story failed">`:       2,
		`<details class="story error">`:        1,
		`<details class="story skipped">`:      1,
		"<dd>B01.FR.02, B01.FR.03</dd>":        1,
		"<dd>meter_values, boot_accepted</dd>": 1,
		`&#34;Heartbeat&#34;`:                  2, // the two passed stories that did not come from the cache
		"wss://csms.example.com:8443":          2, // the title and the head
		"&lt;script&gt;alert(":                 2, // the reason and the finding
	} {
		if have := strings.Count(got, want); have != count {
			t.Errorf("%q is %d times in the page, want %d", want, have, count)
		}
	}
}

// The page is one file: it runs no script and loads nothing.
func TestWrite_Standalone(t *testing.T) {
	t.Parallel()

	got := write(t, testutil.Report())

	for _, never := range []string{"<script", "src=", "href=", "url(", "@import", "ZgotmplZ"} {
		if strings.Contains(got, never) {
			t.Errorf("the page has %q", never)
		}
	}
}

func TestWrite_Empty(t *testing.T) {
	t.Parallel()

	got := write(t, testutil.Empty())
	if !strings.Contains(got, "No story ran.") || strings.Contains(got, "<fieldset") {
		t.Errorf("page of a run without stories:\n%s", got)
	}
}
