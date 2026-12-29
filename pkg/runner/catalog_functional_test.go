// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"io/fs"
	"testing"

	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/score"
	"github.com/evcorehq/octane/scenarios"
)

// The catalog has every story once for each of its versions, and every area of the
// three OCPP versions.
func TestCatalog(t *testing.T) {
	t.Parallel()

	catalog, err := runner.Catalog()
	if err != nil {
		t.Fatal(err)
	}

	files, err := fs.Glob(scenarios.Files, "*/*.story")
	if err != nil || len(catalog) < len(files) || len(files) == 0 {
		t.Fatalf("%d stories of %d files, error %v", len(catalog), len(files), err)
	}

	type key struct{ version, id string }

	seen, areas := map[key]bool{}, map[key]bool{}

	for _, one := range catalog {
		name := key{one.OCPPVersion, one.ID}
		if seen[name] {
			t.Errorf("%v is there twice", name)
		}

		seen[name] = true

		if area := score.AreaName(one.OCPPVersion, one.SpecRef); area != "" {
			areas[key{one.OCPPVersion, area}] = true
		}
	}

	const want = 10 + 17 + 20
	if len(areas) != want {
		t.Errorf("%d areas, want %d: say so in the docs of the score when this changes", len(areas), want)
	}
}

// A CSMS that passes every story of the catalog is the only one with 1000.
func TestCatalog_Complete(t *testing.T) {
	t.Parallel()

	catalog, err := runner.Catalog()
	if err != nil {
		t.Fatal(err)
	}

	run := make(score.Run, len(catalog))
	for index, one := range catalog {
		run[index] = score.Result{ID: one.ID, OCPPVersion: one.OCPPVersion, SpecRef: one.SpecRef}
	}

	for index := range run {
		run[index].Outcome = score.Failed

		report, err := score.Calculate([]score.Run{run}, score.Options{Catalog: catalog})
		if err != nil || report.Score >= 1000 {
			t.Errorf(
				"without %s of OCPP %s: score %d, error %v",
				run[index].ID,
				run[index].OCPPVersion,
				report.Score,
				err,
			)
		}

		run[index].Outcome = score.Passed
	}

	report, err := score.Calculate([]score.Run{run}, score.Options{Catalog: catalog})
	if err != nil || report.Score != 1000 {
		t.Errorf("score %d, error %v; want 1000", report.Score, err)
	}
}
