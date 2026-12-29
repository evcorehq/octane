// SPDX-License-Identifier: MIT

package runner

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/internal/redact"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// teardownLimit is the longest time that the Teardown of a story may take
// after the run was canceled.
const teardownLimit = 10 * time.Second

// Names of the sections of a story, as events give them. A scenario has its
// own name.
const (
	sectionBackground = "Background"
	sectionSetup      = "Setup"
	sectionTeardown   = "Teardown"
)

// storyRun executes one story and collects its findings.
type storyRun struct {
	state      *runnerState
	storyIdx   storyIndex
	version    api.OCPPVersion
	parameters map[string]string
	events     *storyEvents
	findings   []Finding
	// failure is the class of the first step that failed.
	failure Failure
	// established holds the ids of the prerequisites whose steps ran.
	established map[string]bool
	// isStuck tells that a step could not run against this CSMS (ADR 0026), so
	// the steps after it have no base.
	isStuck bool
}

// stepPlace says where a step is: in which section, and in which prerequisite
// when it is not a step of the story itself.
type stepPlace struct {
	section      string
	prerequisite string
	// declared holds the parameters that the story of the step declares.
	declared []string
}

// section is a list of steps that run one after another.
type section struct {
	name  string
	steps []ast.Step
}

// executeStory invokes the resolved keyword functions for each step
// in the story's Background, Setup, Scenarios, and Teardown sections.
// It returns a StoryResult whose Status is StatusPassed, StatusFailed, or
// StatusSkipped when a step cannot run against this CSMS (ADR 0026).
//
// The timing fields (StartedAt, FinishedAt) are set by the caller.
func executeStory(ctx context.Context, params execParams) StoryResult {
	cfg, node := params.cfg, params.storyNode

	state := newRunnerState(params.clk, cfg.CSMSEndpoint, cfg.Control, cfg.Security, cfg.Values)
	state.fleet = newStoryFleet(cfg.Fleet)

	if cfg.OwnStations {
		state.stationSuffix = stationSuffix(node.story.Meta.ID)
	}

	version := resolveOCPPVersion(node.story.Meta.Tags, cfg.OCPPVersion)
	events := &storyEvents{
		emitter: params.emitter,
		story:   node.planned(cfg),
		hide:    state.trace.hide,
	}
	state.trace.events = events

	params.emitter.emit(Event{Kind: EventStoryStarted, Story: events.story})

	run := &storyRun{
		state:      state,
		storyIdx:   params.storyIdx,
		version:    parseOCPPVersion(version),
		parameters: cfg.Parameters,
		events:     events,

		established: map[string]bool{},
	}
	status := run.allSections(ctx, node.story).status()

	// Close every connection the story left open, so the next story
	// can connect with the same station identity. The CSMS may free the
	// identity a little after the close handshake, so wait before the
	// next story connects.
	if state.closeStations() > 0 {
		_ = params.clk.Sleep(ctx, stationReleaseDelay)
	}

	state.stopFleet(ctx)

	result := StoryResult{
		TestID:      node.story.Meta.ID,
		ScopeKey:    node.scopeKey,
		OCPPVersion: version,
		Status:      status,
		Failure:     run.failure,
		CacheStatus: CacheMiss,
		Findings:    run.allFindings(),
	}

	if !cfg.NoTraceOnPass || result.Status != StatusPassed {
		result.Trace = state.trace.trace()
	}

	return result
}

// suffixBytes is how much of the hash of a story id a station identity has.
const suffixBytes = 4

// stationSuffix returns what the stations of a story add to their handle. It is
// the same in each run, and short, since a CSMS can limit the identity.
func stationSuffix(storyID string) string {
	sum := sha256.Sum256([]byte(storyID))

	return "-" + hex.EncodeToString(sum[:suffixBytes])
}

// allFindings returns the findings of the steps and the lines that keywords
// logged, without passwords.
func (r *storyRun) allFindings() []Finding {
	findings := r.findings
	for _, line := range r.state.logLines {
		findings = append(findings, Finding{Message: line, Severity: severityInfo})
	}

	for index := range findings {
		findings[index].Message = redact.Text(string(r.state.trace.hide.text([]byte(findings[index].Message))))
	}

	return findings
}

// allSections runs the prerequisites, Background, Setup, Scenarios, and
// Teardown in order. Teardown always runs even when a prior section fails
// (best-effort cleanup). A step that cannot run against this CSMS
// (ADR 0026) stops the story and ends it as skipped. The Timeout of the story
// is the limit for everything before the Teardown.
func (r *storyRun) allSections(ctx context.Context, storyAST *ast.Story) outcome {
	// Run prerequisite stories' non-teardown steps inline so that dependent
	// stories inherit runtime state (e.g., open WebSocket connections).
	limited, cancel := withStoryTimeout(ctx, storyAST.Meta.Timeout)
	defer cancel()

	result := r.prerequisites(limited, storyAST)
	if result == outcomePassed {
		result = r.mainSections(limited, storyAST)
	}

	if err := storyTimeout(limited); err != nil {
		result = outcomeFailed
		r.failure = cmp.Or(r.failure, FailureSetup)
		r.findings = append(r.findings, Finding{Message: err.Error(), Severity: severityError})
	}

	failure := r.failure
	r.teardown(ctx, storyAST)
	r.failure = failure // the Teardown does not decide the result

	return result
}

