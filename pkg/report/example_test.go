// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package report_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/report"
)

// Choose the formats of a run by name. octane.json is always one of them,
// because other commands read it. WriteFiles then writes the files.
func ExampleSelect() {
	formats, err := report.Select([]string{"junit"})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, format := range formats {
		fmt.Println(format.Name, format.File)
	}

	_, err = report.Select([]string{"pdf"})
	fmt.Println(err)
	// Output:
	// json octane.json
	// junit junit.xml
	// unknown report format: "pdf", want json, junit, robot, html, markdown, csv or all
}
