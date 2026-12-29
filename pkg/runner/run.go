// SPDX-License-Identifier: MIT

package runner

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/evcorehq/octane/pkg/cache"
	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/runner/internal/dag"
	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// defaultLockTimeout is the lock acquisition timeout used when
// Config.LockTimeout is zero (ADR 0019 -"Lock timeout
// and fast-fail").
const defaultLockTimeout = 60 * time.Second

// errStationNotRegistered is returned when a station handle is not registered.
var errStationNotRegistered = api.MissingStepError("runner: station not registered")

// errUnknownVersion is returned for a Config.OCPPVersion that OCTANE has no
// keywords for.
var errUnknownVersion = errors.New("unknown OCPP version, want 1.6, 2.0.1 or 2.1")

// stationReleaseDelay is how long the runner waits after it closes a
// story's stations, before the next story starts. A CSMS can free a
// station identity a little after the WebSocket close handshake ends:
// CitrineOS v2.1.0 does it about 40 ms later and refuses a new
// connection for that identity until then (HTTP 401). One second covers
// that with a wide margin and stays short next to a story's run time.
const stationReleaseDelay = time.Second

// severityError is the report finding severity for execution errors.
const severityError = "error"

// severityWarning is the severity of the finding for a step that cannot
// run against this CSMS (ADR 0026): it is not a conformance failure.
const severityWarning = "warning"

// severityInfo is the severity of a line that a keyword logged.
const severityInfo = "info"

// fixedSections is the number of sections every story has besides its
// scenarios: Background and Setup.
const fixedSections = 2

// runnerState implements api.State for use by keyword functions
// during story execution. It wraps the station registry and the
// deterministic clock injected by the runner.
type runnerState struct {
	// mu protects stations, stash, and logLines from concurrent
	// modification. Keywords may be invoked from multiple goroutines.
	mu sync.Mutex

	// stations maps station handle → api.Station instance.
	stations map[string]api.Station

	// replaced holds the connections whose station connected again.
	replaced []api.Station

	// clk is the deterministic clock injected by the runner.
	clk clock.Clock

	// stash is the per-story key–value scratch space consumed by
	// api.State.Stash and api.State.Pop.
	stash map[string]any

	// logLines accumulates log output from api.State.Logf.
	logLines []string

	// csmsBaseURL is the base WebSocket URL of the CSMS under test,
	// sourced from Config.CSMSEndpoint. Exposed via CSMSBaseURL() to
	// lifecycle domain keywords.
	csmsBaseURL string

	// stationSuffix makes the identity of a station its own in this story
	// (ADR 0046). It is empty when the stories share their stations.
	stationSuffix string

	// control is the control contract client (ADR 0021), or nil when
	// no control endpoint is configured.
	control api.Controller

	// security holds the settings for security profiles (ADR 0027).
	security api.Security

	// values holds the values of the run (ADR 0031).
	values map[string]json.RawMessage

	// fleet is the fleet server of this story (ADR 0032), or nil.
	fleet *storyFleet

	// trace records the frames that the story sends and reads on every
	// station, in wire order.
	trace *traceRecorder
}

// newRunnerState creates a fresh runnerState backed by the given
// clock and CSMS base URL. The clock must be non-nil; use clock.Real()
// in production. csmsBaseURL may be empty if no CSMS endpoint is
// configured (lifecycle keywords will return a descriptive error).
func newRunnerState(
	clk clock.Clock,
	csmsBaseURL string,
	control api.Controller,
	security api.Security,
	values map[string]json.RawMessage,
) *runnerState {
	return &runnerState{
		stations:    make(map[string]api.Station),
		clk:         clk,
		stash:       make(map[string]any),
		csmsBaseURL: csmsBaseURL,
		control:     control,
		security:    security,
		values:      values,
		trace:       &traceRecorder{hide: newRedactor(security)},
	}
}