// storyTimeoutError says that a story took longer than its Timeout.
type storyTimeoutError struct {
	timeout time.Duration
}

// Error implements the error interface.
func (e storyTimeoutError) Error() string {
	return fmt.Sprintf("the story did not end within its Timeout of %s", e.timeout)
}

// withStoryTimeout returns a context that ends with a [storyTimeoutError] after
// timeout. A story without a Timeout has no limit of its own.
func withStoryTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout == 0 {
		return context.WithCancel(ctx)
	}

	return context.WithTimeoutCause(ctx, timeout, storyTimeoutError{timeout: timeout})
}

// storyTimeout returns the [storyTimeoutError] that ended ctx, or nil when ctx
// goes on or ended for another reason.
func storyTimeout(ctx context.Context) error {
	if timeout, ok := errors.AsType[storyTimeoutError](context.Cause(ctx)); ok {
		return timeout
	}

	return nil
}

// outcome is what running steps gives: every step passed, a step cannot
// run against this CSMS (ADR 0026), or a step failed. The order matters:
// a later value decides the story status over an earlier one.
type outcome int

const (
	outcomePassed outcome = iota
	outcomeNotSupported
	outcomeFailed
)

// outcomeStatus maps each outcome to the story status: a step that cannot
// run against this CSMS ends the story as skipped, not failed (ADR 0026).
var outcomeStatus = [...]Status{
	outcomePassed:       StatusPassed,
	outcomeNotSupported: StatusSkipped,
	outcomeFailed:       StatusFailed,
}

// status returns the story status for o.
func (o outcome) status() Status {
	return outcomeStatus[o]
}

// storySections returns the Background, Setup, and Scenario steps of
// storyAST, one element per section, in run order.
func storySections(storyAST *ast.Story) []section {
	sections := make([]section, 0, len(storyAST.Scenarios)+fixedSections)
	sections = append(sections,
		section{name: sectionBackground, steps: storyAST.Background},
		section{name: sectionSetup, steps: storyAST.Setup},
	)

	for _, scenario := range storyAST.Scenarios {
		sections = append(sections, section{name: scenario.Name, steps: scenario.Steps})
	}

	return sections
}

// mainSections runs the Background, Setup, and Scenario steps of
// storyAST. Every section runs even when an earlier one fails, so the
// report shows every failure. A step that cannot run against this CSMS
// stops the story, because the steps after it depend on it.
func (r *storyRun) mainSections(ctx context.Context, storyAST *ast.Story) outcome {
	result := outcomePassed

	for _, one := range storySections(storyAST) {
		place := stepPlace{section: one.name, declared: storyAST.Meta.Parameters}

		result = max(result, r.steps(ctx, one.steps, place))
		if r.isStuck {
			break
		}
	}

	return result
}

// teardown runs the Teardown steps of storyAST. Failures are recorded
// in findings but do not change the story status (best-effort cleanup). When
// the run is canceled, before or during the Teardown, it goes on for a short
// time, so that a stopped story leaves no open transaction at the CSMS.
func (r *storyRun) teardown(runCtx context.Context, storyAST *ast.Story) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(runCtx))
	defer cancel()

	stop := context.AfterFunc(runCtx, func() { time.AfterFunc(teardownLimit, cancel) })
	defer stop()

	place := stepPlace{section: sectionTeardown, declared: storyAST.Meta.Parameters}
	_ = r.steps(ctx, storyAST.Teardown, place)
}

// prerequisites runs the non-teardown steps of each prerequisite story
// inline within the current story's execution context. This allows dependent
// stories to inherit runtime state established by their prerequisites (e.g.,
// open WebSocket connections from a "connect to CSMS" step).
//
// Prerequisites are processed depth-first: if A depends on B which depends on
// C, running A inlines C then B then A (post-order). Teardown sections are NOT
// run for prerequisites — only the outermost story's Teardown runs.
//
// It returns the first outcome that is not outcomePassed, in which case the
// caller does not run the main story's own steps.
func (r *storyRun) prerequisites(ctx context.Context, storyAST *ast.Story) outcome {
	for _, dep := range storyAST.Meta.Depends {
		result := r.prerequisite(ctx, dep.ID)
		if result != outcomePassed {
			return result
		}
	}

	return outcomePassed
}

// prerequisite runs the prerequisites of the story depID, then its
// Background, Setup, and Scenario steps. It stops at the first section
// that does not pass. A prerequisite that several stories share runs once.
func (r *storyRun) prerequisite(ctx context.Context, depID string) outcome {
	storyAST, ok := r.storyIdx[depID]
	if !ok || r.established[depID] {
		return outcomePassed
	}

	r.established[depID] = true

	result := r.prerequisites(ctx, storyAST)
	if result != outcomePassed {
		return result
	}

	for _, one := range storySections(storyAST) {
		place := stepPlace{section: one.name, prerequisite: depID, declared: storyAST.Meta.Parameters}

		result = r.steps(ctx, one.steps, place)
		if result != outcomePassed {
			return result
		}
	}

	return outcomePassed
}

