// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package tui

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/evcorehq/octane/pkg/runner"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// testScore is a score with a line that is much longer than the window.
var testScore = "OCPP 1.6   677   grade C\n\n  AREA  SCORE\n\nNot proven: " + strings.Repeat("story_id, ", 200) + "\n"

// harness drives a model as a terminal does.
type harness struct {
	t     *testing.T
	model *Model
	// requests are the runs that the model asked for.
	requests []Request
	copied   []string
	hasQuit  bool
	// skips stands for the file with the recorded skips, and skipErr for its
	// failure.
	skips   map[string]runner.Skip
	skipErr error
	// trendErr is the failure of the chart.
	trendErr error
}

// skip and execute stand for the program that keeps the recorded skips.
func (h *harness) skip(ids []string, reason string) (map[string]runner.Skip, error) {
	h.skips = maps.Clone(h.skips)
	for _, id := range ids {
		h.skips[id] = runner.Skip{Reason: reason, By: "Ana"}
	}

	return h.skips, h.skipErr
}

func (h *harness) unskip(ids []string) (map[string]runner.Skip, error) {
	h.skips = maps.Clone(h.skips)
	for _, id := range ids {
		delete(h.skips, id)
	}

	return h.skips, h.skipErr
}

// story returns a story with one step in each of two sections.
func story(id, version, section string, tags []string, needs ...string) runner.SelectedStory {
	depends := make([]ast.Dependency, len(needs))
	for index, need := range needs {
		depends[index] = ast.Dependency{ID: need}
	}

	return runner.SelectedStory{
		Story: &ast.Story{
			Path: id + ".story",
			Meta: ast.Meta{
				ID: id, Name: "Purpose of " + id, SpecRef: &section, Tags: tags, Depends: depends,
			},
			Scenarios: []ast.Scenario{{Name: "Main part", Steps: []ast.Step{
				{Kind: ast.StepWhen, Text: "the station boots"},
				{Kind: ast.StepThen, Text: "the CSMS accepts it"},
			}}},
			Teardown: []ast.Step{{Kind: ast.StepAction, Text: "Disconnect"}},
		},
		OCPPVersion: version,
	}
}

func testStories() []runner.SelectedStory {
	return []runner.SelectedStory{
		story("boot_accepted", "1.6", "4.2 BootNotification", []string{"boot"}),
		story("reset_hard", "1.6", "5.14 Reset", []string{"boot", "reset"}, "boot_accepted"),
		story("reserve_now", "2.1", "H01 Reservation", []string{"reservation"}),
	}
}

// newHarness returns a model of 120 by 40 cells. run stands for the runner.
func newHarness(t *testing.T, run func(context.Context, func(runner.Event)) error) *harness {
	t.Helper()

	made := &harness{t: t, skips: map[string]runner.Skip{}}
	made.model = NewModel(t.Context(), Config{
		Stories:  testStories(),
		Endpoint: "ws://csms.example",
		Run: func(ctx context.Context, request Request, observe func(runner.Event)) (string, error) {
			made.requests = append(made.requests, request)

			return "reports/r1", run(ctx, observe)
		},
		Skip:    made.skip,
		Unskip:  made.unskip,
		Command: func(request Request) string { return fmt.Sprint("octane run ", request.Filter) },
		Reports: func() ([]string, error) { return []string{"reports/r2", "reports/r1"}, nil },
		Open:    testReport,
		Score: func(path string) (string, error) {
			if path != "reports/r2" {
				return "", errors.New("no score of " + path)
			}

			return testScore, nil
		},
		Trend: func(width int) (string, error) {
			return fmt.Sprintf("OCPP 1.6, %d cells\n██▓▒░·  677 C\n", width), made.trendErr
		},
	})

	// A cursor that blinks would make every key of a field wait.
	for _, field := range []*textinput.Model{&made.model.search, &made.model.reason} {
		styles := field.Styles()
		styles.Cursor.Blink = false
		field.SetStyles(styles)
	}

	made.send(tea.WindowSizeMsg{Width: 120, Height: 40})

	return made
}

