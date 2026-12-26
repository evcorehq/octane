// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package reportcsv_test

import (
	"encoding/csv"
	"strings"
	"testing"

	reportcsv "github.com/evcorehq/octane/pkg/report/csv"
	"github.com/evcorehq/octane/pkg/report/internal/testutil"
	"github.com/evcorehq/octane/pkg/report/model"
)

// read returns the rows of rep, each one with its cells by column.
func read(t *testing.T, rep *model.Report) []map[string]string {
	t.Helper()

	var out strings.Builder

	err := reportcsv.Write(&out, rep)
	if err != nil {
		t.Fatal(err)
	}

	lines, err := csv.NewReader(strings.NewReader(out.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	rows := make([]map[string]string, 0, len(lines))
	for _, line := range lines[1:] {
		row := map[string]string{}
		for index, name := range lines[0] {
			row[name] = line[index]
		}

		rows = append(rows, row)
	}

	return rows
}

func TestWrite(t *testing.T) {
	t.Parallel()

	rows := read(t, testutil.Report())
	if len(rows) != 7 {
		t.Fatalf("got %d rows, want one for each story", len(rows))
	}

	for _, row := range rows {
		if row["runId"] != testutil.RunID || row["target"] != "wss://csms.example.com:8443" || row["shard"] != "1/4" {
			t.Errorf("row %s lacks the facts about the run: %v", row["testId"], row)
		}

		if row["testId"] != "boot_accepted" || row["ocppVersion"] != "2.0.1" {
			continue
		}

		// A spreadsheet must not run the message as a formula.
		if !strings.HasPrefix(row["reason"], "'=1+1 <script>") {
			t.Errorf("reason = %q, want a text", row["reason"])
		}

		if row["tags"] != "ocpp2.0.1; wire-only" || row["requirements"] != "B01.FR.02; B01.FR.03" ||
			row["durationMs"] != "250" || !strings.HasSuffix(row["findings"], "\nerror: second failure") {
			t.Errorf("row = %v", row)
		}
	}
}

func TestWrite_Empty(t *testing.T) {
	t.Parallel()

	if rows := read(t, testutil.Empty()); len(rows) != 0 {
		t.Errorf("got %d rows, want the header alone", len(rows))
	}
}