// Station implements api.State.
func (rs *runnerState) Station(handle string) (api.StationValue, error) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	station, ok := rs.stations[handle]
	if !ok {
		return api.StationValue{}, fmt.Errorf(
			"runner: station %q: %w",
			handle,
			errStationNotRegistered,
		)
	}

	return api.StationValue{Station: station}, nil
}

// RegisterStation implements api.State. The runner records every frame
// that the story sends or reads on the station, for the story's trace. An
// earlier connection of the station stays open until the story ends, because the
// story can test what the CSMS does with it.
func (rs *runnerState) RegisterStation(handle string, station api.Station) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	if earlier, ok := rs.stations[handle]; ok {
		rs.replaced = append(rs.replaced, earlier)
	}

	rs.stations[handle] = tracedStation{Station: station, handle: handle, trace: rs.trace}
}

// closeStations closes every registered station and forgets it. The
// runner calls it when a story ends, after Teardown. A CSMS may refuse
// a new connection for a station identity that still has one open, so
// a connection left open would fail the next story that uses the same
// station. Close errors are ignored: the story result is already set.
// It returns the number of stations it closed.
func (rs *runnerState) closeStations() int {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	closed := len(rs.stations)

	for _, station := range rs.replaced {
		_ = station.Close()
	}

	rs.replaced = nil

	for handle, station := range rs.stations {
		_ = station.Close()

		delete(rs.stations, handle)
	}

	return closed
}

// Now implements api.State. It delegates to the injected clock so
// that the runner satisfies constitution principle IV (no direct
// calls to time.Now in keyword/runner code).
func (rs *runnerState) Now() time.Time {
	return rs.clk.Now()
}

// Sleep implements api.State. It delegates to the injected clock.
func (rs *runnerState) Sleep(
	ctx context.Context,
	duration time.Duration,
) error {
	err := rs.clk.Sleep(ctx, duration)
	if err != nil {
		return fmt.Errorf("runner: sleep: %w", err)
	}

	return nil
}

// Stash implements api.State.
func (rs *runnerState) Stash(key string, value any) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	rs.stash[key] = value
}

// Pop implements api.State.
func (rs *runnerState) Pop(key string) (any, bool) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	value, ok := rs.stash[key]
	if ok {
		delete(rs.stash, key)
	}

	return value, ok
}

// Logf implements api.State. Log lines are collected in-memory and
// surfaced as Findings on the StoryResult.
func (rs *runnerState) Logf(format string, args ...any) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	rs.logLines = append(rs.logLines, fmt.Sprintf(format, args...))
}

// CSMSBaseURL implements api.State. It returns the base WebSocket URL of
// the CSMS under test, as sourced from Config.CSMSEndpoint at run time.
func (rs *runnerState) CSMSBaseURL() string {
	return rs.csmsBaseURL
}

// StationID implements api.State. It is the identity of the run (ADR 0048), and
// what makes it one of this story (ADR 0046).
func (rs *runnerState) StationID(handle string) string {
	return rs.security.Identity(handle) + rs.stationSuffix
}

// Control implements api.State. It returns Config.Control, which is nil
// when no control endpoint is configured.
func (rs *runnerState) Control() api.Controller {
	return rs.control
}

// Security implements api.State. It returns Config.Security.
func (rs *runnerState) Security() api.Security {
	return rs.security
}

// RunValue implements api.State. It returns a value of Config.Values.
func (rs *runnerState) RunValue(name string) (json.RawMessage, bool) {
	value, ok := rs.values[name]

	return value, ok
}