// testReport is a report in which one story failed.
func testReport(path string) (Report, error) {
	if path != "reports/r2" {
		return Report{}, errors.New("no report at " + path)
	}

	return Report{Path: path, StartedAt: time.Unix(0, 0), FinishedAt: time.Unix(9, 0), Stories: []runner.StoryResult{
		{
			TestID: "boot_accepted", OCPPVersion: "1.6", Status: runner.StatusFailed,
			Findings: []runner.Finding{{Severity: "error", Message: `step "the CSMS accepts it": no answer in 30s`}},
			Trace:    &runner.Trace{Frames: [][]byte{[]byte(`[2,"1","BootNotification",{"chargePointModel":"X"}]`)}},
		},
		{TestID: "reset_hard", OCPPVersion: "1.6", Status: runner.StatusSkipped, Cause: "boot_accepted"},
	}}, nil
}

// send gives a message to the model, and does what it asks for.
func (h *harness) send(msg tea.Msg) {
	h.t.Helper()

	_, cmd := h.model.Update(msg)
	h.do(cmd)
}

// do runs a command. The messages of the clock and the cursor are dropped, so
// a test never waits for them.
func (h *harness) do(cmd tea.Cmd) {
	h.t.Helper()

	if cmd == nil {
		return
	}

	msg := cmd()

	switch msg := msg.(type) {
	case tea.BatchMsg:
		for _, one := range msg {
			h.do(one)
		}
	case tea.QuitMsg:
		h.hasQuit = true
	case eventsMsg, endMsg, trendMsg:
		h.send(msg)
	default:
		if text := fmt.Sprintf("%T", msg); strings.Contains(text, "lipboard") {
			h.copied = append(h.copied, fmt.Sprint(msg))
		}
	}
}

// press gives keys to the model, each by its name.
func (h *harness) press(names ...string) {
	h.t.Helper()

	codes := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "space": tea.KeySpace, "tab": tea.KeyTab, "down": tea.KeyDown,
	}

	for _, name := range names {
		if name == "ctrl+c" {
			h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
		} else if code, isNamed := codes[name]; isNamed {
			h.send(tea.KeyPressMsg{Code: code})
		} else {
			h.send(tea.KeyPressMsg{Code: []rune(name)[0], Text: name})
		}
	}
}

// screen returns the screen without colors.
func (h *harness) screen() string { return ansi.Strip(h.model.render()) }

// shows fails the test when the screen lacks one of the texts.
func (h *harness) shows(texts ...string) {
	h.t.Helper()

	screen := h.screen()
	for _, text := range texts {
		if !strings.Contains(screen, text) {
			h.t.Errorf("no %q on the screen:\n%s", text, screen)
		}
	}
}

// lacks fails the test when the screen has one of the texts.
func (h *harness) lacks(texts ...string) {
	h.t.Helper()

	screen := h.screen()
	for _, text := range texts {
		if strings.Contains(screen, text) {
			h.t.Errorf("%q is on the screen:\n%s", text, screen)
		}
	}
}

