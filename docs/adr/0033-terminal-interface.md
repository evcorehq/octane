# ADR 0033: A Terminal Interface over the CLI

- **Status:** Accepted
- **Date:** 2026-12-26
- **Amended:** 2026-12-27 — paths without a story also end `octane run` with
  exit code 64 (section 2)
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept,
  with the interpretation in section 1; IV (Determinism) — kept; V
  (Stdlib-Heavy) — new dependencies in section 5
- **Amends:** the dependencies of `go.mod`

## Context

OCTANE has 397 stories. `octane run` takes paths, an OCPP version and a shard,
so a person cannot ask for "the reservation stories" or "the ones that failed".
It prints nothing until the last story ends, which can take 20 minutes. To see
why a story failed, a person opens a report file.

CI jobs and coding agents use the same command. They need flags, exit codes and
output that a program can read.

## Decision

### 1. The command line comes first

`octane tui` is a full-screen view for people. Everything that it does also
exists as a command, and that command comes first:

| In the TUI | On the command line |
| --- | --- |
| Filter the stories | The filter flags of `octane list` and `octane run` |
| Run the marked stories | `octane run --story <id>` |
| Run the failed ones again | `octane run --failed-from <report>` |
| Watch the run | `octane run --progress text` or `json` |
| Read an earlier run | The report files |

The TUI copies the `octane run` command that does the same as its selection. It
calls `runner.Run`, as `octane run` does, and writes the same reports. It never
decides a result.

The action gets the filters and the progress. It does not get the TUI, since a
job has no terminal. Principle II stays: the engine has no feature that only one
surface can reach.

### 2. Filters select stories, and prerequisites come along

| Flag | Selects the stories | Given more than once |
| --- | --- | --- |
| `--story` | with this id; `*` stands for any text | any of them |
| `--tag` | with this tag | all of them |
| `--spec` | that name this section or use case, or this text, in `Spec-Ref` | any of them |
| `--match` | with these words in the name, id, tags, `Spec-Ref` or path | all of them |
| `--failed-from` | that did not pass in a report because of a failure | not allowed |

A story must match every flag. The filters apply before the shard. A
prerequisite of a selected story always runs, also when it does not match, as
for a shard (ADR 0019).

A filter that selects no story, or a path without one, ends `octane run` with
exit code 64. Otherwise a
typing error in a tag would give a green job that tested nothing. A
`--failed-from` report without failures is no error: the command says so and
exits with 0.

`--ocpp-version` also takes `all`, for every version, since `octane.yml` often
names one.

### 3. `octane list`

`octane list` prints the stories that a filter selects, and runs nothing.
`--format json` gives a list for programs, `--tags` the tags and how many
stories have each one.

### 4. The runner reports events

`runner.Config` gets an observer. The runner calls it when a story starts and
ends, when a step starts and ends, and for every OCPP message. The observer
cannot change a result, and a run without one works as before. Text in an event
goes through the same redaction as the report.

`octane run --progress text` prints a line for each story that ends.
`--progress json` prints one JSON object for each event. Without the flag the
output of `octane run` does not change.

A run can be stopped: with `Ctrl-C`, or with a key in the TUI. The story that
runs does its Teardown, so that it leaves no open transaction at the CSMS. It
counts as skipped, as the stories after it: a stop is no failure of the CSMS.
The report is written, and `octane run` ends with exit code 2, so that CI never
takes a stopped run for a passed one.

### 5. New dependencies

| Module | Reason |
| --- | --- |
| `charm.land/fang/v2` | Help and errors of the commands |
| `charm.land/lipgloss/v2` | Tables, colours and layout |
| `github.com/charmbracelet/x/term` | The width of the terminal |
| `charm.land/bubbletea/v2` | The loop of the TUI |
| `charm.land/bubbles/v2` | Tables, text input, scrolling, progress and key help |
| `charm.land/huh/v2` | The filter form of the TUI |
| `charm.land/glamour/v2` | Colours for the JSON of a message |

They are used in `cmd/octane` only. No package under `pkg/` imports them, so the
engine stays free of them. Their output has no colour codes when it does not go
to a terminal.

`github.com/charmbracelet/x/ansi` cuts a line that has colours, and
`github.com/spf13/pflag`, the flags of cobra, gives the values for the command
that the TUI copies. Both were indirect dependencies.

## Alternatives

- **`octane run` opens the TUI on a terminal.** A script that a person runs by
  hand would then behave in another way than in CI.
- **Only better text output.** It solves the filters and the progress, but not
  reading the messages of a failed story, or choosing stories by eye.
- **A web interface.** It needs a server and a second language, and an engineer
  who works over SSH cannot open it easily.
- **A query language for filters**, such as `tag:transaction and not
  tag:payment`. It says more, but people must learn it. The flags cover the
  known needs.

## Consequences

- An agent can find a story, run it alone, and run the failed ones again,
  without a file path.
- The binary grows by the Charm libraries.
- Every new feature of the TUI needs a command first.