// Run is the single public entry point for the runner.
//
// Run discovers all .story files under cfg.StoryPaths, applies the
// shard filter (when cfg.ShardTotal > 0), builds the dependency DAG,
// detects cycles (returns ErrCycle), computes the stable topological
// order, and drives the scheduler + worker pool.
//
// The returned RunResult is always non-nil on a nil error. On a
// non-nil error (ErrCycle, discovery failure) RunResult is nil.
//
// Run respects ctx cancellation: in-flight stories abort and
// remaining pending stories are marked StatusSkipped.
func Run(ctx context.Context, cfg Config) (*RunResult, error) {
	clk := clock.Real()
	startedAt := clk.Now()
	runID := fmt.Sprintf("%016x", startedAt.UnixNano())

	if cfg.Fleet != nil {
		cfg.NoCache = true // see Config.Fleet
		cfg.MaxParallel = 1
	}

	// Without an adapter, the password decides whether the CSMS lets a station in.
	// The cache never holds a password, so it cannot tell when that changes (ADR
	// 0048).
	switch cfg.Security.DefaultProfile {
	case api.SecurityProfileBasicAuth, api.SecurityProfileTLS:
		cfg.NoCache = cfg.NoCache || cfg.Control == nil
	default:
	}

	cacheDir, storyCache, err := openRunCache(cfg)
	if err != nil {
		return nil, err
	}

	stories, err := discoverStories(cfg)
	if err != nil {
		return nil, fmt.Errorf("runner: discover stories: %w", err)
	}

	events := &emitter{observe: cfg.Observe, clk: clk, runID: runID}

	if len(stories) == 0 {
		events.emit(Event{Kind: EventRunStarted})

		result := &RunResult{RunID: runID, StartedAt: startedAt, FinishedAt: clk.Now()}
		events.emit(Event{Kind: EventRunFinished, Summary: &result.Summary})

		return result, nil
	}

	dagResult, err := buildDAG(stories, runID)
	if err != nil {
		return nil, err
	}

	topoOrder := make([]string, 0, len(dagResult.nodes))
	for _, node := range dag.TopologicalOrder(dagResult.graph) {
		topoOrder = append(topoOrder, node.ID)
	}

	events.emit(Event{Kind: EventRunStarted, Planned: plannedStories(dagResult, topoOrder, cfg)})

	maxParallel := max(cfg.MaxParallel, 1)
	sched := &schedRunner{
		runEnv: &runEnv{
			emitter:     events,
			cfg:         cfg,
			storyCache:  storyCache,
			lockDir:     filepath.Join(cacheDir, "locks"),
			lockTimeout: resolveLockTimeout(cfg),
			clk:         clk,
			runID:       runID,
			storyIdx:    dagResult.stories,
		},
		schedState:  newSchedulerState(dagResult, topoOrder),
		dagResult:   dagResult,
		maxParallel: maxParallel,
		pool:        newWorkerPool(ctx, maxParallel),
	}
	sched.completionLoop(ctx)

	result := buildRunResult(runID, startedAt, clk.Now(), topoOrder, sched.schedState.result)
	events.emit(Event{Kind: EventRunFinished, Summary: &result.Summary})

	return result, nil
}

// describe gives result the OCPP version, the name, the tags and the Spec-Ref
// of the story of the node.
func (n storyNode) describe(result StoryResult, cfg Config) StoryResult {
	result.OCPPVersion = n.planned(cfg).OCPPVersion
	result.Name = n.story.Meta.Name
	result.Tags = n.story.Meta.Tags

	if n.story.Meta.SpecRef != nil {
		result.SpecRef = *n.story.Meta.SpecRef
	}

	return result
}

// planned returns the name of the node for an event.
func (n storyNode) planned(cfg Config) PlannedStory {
	return PlannedStory{
		TestID:      n.story.Meta.ID,
		ScopeKey:    n.scopeKey,
		OCPPVersion: resolveOCPPVersion(n.story.Meta.Tags, cfg.OCPPVersion),
	}
}

// plannedStories returns the names of all nodes, in the order of topoOrder.
func plannedStories(dagResult *buildDAGResult, topoOrder []string, cfg Config) []PlannedStory {
	planned := make([]PlannedStory, len(topoOrder))
	for index, nodeID := range topoOrder {
		planned[index] = dagResult.nodes[dagResult.index[nodeID]].planned(cfg)
	}

	return planned
}