// play gives the events of a run in which boot_accepted fails, and reset_hard
// is skipped because of it.
func play(_ context.Context, observe func(runner.Event)) error {
	boot := runner.PlannedStory{TestID: "boot_accepted", OCPPVersion: "1.6"}
	reset := runner.PlannedStory{TestID: "reset_hard", OCPPVersion: "1.6"}
	at := time.Unix(100, 0)
	step := runner.StepEvent{Kind: "When", Text: "the station boots", Section: "Main part"}

	observe(runner.Event{Kind: runner.EventRunStarted, Planned: []runner.PlannedStory{boot, reset}})
	observe(runner.Event{Kind: runner.EventStoryStarted, Story: boot, Time: at})
	observe(runner.Event{Kind: runner.EventStepStarted, Story: boot, Step: &step})
	observe(runner.Event{Kind: runner.EventMessage, Story: boot, Message: &runner.MessageEvent{
		Station: "CP01", Text: []byte(`[2,"7","BootNotification",{"chargePointModel":"X"}]`),
	}})
	observe(runner.Event{Kind: runner.EventMessage, Story: boot, Message: &runner.MessageEvent{
		Station: "CP01", IsReceived: true, Text: []byte(`[3,"7",{"status":"Rejected"}]`),
	}})

	ended := step
	ended.Status, ended.Error = runner.StatusFailed, "status is Rejected"
	ended.Requirements = []string{"B03.FR.02"}

	observe(runner.Event{Kind: runner.EventStepFinished, Story: boot, Step: &ended})
	observe(runner.Event{Kind: runner.EventStoryFinished, Story: boot, Result: &runner.StoryResult{
		Status: runner.StatusFailed, StartedAt: at, FinishedAt: at.Add(2 * time.Second),
		Findings: []runner.Finding{
			{Severity: "error", Message: `step "the station boots": status is Rejected`},
			{Severity: "info", Message: "operator step logged"},
		},
	}})
	observe(runner.Event{Kind: runner.EventStoryFinished, Story: reset, Result: &runner.StoryResult{
		Status: runner.StatusSkipped, Cause: "boot_accepted",
	}})
	observe(runner.Event{Kind: runner.EventRunFinished, Summary: &runner.Summary{Total: 2, Failed: 1, Skipped: 1}})

	return nil
}

func TestModel_FirstScreen(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.shows("3 stories", "ws://csms.example", "▸  · boot_accepted", "reserve_now", "Nothing ran yet",
		"Purpose of boot_accepted", "4.2 BootNotification", "Main part", "When  the station boots", "Disconnect")
}

func TestModel_RunShowsResults(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("R")

	h.shows("✗ 1 failed", "○ 1 skipped", "2 of 2", "reports/r1", "Ended",
		"✗ failed", "B03.FR.02: status is Rejected", "○ 1 story skipped because of this one",
		"CP01", "> BootNotification", "< BootNotification", `{"status":"Rejected"}`,
		"Notes", "operator step logged", "[3] Failures")

	if len(h.requests) != 1 || !h.requests[0].Filter.IsZero() {
		t.Errorf("requests %+v, want one for all stories", h.requests)
	}

	// The story that was skipped names the one that it needs.
	h.press("j")
	h.shows("needs boot_accepted, which did not pass", "✗ boot_accepted")

	h.press("F")

	if got := h.requests[1].Filter.IDs; !slices.Equal(got, []string{"boot_accepted", "reset_hard"}) {
		t.Errorf("run again %v", got)
	}
}

func TestModel_MarkAndRun(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("r")
	h.press("G", "space", "g", "space")
	h.shows("run 2 marked")
	h.press("C", "r", "y")

	want := []Request{
		{Filter: runner.Filter{IDs: []string{"boot_accepted"}}},
		{Filter: runner.Filter{IDs: []string{"boot_accepted", "reserve_now"}}, NoCache: true},
	}
	if fmt.Sprint(h.requests) != fmt.Sprint(want) {
		t.Errorf("requests %+v, want %+v", h.requests, want)
	}

	if len(h.copied) != 1 || !strings.Contains(h.copied[0], "boot_accepted reserve_now") {
		t.Errorf("copied %q", h.copied)
	}

	h.press("esc", "a")

	if len(h.model.marked) != 3 {
		t.Errorf("marked %v, want all", h.model.marked)
	}
}

func TestModel_Search(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("/", "r", "e", "s", "e", "t", "enter")
	h.shows("1 of 3: reset", "▸  · reset_hard")
	h.lacks("reserve_now")

	h.press("R")

	if got := h.requests[0].Filter.Words; !slices.Equal(got, []string{"reset"}) {
		t.Errorf("words %q", got)
	}

	h.press("/", "z", "z")
	h.shows("No story matches the filter.")
	h.press("enter", "R")
	h.shows("✗ no story matches the filter")
	h.press("c")
	h.shows("reserve_now")
}

// The highlighted story is the one that a key acts on, also after the list
// became longer.
func TestModel_ClearFilterKeepsStory(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("/", "r", "e", "s", "e", "r", "v", "e", "enter", "c")
	h.shows("▸  · reserve_now")
	h.press("r")

	if got := h.requests[0].Filter.IDs; !slices.Equal(got, []string{"reserve_now"}) {
		t.Errorf("ran %q", got)
	}
}

