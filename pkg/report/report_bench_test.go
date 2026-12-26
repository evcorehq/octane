// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package report_test

import (
	"fmt"
	"io"
	"testing"

	"github.com/evcorehq/octane/pkg/report"
	"github.com/evcorehq/octane/pkg/report/internal/testutil"
	"github.com/evcorehq/octane/pkg/report/model"
	"github.com/evcorehq/octane/pkg/runner"
)

// BenchmarkWrite writes each format for a run of about 500 stories, the size of
// the library.
func BenchmarkWrite(b *testing.B) {
	const (
		copies = 70
		frames = 10
	)

	result := testutil.Result()
	sample := result.Stories
	result.Stories = nil

	for number := range copies {
		for _, story := range sample {
			story.TestID = fmt.Sprintf("%s_%d", story.TestID, number)
			story.Trace = &runner.Trace{}

			for range frames {
				story.Trace.Frames = append(
					story.Trace.Frames,
					[]byte(`[2,"1","Heartbeat",{"customData":{"vendorId":"x"}}]`),
				)
			}

			result.Stories = append(result.Stories, story)
		}
	}

	b.Run("model", func(b *testing.B) {
		for b.Loop() {
			model.FromRunner(result, testutil.Options())
		}
	})

	rep := model.FromRunner(result, testutil.Options())

	for _, format := range report.Formats() {
		b.Run(format.Name, func(b *testing.B) {
			for b.Loop() {
				if err := format.Write(io.Discard, rep); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
