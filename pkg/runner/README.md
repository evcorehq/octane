# runner

```go
import "github.com/evcorehq/octane/pkg/runner"
```

Package runner orchestrates the execution of .story files by walking the test
dependency graph (ADR 0015), consulting the content-addressed cache (ADR 0016),
and returning structured results that the report emitter consumes.

The package reference also explains:

- [Entry point](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#hdr-Entry_point)
- [Worker pool](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#hdr-Worker_pool)
- [Scope-aware traversal](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#hdr-Scope_aware_traversal)
- [Failure propagation](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#hdr-Failure_propagation)
- [Sharding](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#hdr-Sharding)
- [Events](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#hdr-Events)
- [Cancellation](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#hdr-Cancellation)
- [Non-responsibilities](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#hdr-Non_responsibilities)

## Example

Run the stories of a folder. This story sends nothing, so it needs no CSMS. A
program registers the keywords first, with the Register function of each package
of keywords. Here TestMain has done so.

```go
const story = `Meta
    Name:      The station waits
    Id:        station_waits
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Wait for nothing
    When  wait 0s
`

const ownerOnly = 0o600

dir, err := os.MkdirTemp("", "stories")
if err != nil {
    fmt.Println(err)

    return
}

defer func() { _ = os.RemoveAll(dir) }()

err = os.WriteFile(
    filepath.Join(dir, "waits.story"), []byte(story), ownerOnly,
)
if err != nil {
    fmt.Println(err)

    return
}

result, err := runner.Run(context.Background(), runner.Config{
    StoryPaths: []string{dir},
    NoCache:    true,
})
if err != nil {
    fmt.Println(err)

    return
}

for _, story := range result.Stories {
    fmt.Println(story.TestID, story.Status)
}
```

Output:

```text
station_waits passed
```

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `StoryPaths` | `[]string` | StoryPaths lists the filesystem paths to .story files or directories containing .story files. The runner recursively discovers .story files in directories. |
| `MaxParallel` | `int` | MaxParallel is the maximum number of stories that may execute concurrently. Zero means sequential execution (no parallelism). See ADR 0019 for the concurrency model. |
| `LockTimeout` | `time.Duration` | LockTimeout is the maximum duration to wait when acquiring a per-cache-key flock. Defaults to 60s when zero. |
| `NoWait` | `bool` | NoWait, when true, causes the runner to fail immediately if a cache-key flock cannot be acquired instead of blocking up to LockTimeout. |
| `Filter` | `Filter` | Filter selects the stories to run (ADR 0033). It applies before the shard. The prerequisites of a selected story always run. |
| `Skips` | `map[string]Skip` | Skips holds the stories that a person decided not to run, by story id (ADR 0038). They fail with [FailureSkip], and nothing goes to the CSMS. The stories that depend on them do not run either. |
| `Observe` | `func(Event)` | Observe gets every event of the run (ADR 0033), one at a time, in the order in which they happen. It must return soon, since the stories wait for it. It cannot change a result. Nil means nobody watches. |
| `ShardIndex` | `int` | ShardIndex is the zero-based index of this shard in a sharded CI fan-out. Only stories whose sha256(test_id)\[:8\] mod ShardTotal == ShardIndex are executed. Ignored when ShardTotal is zero. |
| `ShardTotal` | `int` | ShardTotal is the total number of shards. Zero disables sharding. |
| `CacheDir` | `string` | CacheDir is the root directory for the content-addressed cache tree. When empty, the runner uses $OCTANE_CACHE_DIR, or $XDG_CACHE_HOME/octane/cache/ (falling back to $HOME/.cache/octane/cache/ on POSIX systems). See ADR 0016. |
| `NoCache` | `bool` | NoCache, when true, bypasses the cache entirely. Every story executes unconditionally and no cache entries are read or written. The CacheStatus for all stories will be CacheBypassed. A run with a default security profile of 1 or 2 and without Control does so too (ADR 0048). |
| `OctaneVersion` | `string` | OctaneVersion is the version of the program that runs the stories. It is part of the cache key, so a new version runs every story again. |
| `OwnStations` | `bool` | OwnStations gives the stations of each story an identity of their own, so nothing that an earlier story left in the CSMS changes a result (ADR 0046). The CSMS must take them, or Control must register them. A station of security profile 3 and the stations of a fleet keep their names, and all stories share the id tokens. |
| `NoTraceOnPass` | `bool` | NoTraceOnPass, when true, suppresses wire trace capture for stories that pass. This makes the report of a green run shorter. |
| `OCPPVersion` | `string` | OCPPVersion restricts the run to stories declaring this OCPP version. When empty, all versions are included. |
| `CSMSEndpoint` | `string` | CSMSEndpoint is the base WebSocket URL of the CSMS under test (e.g. "ws://localhost:9210"). Lifecycle domain keywords append "/" + stationHandle to construct per-station URLs. An empty string means no endpoint is configured; lifecycle keywords will return a descriptive error if they need it. |
| `Control` | `api.Controller` | Control is the control contract client (ADR 0021) that keywords for operator steps call. Nil means no control endpoint: those keywords log the step for a person instead. |
| `Fleet` | `api.FleetServer` | Fleet runs a fleet of virtual stations for a story that asks for one (ADR 0032). Nil means no fleet server: such a story is skipped. With a fleet server the run uses no cache, since the load on the CSMS is not part of a cache key. |
| `Security` | `api.Security` | Security holds the settings for connections with an OCPP 1.6 security profile (ADR 0027). The runner hides its passwords in every finding and trace. |
| `Values` | `map[string]json.RawMessage` | Values holds the JSON values that the operator gives this run, by name (ADR 0031). A story that needs a missing one is skipped. |
| `Parameters` | `map[string]string` | Parameters supplies runtime values for placeholders declared by story Meta Parameters. The runner substitutes these into step text before keyword resolution. |

## Reference

| Name | What it is |
| --- | --- |
| [`Catalog`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Catalog) | Catalog returns every story that comes with OCTANE, once for each OCPP version that it declares, with the ids that a run gives them. |
| [`CacheStatus`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#CacheStatus) | CacheStatus describes how the cache participated in a story's execution. |
| [`CacheHitPass`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#CacheHitPass) | CacheHitPass indicates the cache contained a valid, non-expired entry whose recorded status was passed. |
| [`CacheMiss`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#CacheMiss) | CacheMiss indicates no valid cache entry existed for the story's cache key (either absent or expired). |
| [`CacheBypassed`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#CacheBypassed) | CacheBypassed indicates the cache was intentionally not consulted for this story, for example because the operator passed a --no-cache flag or the story's metadata explicitly disables caching. |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Config) | Config holds the parameters for a single runner.Run invocation. |
| [`Event`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Event) | Event is one thing that happened in a run (ADR 0033). |
| [`EventKind`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#EventKind) | EventKind says what an Event reports. |
| [`EventRunStarted`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#EventRunStarted) | EventRunStarted is the first event. |
| [`EventStoryStarted`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#EventStoryStarted) | EventStoryStarted says that a story starts. |
| [`EventStepStarted`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#EventStepStarted) | EventStepStarted says that a step starts. |
| [`EventMessage`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#EventMessage) | EventMessage reports an OCPP message. |
| [`EventStepFinished`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#EventStepFinished) | EventStepFinished says how a step ended. |
| [`EventStoryFinished`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#EventStoryFinished) | EventStoryFinished gives the result of a story, also of one that did not start. |
| [`EventRunFinished`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#EventRunFinished) | EventRunFinished is the last event. |
| [`Failure`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Failure) | Failure says why a story failed, or why a failure kept it from running (ADR 0034). |
| [`FailureWire`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#FailureWire) | FailureWire means that the wire showed something that the specification does not allow, or missed something that it requires. |
| [`FailureSetup`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#FailureSetup) | FailureSetup means that the test setup is wrong, or that the run was stopped. |
| [`FailureSkip`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#FailureSkip) | FailureSkip means that a person decided not to run the story (ADR 0038). |
| [`Filter`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Filter) | Filter selects stories (ADR 0033). |
| [`Finding`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Finding) | Finding is a single diagnostic message produced during story execution. |
| [`MessageEvent`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#MessageEvent) | MessageEvent is an OCPP message that a station sent or received. |
| [`PlannedStory`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#PlannedStory) | PlannedStory names a story in one scope. |
| [`RunResult`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#RunResult) | RunResult is the top-level result returned by runner.Run. |
| [`Run`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Run) | Run is the single public entry point for the runner. |
| [`SelectedStory`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#SelectedStory) | SelectedStory is a story that Select found. |
| [`Select`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Select) | Select returns the stories that Run runs for cfg, in the order of their files, and runs none of them. |
| [`Skip`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Skip) | Skip is the decision of a person not to run a story (ADR 0038). |
| [`Status`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Status) | Status represents the execution outcome of a single story. |
| [`StatusPassed`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#StatusPassed) | StatusPassed indicates the story executed and all assertions succeeded. |
| [`StatusFailed`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#StatusFailed) | StatusFailed indicates the story executed but at least one assertion did not hold, or a runtime error occurred during execution. |
| [`StatusSkipped`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#StatusSkipped) | StatusSkipped indicates the story did not execute because a prerequisite in its dependency chain failed, or that it stopped because a step cannot run against this CSMS (ADR 0026). |
| [`StepEvent`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#StepEvent) | StepEvent is a step of a story that starts or ended. |
| [`StoryResult`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#StoryResult) | StoryResult captures the outcome of a single story execution. |
| [`Summary`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Summary) | Summary holds the aggregate counts for a completed run. |
| [`Trace`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Trace) | Trace holds the raw wire-level I/O captured during a story's execution. |
| [`ErrCycle`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#ErrCycle) | ErrCycle is returned by Run when the dependency graph contains a cycle. |
| [`ErrDuplicateStory`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#ErrDuplicateStory) | ErrDuplicateStory is the error of a run whose story files declare one id twice. |
| [`ErrNoStorySelected`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#ErrNoStorySelected) | ErrNoStorySelected is returned when the paths, the OCPP version and the Filter of a run leave no story. |
| [`ErrUnknownPrerequisite`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#ErrUnknownPrerequisite) | ErrUnknownPrerequisite is the error of a run whose stories depend on a story that is not in the folders of the run. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner).
This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[FailureSkip]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#FailureSkip