// A story without a version runs in the version of the filter, so the list of each
// version has it.
func TestModel_FilterKeepsStoryOfAnyVersion(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.model.cfg.Stories[1].AnyVersion = true
	h.model.request.OCPPVersion = "2.1"
	h.model.refilter()
	h.send(tea.FocusMsg{})
	h.shows("2 of 3: 2.1", "reset_hard", "reserve_now")

	h.press("r")

	if got := h.requests[0]; got.OCPPVersion != "2.1" || !slices.Equal(got.Filter.IDs, []string{"reset_hard"}) {
		t.Errorf("request %+v, want reset_hard in OCPP 2.1", got)
	}

	if got := h.model.only([]string{"boot_accepted"}).OCPPVersion; got != allVersions {
		t.Errorf("version %q for a story of OCPP 1.6, want none", got)
	}
}

// New colors do not move the cursor.
func TestModel_ColorsKeepStory(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("2", "G")
	h.send(tea.BackgroundColorMsg{Color: color.White})
	h.shows("▸  · reserve_now", "Purpose of reserve_now")
}

// A key does not act on a story that the filter hides.
func TestModel_HiddenStoryIsNotSelected(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("/", "z", "z", "enter", "r")

	if len(h.requests) != 0 {
		t.Errorf("ran %q", h.requests[0].Filter.IDs)
	}

	h.shows("✗ no story is selected", "No story is selected.")
}

func TestModel_FilterForm(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("f")
	h.shows("Section or use case", "□ boot (2)")

	form := h.model.form
	form.specs, form.version, form.tags = "H", "2.1", []string{"reservation"}

	h.press("esc")
	h.lacks("Section or use case")

	h.press("f")

	form = h.model.form
	form.specs, form.version, form.tags = "H", "2.1", []string{"reservation"}
	form.State = huh.StateCompleted

	h.send(tea.FocusMsg{})
	h.shows("1 of 3: #reservation §H 2.1", "reserve_now")
	h.lacks("reset_hard")
}

func TestModel_Panes(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("R", "g")

	for _, step := range []struct {
		key  string
		want pane
	}{
		{"1", runPane},
		{"l", storiesPane},
		{"tab", failuresPane},
		{"enter", stepsPane},
		{"l", messagesPane},
		{"l", runPane},
		{"h", messagesPane},
		{"esc", runPane},
		{"2", storiesPane},
	} {
		h.press(step.key)

		if h.model.focus != step.want {
			t.Errorf("%s goes to %d, want %d", step.key, h.model.focus, step.want)
		}
	}

	// The list has its own cursor, apart from the one of the failures.
	h.press("2", "G", "3")
	h.shows("Purpose of boot_accepted")
	h.press("2")
	h.shows("Purpose of reserve_now")

	h.press("z")
	h.lacks("[1] Run")
	h.press("esc")
	h.shows("[1] Run")
}

func TestModel_OpenMessage(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("R", "g", "4", "enter")
	h.shows("BootNotification, CALLRESULT", `"status": "Rejected"`)
	h.press("y", "esc")
	h.lacks("CALLRESULT")

	if len(h.copied) != 1 || !strings.Contains(h.copied[0], "Rejected") {
		t.Errorf("copied %q", h.copied)
	}
}

func TestModel_Mouse(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)

	row := slices.IndexFunc(strings.Split(h.screen(), "\n"), func(line string) bool {
		return strings.Contains(line, "· reset_hard")
	})
	click := tea.MouseClickMsg{X: 10, Y: row, Button: tea.MouseLeft}
	h.send(click)
	h.shows("▸  · reset_hard", "Purpose of reset_hard")

	// A second click opens it.
	h.send(click)

	if h.model.focus != stepsPane {
		t.Errorf("focus %d, want the steps", h.model.focus)
	}

	h.send(tea.MouseWheelMsg{X: 10, Y: row, Button: tea.MouseWheelDown})
	h.shows("▸  · reserve_now")

	h.send(tea.MouseClickMsg{X: 5, Y: 39, Button: tea.MouseLeft})
	h.shows("run all stories of the list")
	h.send(tea.MouseClickMsg{X: 0, Y: 5, Button: tea.MouseLeft})
	h.lacks("run all stories of the list, or")
}