// openRunCache resolves the cache directory and opens the cache when enabled.
// It returns the cache dir and the open cache, or nothing when cfg.NoCache is set.
func openRunCache(cfg Config) (string, *cache.FileCache, error) {
	if cfg.NoCache {
		return "", nil, nil
	}

	cacheDir, err := resolveCacheDir(cfg.CacheDir)
	if err != nil {
		return "", nil, fmt.Errorf(
			"runner: resolve cache dir: %w", err,
		)
	}

	storyCache, err := cache.Open(cacheDir)
	if err != nil {
		return "", nil, fmt.Errorf(
			"runner: open cache: %w", err,
		)
	}

	return cacheDir, storyCache, nil
}

// resolveLockTimeout returns the effective lock timeout from cfg. When
// LockTimeout is zero and NoWait is false it defaults to defaultLockTimeout.
func resolveLockTimeout(cfg Config) time.Duration {
	if cfg.LockTimeout != 0 || cfg.NoWait {
		return cfg.LockTimeout
	}

	return defaultLockTimeout
}

// runEnv holds what every story of a run shares.
type runEnv struct {
	emitter     *emitter
	cfg         Config
	storyCache  cache.Cache
	lockDir     string
	lockTimeout time.Duration
	clk         clock.Clock
	runID       string
	// storyIdx maps story ID → *ast.Story for inline prerequisite lookup.
	storyIdx storyIndex
}

// schedRunner drives the scheduler and the worker pool of one run.
type schedRunner struct {
	*runEnv

	schedState  *schedulerState
	dagResult   *buildDAGResult
	maxParallel int
	pool        *workerPool
}

// dispatchBatch sends all currently eligible nodes to the pool up to the
// pool's remaining capacity.
func (sr *schedRunner) dispatchBatch(ctx context.Context) {
	eligible := sr.schedState.eligibleNodes()
	capacity := sr.maxParallel - sr.schedState.running

	for _, nodeID := range eligible {
		if capacity <= 0 {
			break
		}

		if !sr.submitNode(ctx, nodeID) {
			break
		}

		capacity--
	}
}

// submitNode submits nodeID to the pool. It returns false when the run was
// canceled first.
func (sr *schedRunner) submitNode(ctx context.Context, nodeID string) bool {
	params := execParams{runEnv: sr.runEnv, storyNode: sr.dagResult.nodes[sr.dagResult.index[nodeID]]}

	item := workItem{nodeID: nodeID, execute: func(ctx context.Context) StoryResult {
		return execStoryNode(ctx, params)
	}}

	if !sr.pool.submit(ctx, item) {
		return false
	}

	sr.schedState.status[nodeID] = nodeRunning
	sr.schedState.running++

	return true
}

// completionLoop drains completion events and drives the scheduler until no
// nodes remain pending or running. When ctx is canceled it starts no other
// story, waits for the running ones, and keeps their results.
func (sr *schedRunner) completionLoop(ctx context.Context) {
	sr.dispatchBatch(ctx)

	for sr.schedState.pendingCount() > 0 && ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case done := <-sr.pool.completionCh:
			sr.complete(ctx, done)
		}
	}

	sr.pool.close()

	for done := range sr.pool.completionCh {
		sr.keep(done.nodeID, stoppedResult(done.result))
	}

	for _, nodeID := range cancelNodes(ctx, sr.schedState, sr.clk.Now()) {
		sr.reportFinished(nodeID)
	}
}

// complete keeps the result of a node that ended, skips its dependents when it
// did not pass, and starts the nodes that can run now.
func (sr *schedRunner) complete(ctx context.Context, done completionItem) {
	if ctx.Err() != nil {
		sr.keep(done.nodeID, stoppedResult(done.result))

		return
	}

	sr.keep(done.nodeID, done.result)

	// A failed story, and a story skipped because a step cannot
	// run against this CSMS (ADR 0026), never satisfy their
	// dependents.
	if !isPassing(done.result) {
		for _, nodeID := range sr.schedState.propagateFailures(done.nodeID, done.result) {
			sr.reportFinished(nodeID)
		}
	}

	sr.dispatchBatch(ctx)
}

