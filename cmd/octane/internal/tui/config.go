// SPDX-License-Identifier: MIT

package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/evcorehq/octane/pkg/runner"
)

// Request says which stories to run.
type Request struct {
	// Filter selects the stories.
	Filter runner.Filter

	// OCPPVersion limits the run to one version. Empty means all versions.
	OCPPVersion string

	// NoCache runs every story, also one with a stored result.
	NoCache bool

	// Skips holds the recorded skips. These stories do not run, and fail. The
	// interface never changes this map.
	Skips map[string]runner.Skip
}

// Report is the report of an earlier run.
type Report struct {
	// Path is the directory or the file of the report.
	Path string

	// StartedAt and FinishedAt are the times of the run.
	StartedAt, FinishedAt time.Time

	// Stories holds the results. A report has no steps.
	Stories []runner.StoryResult
}

// Config is what the interface works with.
type Config struct {
	// Stories are all stories, in the order of the list.
	Stories []runner.SelectedStory

	// Start holds the filter, the version and the cache setting at the start.
	Start Request

	// Skips holds the recorded skips at the start, by story id.
	Skips map[string]runner.Skip

	// Skip records that stories are not to run, and Execute that they are. Both
	// return all recorded skips, in a new map.
	Skip    func(ids []string, reason string) (map[string]runner.Skip, error)
	Execute func(ids []string) (map[string]runner.Skip, error)

	// Endpoint is the address of the CSMS. Without one nothing can run.
	Endpoint string

	// Run runs stories, gives every event to observe, and writes the reports.
	// It returns the directory of the reports.
	Run func(ctx context.Context, request Request, observe func(runner.Event)) (string, error)

	// Command returns the command that does the same as a request.
	Command func(request Request) string

	// Reports returns the paths of the earlier reports, the last one first.
	Reports func() ([]string, error)

	// Open reads the report at a path.
	Open func(path string) (Report, error)

	// Score returns the score of the CSMS from the report at a path, as text.
	Score func(path string) (string, error)

	// Trend returns the chart of the earlier runs, as text of at most width
	// cells.
	Trend func(width int) (string, error)

	// Report is the path of the report to show at the start, or empty.
	Report string
}

// Run shows the interface until the user quits or ctx ends. A run that still
// goes on is stopped, and Run waits for its end.
func Run(ctx context.Context, cfg Config, in io.Reader, out io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	model := NewModel(ctx, cfg)

	_, err := tea.NewProgram(model,
		tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out),
		tea.WithoutSignalHandler(),
	).Run()

	model.close()

	if err != nil && !errors.Is(err, tea.ErrProgramKilled) {
		return fmt.Errorf("terminal interface: %w", err)
	}

	return nil
}