func TestModel_Reports(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("o")
	h.shows("Reports, the last run first", "r2", "r1")
	h.press("enter")
	h.shows("Earlier run", "✗ 1 failed", "no answer in 30s", "A report has no steps",
		`step "the CSMS accepts it": no answer in 30s`, "· BootNotification")

	h.press("o", "j", "enter")
	h.shows("✗ no report at reports/r1")
}

func TestModel_Score(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("S")
	h.shows("✗ no report yet")

	h.press("o", "enter", "S")
	h.shows("Score", "OCPP 1.6   677   grade C", "  AREA  SCORE", "Not proven: story_id", "y copies")
	h.press("y")
	h.shows("copied the score")

	if !slices.Equal(h.copied, []string{testScore}) {
		t.Errorf("copied %q, want %q", h.copied, testScore)
	}

	h.press("esc", "R", "S")
	h.shows("✗ no score of reports/r1")
}

func TestModel_Trend(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("t")
	h.shows("Trend", "OCPP 1.6, 72 cells", "██▓▒░·  677 C", "y copies")
	h.press("y")
	h.shows("copied the trend")

	if want := []string{"OCPP 1.6, 72 cells\n██▓▒░·  677 C\n"}; !slices.Equal(h.copied, want) {
		t.Errorf("copied %q, want %q", h.copied, want)
	}

	h.press("esc")
	h.lacks("72 cells")

	h.trendErr = errors.New("no report")
	h.press("t")
	h.shows("✗ no report")
}

// The chart does not close what the user opened while it was read.
func TestModel_TrendWaits(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("?")
	h.send(trendMsg{text: "72 cells"})
	h.shows("all keys", "the trend is ready: press t")
	h.lacks("72 cells")
}

// waitForStop gives the events of a run whose story goes on until it is
// stopped.
func waitForStop(ctx context.Context, observe func(runner.Event)) {
	boot := runner.PlannedStory{TestID: "boot_accepted", OCPPVersion: "1.6"}

	observe(runner.Event{Kind: runner.EventRunStarted, Planned: []runner.PlannedStory{boot}})
	observe(runner.Event{Kind: runner.EventStoryStarted, Story: boot, Time: time.Now()})
	<-ctx.Done()
	observe(runner.Event{Kind: runner.EventStoryFinished, Story: boot, Result: &runner.StoryResult{
		Status: runner.StatusSkipped,
	}})
}

func TestModel_StopAndQuit(t *testing.T) {
	t.Parallel()

	h := newHarness(t, func(ctx context.Context, observe func(runner.Event)) error {
		waitForStop(ctx, observe)

		return nil
	})

	// The first command of the run is the clock of the spinner.
	batch, isBatch := h.model.start(Request{})().(tea.BatchMsg)
	if !isBatch {
		t.Fatal("the run did not start")
	}

	next := batch[1]
	for one := h.model.records["boot_accepted"]; one == nil || one.state != stateRunning; {
		_, next = h.model.Update(next())
		one = h.model.records["boot_accepted"]
	}

	h.shows("Running", "1 running", "0 of 1")
	h.press("r")
	h.shows("a run goes on")
	h.press("q")
	h.shows("Stop the run and quit?")
	h.press("n")

	if h.hasQuit {
		t.Fatal("the program ended after the answer no")
	}

	h.press("ctrl+c")
	h.shows("Stopping")

	if h.hasQuit {
		t.Fatal("the program did not wait for the end of the run")
	}

	h.do(next)

	if !h.hasQuit {
		t.Error("the program did not end after the run")
	}
}