// keep stores and reports the result of a node that ran.
func (sr *schedRunner) keep(nodeID string, result StoryResult) {
	sr.schedState.status[nodeID] = nodeDone
	sr.schedState.result[nodeID] = result
	sr.schedState.running--
	sr.reportFinished(nodeID)
}

// reportFinished describes the result of a node, and reports it.
func (sr *schedRunner) reportFinished(nodeID string) {
	result := sr.dagResult.nodes[sr.dagResult.index[nodeID]].describe(sr.schedState.result[nodeID], sr.cfg)
	sr.schedState.result[nodeID] = result

	sr.emitter.emit(Event{
		Kind:   EventStoryFinished,
		Story:  sr.dagResult.nodes[sr.dagResult.index[nodeID]].planned(sr.cfg),
		Result: &result,
	})
}

// stoppedResult returns the result of a story that was running when the run
// was canceled. When its steps failed only because the run stopped, that says
// nothing about the CSMS, so the story counts as skipped.
func stoppedResult(result StoryResult) StoryResult {
	if result.Status != StatusFailed || cmp.Or(result.Failure, FailureSetup) != FailureSetup {
		return result
	}

	result.Status = StatusSkipped
	result.Failure = FailureSetup
	result.Findings = append(result.Findings, Finding{
		Message:  "skipped: the run was stopped while this story ran",
		Severity: severityWarning,
	})

	return result
}

// execParams is a story node and the run that executes it.
type execParams struct {
	*runEnv

	storyNode storyNode
}

// runStory executes the story and sets the times of its result.
func (p execParams) runStory(ctx context.Context, startedAt time.Time) StoryResult {
	result := executeStory(ctx, p)
	result.StartedAt = startedAt
	result.FinishedAt = p.clk.Now()

	return result
}

// execStoryNode implements the execution logic for one story node following
// the double-checked acquire pattern from ADR 0016.
func execStoryNode(ctx context.Context, params execParams) StoryResult {
	startedAt := params.clk.Now()

	if skip, ok := params.cfg.Skips[params.storyNode.story.Meta.ID]; ok {
		return recordedSkipResult(params, skip, startedAt)
	}

	// Without a key, the story runs as with --no-cache.
	cacheKey, keyErr := buildCacheKey(params)

	if params.cfg.NoCache || keyErr != nil {
		result := params.runStory(ctx, startedAt)
		result.CacheStatus = CacheBypassed

		return result
	}

	// Step 1: fast path — check cache without lock.
	if cached, ok := cachedResult(ctx, params, cacheKey, startedAt); ok {
		return cached
	}

	return executeWithLock(ctx, params, cacheKey, startedAt)
}

// openLock acquires the cache lock for the given lockPath, choosing
// between blocking ([cache.AcquireLock]) and non-blocking
// ([cache.TryLock]) based on cfg.NoWait.
func openLock(
	ctx context.Context,
	lockPath string,
	lockTimeout time.Duration,
	cfg Config,
) (io.Closer, error) {
	if cfg.NoWait {
		closer, err := cache.TryLock(ctx, lockPath)
		if err != nil {
			return nil, fmt.Errorf("runner: try lock: %w", err)
		}

		return closer, nil
	}

	closer, err := cache.AcquireLock(ctx, lockPath, lockTimeout)
	if err != nil {
		return nil, fmt.Errorf("runner: acquire lock: %w", err)
	}

	return closer, nil
}