// steps invokes the keyword function for each step in steps. A failed
// step does not stop the others. A step that cannot run against this CSMS
// (its error wraps [api.ErrNotSupported]) stops the run of steps. So does the
// end of the run: the steps that did not run prove nothing, so the outcome is
// not a pass (see stoppedResult).
func (r *storyRun) steps(ctx context.Context, steps []ast.Step, place stepPlace) outcome {
	result := outcomePassed

	for _, step := range steps {
		if ctx.Err() != nil {
			return outcomeFailed
		}

		one := r.step(ctx, step, place)
		result = max(result, one)

		if one == outcomeNotSupported {
			r.isStuck = true

			break
		}
	}

	return result
}

// step runs one step, and records and reports how it ended.
func (r *storyRun) step(ctx context.Context, step ast.Step, place stepPlace) outcome {
	text, err := bindStepParameters(step.Text, place.declared, r.parameters)
	if err != nil {
		text, err = step.Text, fmt.Errorf("%w: %w", api.ErrSetup, err)
	}

	r.events.step(place, step, text, 0, nil, nil)

	var enforced []string
	if err == nil {
		enforced, err = r.invoke(ctx, text, step.Requirements)
	}

	if err != nil && ctx.Err() != nil {
		// The Timeout or the end of the run ended the step, so the error says nothing about the CSMS.
		err = fmt.Errorf("%w: %w", api.ErrSetup, err)
	}

	broken := brokenRequirements(enforced, err)
	result := outcomeOf(err)
	r.record(text, result, err, broken)
	r.events.step(place, step, text, result.status(), err, broken)

	return result
}

// invoke resolves the keyword for text and calls it. It returns the
// requirements that the step enforces: the ones that the story names, or else
// the one of the keyword.
func (r *storyRun) invoke(ctx context.Context, text string, named []string) ([]string, error) {
	match, err := registry.Resolve(text, r.version)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", api.ErrSetup, err)
	}

	if len(named) == 0 && match.Keyword.Requirement != "" {
		named = []string{match.Keyword.Requirement}
	}

	return named, match.Keyword.Func(ctx, r.state, match.Args)
}

// brokenRequirements returns the requirements that the CSMS broke when a step
// that enforces the requirements enforced ended with err (ADR 0042). A keyword
// that knows the broken rule wins. A wrong setup breaks no requirement, and
// neither does a step that an earlier failure left without anything to check.
func brokenRequirements(enforced []string, err error) []string {
	_, isMissing := errors.AsType[api.MissingStepError](err)
	if outcomeOf(err) != outcomeFailed || errors.Is(err, api.ErrSetup) || isMissing {
		return nil
	}

	if broken := api.BrokenRequirements(err); len(broken) > 0 {
		return broken
	}

	return enforced
}

// outcomeOf returns the outcome of a step that ended with err.
func outcomeOf(err error) outcome {
	switch {
	case err == nil:
		return outcomePassed
	case errors.Is(err, api.ErrNotSupported):
		return outcomeNotSupported
	default:
		return outcomeFailed
	}
}

// record adds a finding for a step that did not pass.
func (r *storyRun) record(text string, result outcome, err error, broken []string) {
	if result == outcomePassed {
		return
	}

	if result == outcomeNotSupported {
		r.findings = append(r.findings, Finding{
			Message:      fmt.Sprintf("step %q: %v: %v", text, api.ErrNotSupported, err),
			Severity:     severityWarning,
			Requirements: broken,
		})

		return
	}

	if r.failure == "" {
		r.failure = FailureWire

		// No step failed before this one, so an earlier step is not there.
		_, isMissing := errors.AsType[api.MissingStepError](err)
		if isMissing || errors.Is(err, api.ErrSetup) {
			r.failure = FailureSetup
		}
	}

	reason := err.Error()
	if len(broken) > 0 {
		reason = strings.Join(broken, ", ") + ": " + reason
	}

	r.findings = append(r.findings, Finding{
		Message:      fmt.Sprintf("step %q: %s", text, reason),
		Severity:     severityError,
		Requirements: broken,
	})
}

// bindStepParameters returns stepText with the values of the declared
// parameters in it.
func bindStepParameters(
	stepText string,
	declaredParams []string,
	parameters map[string]string,
) (string, error) {
	bound := stepText

	for _, name := range declaredParams {
		placeholder := "{" + name + "}"
		if !strings.Contains(bound, placeholder) {
			continue
		}

		value, ok := parameters[name]
		if !ok {
			return "", fmt.Errorf("missing story parameter %q", name)
		}

		bound = strings.ReplaceAll(bound, placeholder, value)
	}

	return bound, nil
}