func TestModel_CannotRun(t *testing.T) {
	t.Parallel()

	h := newHarness(t, func(context.Context, func(runner.Event)) error { return errors.New("no cache\ndirectory") })
	h.press("R")
	h.shows("✗ no cache directory")
	h.press("F")
	h.shows("✗ no story failed")

	h.model.cfg.Endpoint = ""
	h.press("r")
	h.shows("no CSMS, only reading", "start octane tui with --csms-endpoint")
	h.press("q")

	if !h.hasQuit || len(h.requests) != 1 {
		t.Errorf("quit %v, requests %v", h.hasQuit, h.requests)
	}
}

func TestModel_SmallTerminal(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("R", "g")
	h.send(tea.WindowSizeMsg{Width: 80, Height: 24})

	for index, line := range strings.Split(h.screen(), "\n") {
		if width := ansi.StringWidth(line); width != 80 {
			t.Errorf("line %d has %d cells: %q", index, width, line)
		}
	}

	h.send(tea.WindowSizeMsg{Width: 60, Height: 20})
	h.shows("Make the terminal 80 by 24")
}

// While a story runs, its last step stays in view, until the user scrolls.
func TestModel_StepsFollowTheRun(t *testing.T) {
	t.Parallel()

	h := newHarness(t, func(_ context.Context, observe func(runner.Event)) error {
		boot := runner.PlannedStory{TestID: "boot_accepted", OCPPVersion: "1.6"}

		observe(runner.Event{Kind: runner.EventRunStarted, Planned: []runner.PlannedStory{boot}})
		observe(runner.Event{Kind: runner.EventStoryStarted, Story: boot, Time: time.Now()})

		for number := range 60 {
			observe(runner.Event{Kind: runner.EventStepStarted, Story: boot, Step: &runner.StepEvent{
				Kind: "When", Text: fmt.Sprintf("step number %d", number),
			}})
		}

		return nil
	})

	batch, isBatch := h.model.start(Request{})().(tea.BatchMsg)
	if !isBatch {
		t.Fatal("the run did not start")
	}

	next := batch[1]
	for one := h.model.records["boot_accepted"]; one == nil || len(one.steps) < 60; {
		_, next = h.model.Update(next())
		one = h.model.records["boot_accepted"]
	}

	h.shows("step number 59")
	h.press("0", "g")
	h.shows("step number 0")
	h.lacks("step number 59")

	if h.model.isFollowing {
		t.Error("the screen would leave a story that the user reads")
	}

	h.press("1")

	if !h.model.isFollowing {
		t.Error("the Run pane does not follow the run")
	}

	h.shows("step number 59")
}

// Space marks the story that is selected, also when it stands in another pane.
func TestModel_MarkFailure(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("r", "2", "G", "3") // the cursor of the list is on reserve_now
	h.press("space")

	if len(h.model.marked) != 1 || !h.model.marked["boot_accepted"] {
		t.Errorf("marked %v, want boot_accepted", h.model.marked)
	}
}

// The cursor of the failures stands on the selected story.
func TestModel_FailuresKeepStory(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)

	failed := runner.StatusFailed
	for _, id := range []string{"boot_accepted", "reset_hard"} {
		h.model.records[id] = fromResult(&runner.StoryResult{TestID: id, Status: failed})
		h.model.last.ids = append(h.model.last.ids, id)
	}

	h.model.follow("reset_hard")
	h.send(tea.WindowSizeMsg{Width: 120, Height: 40})
	h.press("3")

	if h.model.selected != "reset_hard" {
		t.Errorf("selected %s, want reset_hard", h.model.selected)
	}
}

// A story in two scopes shows the messages and the reason of both.
func TestModel_ReportWithScopes(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.model.cfg.Open = func(path string) (Report, error) {
		report, err := testReport("reports/r2")
		second := report.Stories[0]
		second.Trace = &runner.Trace{Frames: [][]byte{[]byte(`[2,"2","Heartbeat",{}]`)}}
		third := runner.StoryResult{TestID: "boot_accepted", Status: runner.StatusSkipped, Cause: "reset_hard"}
		report.Stories = append(report.Stories, second, third)
		report.Path = path

		return report, err
	}

	h.press("o", "enter")
	h.shows("BootNotification", "Heartbeat", "no answer in 30s")
	h.lacks("needs reset_hard")
}