// lockFailureResult builds the StoryResult returned when lock
// acquisition fails. It is extracted to keep executeWithLock under
// the funlen limit.
func lockFailureResult(
	params execParams,
	startedAt time.Time,
	lockErr error,
) StoryResult {
	return StoryResult{
		TestID:      params.storyNode.story.Meta.ID,
		ScopeKey:    params.storyNode.scopeKey,
		Status:      StatusFailed,
		Failure:     FailureSetup,
		CacheStatus: CacheMiss,
		StartedAt:   startedAt,
		FinishedAt:  params.clk.Now(),
		Findings: []Finding{
			{
				Message:  "lock acquisition failed: " + lockErr.Error(),
				Severity: severityError,
			},
		},
	}
}

// executeWithLock implements steps 2–7 of the ADR 0016 acquire
// pattern: acquire flock, re-read cache, execute, write cache,
// release flock.
func executeWithLock(
	ctx context.Context,
	params execParams,
	cacheKey cache.Key,
	startedAt time.Time,
) StoryResult {
	lockPath := filepath.Join(
		params.lockDir, cacheKey.Hash()+".lock",
	)

	lockCloser, lockErr := openLock(
		ctx, lockPath, params.lockTimeout, params.cfg,
	)
	if lockErr != nil {
		return lockFailureResult(params, startedAt, lockErr)
	}

	defer func() {
		_ = lockCloser.Close()
	}()

	// Step 3: re-read after acquiring lock (double-checked locking).
	if cached, ok := cachedResult(ctx, params, cacheKey, startedAt); ok {
		return cached
	}

	// Step 4: execute the story.
	result := params.runStory(ctx, startedAt)

	// Steps 5–6: write the result to the cache. A failed story is not
	// stored, so it runs again next time.
	if result.Status == StatusPassed {
		writeToCache(
			ctx,
			params.storyCache,
			cacheKey,
			result,
			params.storyNode.story.Meta.CacheTTL,
		)
	}

	return result
}

// cachedResult returns the result that the cache holds for key. It returns
// false when there is none, and when the stored story did not pass: only a pass
// may stand in for a run.
func cachedResult(
	ctx context.Context,
	params execParams,
	key cache.Key,
	startedAt time.Time,
) (StoryResult, bool) {
	entry, err := params.storyCache.Get(ctx, key)
	if err != nil {
		return StoryResult{}, false
	}

	var recorded struct {
		Status string `json:"status"`
	}

	err = json.Unmarshal(entry.Result, &recorded)
	if err != nil || recorded.Status != StatusPassed.String() {
		return StoryResult{}, false
	}

	return StoryResult{
		TestID:      params.storyNode.story.Meta.ID,
		ScopeKey:    params.storyNode.scopeKey,
		Status:      StatusPassed,
		CacheStatus: CacheHitPass,
		StartedAt:   startedAt,
		FinishedAt:  params.clk.Now(),
	}, true
}

// writeToCache serialises the StoryResult and writes it to the
// cache. Errors are silently dropped (a write failure is not fatal;
// the next run will re-execute).
//
// cacheTTL is the override from the story's Meta.CacheTTL field.
// When nil the entry uses TTL=0 (no expiry, valid indefinitely).
//
// Constitution principle X: no credentials must appear in the cache.
// At this layer we trust that keyword functions do not expose
// credentials via the StoryResult fields.
func writeToCache(
	ctx context.Context,
	storyCache cache.Cache,
	key cache.Key,
	result StoryResult,
	cacheTTL *time.Duration,
) {
	encoded, err := json.Marshal(struct {
		Status string `json:"status"`
	}{Status: result.Status.String()})
	if err != nil {
		return
	}

	var ttl time.Duration
	if cacheTTL != nil {
		ttl = *cacheTTL
	}

	_ = storyCache.Put(ctx, key, cache.Entry{Result: encoded, TTL: ttl})
}

// buildRunResult assembles the final RunResult from the scheduler
// state, preserving the stable topological order (ADR 0019 -
// "Dispatch order and determinism").
func buildRunResult(
	runID string,
	startedAt,
	finishedAt time.Time,
	topoOrder []string,
	results map[string]StoryResult,
) *RunResult {
	stories := make([]StoryResult, len(topoOrder))
	summary := Summary{Total: len(topoOrder)}

	for order, nodeID := range topoOrder {
		stories[order] = results[nodeID]
		stories[order].Order = order
		accumulateSummary(&summary, stories[order])
	}

	return &RunResult{
		RunID:      runID,
		StartedAt:  startedAt,
		FinishedAt: finishedAt,
		Stories:    stories,
		Summary:    summary,
	}
}

// accumulateSummary increments the appropriate counter in summary based on
// the result's status and cache status.
func accumulateSummary(summary *Summary, result StoryResult) {
	switch result.Status {
	case StatusPassed:
		summary.Passed++
	case StatusFailed:
		summary.Failed++
	case StatusSkipped:
		summary.Skipped++
	default:
		// no-op: unrecognised status does not affect summary counts
	}

	if result.CacheStatus == CacheHitPass {
		summary.CacheHits++
	}
}

// discoverStories reads cfg.StoryPaths, recursively discovers .story
// files, parses them, applies the OCPP version, the filter and the shard,
// and collects prerequisites.
func discoverStories(cfg Config) ([]*ast.Story, error) {
	selected, all, err := selectStories(cfg)
	if err != nil {
		return nil, err
	}

	// Collect prerequisites from the full index so that stories
	// outside the filter or the shard that are prerequisites of selected
	// stories are included (ADR 0019 -"Prerequisite inclusion").
	stories := collectPrerequisites(selected, all)

	return stories, checkPrerequisites(stories, all, cfg.StoryPaths)
}

// checkPrerequisites returns [ErrUnknownPrerequisite] when a story depends on
// one that is not in all. A story whose file is one of paths runs without its
// prerequisites.
func checkPrerequisites(stories []*ast.Story, all storyIndex, paths []string) error {
	for _, storyAST := range stories {
		if slices.Contains(paths, storyAST.Path) {
			continue
		}

		for _, dep := range storyAST.Meta.Depends {
			if _, ok := all[dep.ID]; !ok {
				return fmt.Errorf("%w: %q of %s", ErrUnknownPrerequisite, dep.ID, storyAST.Path)
			}
		}
	}

	return nil
}

// SelectedStory is a story that [Select] found.
type SelectedStory struct {
	*ast.Story

	// OCPPVersion is the version that the story runs in.
	OCPPVersion string

	// AnyVersion reports whether no tag of the story names an OCPP version. The
	// story then runs in the version of the run.
	AnyVersion bool
}

// Select returns the stories that [Run] runs for cfg, in the order of their
// files, and runs none of them. It leaves out the prerequisites that only
// come along. When the filter selects no story it returns no error.
func Select(cfg Config) ([]SelectedStory, error) {
	stories, _, err := selectStories(cfg)
	if err != nil && !errors.Is(err, ErrNoStorySelected) {
		return nil, fmt.Errorf("runner: select stories: %w", err)
	}

	selected := make([]SelectedStory, len(stories))
	for index, storyAST := range stories {
		selected[index] = SelectedStory{
			Story:       storyAST,
			OCPPVersion: resolveOCPPVersion(storyAST.Meta.Tags, cfg.OCPPVersion),
			AnyVersion:  len(declaredVersions(storyAST.Meta.Tags)) == 0,
		}
	}

	return selected, nil
}

// selectStories returns the stories that match the OCPP version, the filter
// and the shard of cfg, and an index of all stories by id. It returns
// [ErrNoStorySelected] when none is left before the shard, and [ErrDuplicateStory]
// when two files declare one id.
func selectStories(cfg Config) ([]*ast.Story, storyIndex, error) {
	err := cfg.Filter.validate()
	if err != nil {
		return nil, nil, err
	}

	if cfg.OCPPVersion != "" {
		if _, ok := api.ParseOCPPVersion(cfg.OCPPVersion); !ok {
			return nil, nil, fmt.Errorf("%w: %q", errUnknownVersion, cfg.OCPPVersion)
		}
	}

	var allParsed []*ast.Story

	for _, root := range cfg.StoryPaths {
		found, err := walkStoryFiles(root)
		if err != nil {
			return nil, nil, fmt.Errorf("walk %q: %w", root, err)
		}

		allParsed = append(allParsed, found...)
	}

	allParsed = expandVersions(allParsed, cfg.OCPPVersion)

	allIndex, err := indexStories(allParsed)
	if err != nil {
		return nil, nil, err
	}

	// Two paths can name one file.
	allParsed = slices.DeleteFunc(allParsed, func(storyAST *ast.Story) bool {
		return allIndex[storyAST.Meta.ID] != storyAST
	})

	filtered := allParsed

	// Apply OCPP version filter.
	if cfg.OCPPVersion != "" {
		filtered = filterByOCPPVersion(filtered, cfg.OCPPVersion)
	}

	if !cfg.Filter.IsZero() {
		filtered = slices.DeleteFunc(slices.Clone(filtered), func(storyAST *ast.Story) bool {
			return !cfg.Filter.Match(storyAST)
		})
	}

	if len(filtered) == 0 {
		return nil, nil, ErrNoStorySelected
	}

	return applyShardFilter(filtered, cfg.ShardIndex, cfg.ShardTotal), allIndex, nil
}

// indexStories returns the stories by id. Two files with the same id are an
// error, because a run would hold only one of them. A file that the paths of a
// run name twice is one story.
func indexStories(stories []*ast.Story) (storyIndex, error) {
	index := make(storyIndex, len(stories))

	for _, storyAST := range stories {
		other, ok := index[storyAST.Meta.ID]
		if ok && filepath.Clean(other.Path) != filepath.Clean(storyAST.Path) {
			return nil, fmt.Errorf("%w: %q in %s and %s",
				ErrDuplicateStory, storyAST.Meta.ID, other.Path, storyAST.Path)
		}

		index[storyAST.Meta.ID] = storyAST
	}

	return index, nil
}

// walkStoryFiles recursively finds and parses all .story files
// under root.
func walkStoryFiles(root string) ([]*ast.Story, error) {
	var stories []*ast.Story

	// WalkDir follows a link to a folder only when the path ends with a separator.
	if info, err := os.Stat(root); err == nil && info.IsDir() {
		root += string(filepath.Separator)
	}

	err := filepath.WalkDir(root, func(path string, dirEntry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if dirEntry.IsDir() || filepath.Ext(path) != ".story" {
			return nil
		}

		storyAST, err := readStory(path)
		if err != nil {
			return err
		}

		stories = append(stories, storyAST)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("runner: walk stories: %w", err)
	}

	return stories, nil
}

// readStory reads and parses one .story file.
func readStory(path string) (*ast.Story, error) {
	cleanPath := filepath.Clean(path)

	data, err := os.ReadFile(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", cleanPath, err)
	}

	storyAST, err := story.Parse(path, data)
	if err != nil {
		return nil, fmt.Errorf("parse %q: %w", path, err)
	}

	return storyAST, nil
}

// resolveCacheDir returns the effective cache directory, applying
// the XDG_CACHE_HOME / HOME fallback when dir is empty.
func resolveCacheDir(dir string) (string, error) {
	if dir != "" {
		return dir, nil
	}

	if envDir := os.Getenv("OCTANE_CACHE_DIR"); envDir != "" {
		return envDir, nil
	}

	if xdgHome := os.Getenv("XDG_CACHE_HOME"); xdgHome != "" {
		return filepath.Join(xdgHome, "octane", "cache"), nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}

	return filepath.Join(homeDir, ".cache", "octane", "cache"), nil
}

// splitNodeID returns the story id and the scope key of a node ID made by
// makeNodeID. Story IDs never contain a "/".
func splitNodeID(nodeID string) (storyID, scopeKey string) {
	storyID, scopeKey, _ = strings.Cut(nodeID, "/")

	return storyID, scopeKey
}
