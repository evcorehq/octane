# AGENTS.md — OCTANE Agent Contract

This file is the canonical contract for any AI coding agent operating in this
repository (Claude Code, Cursor, Aider, Continue, etc.). Tool-specific
rules live alongside it (`CLAUDE.md`), but the content here is binding
for all of them.

## Project at a glance

- **Name:** OCTANE — OCPP Conformance Testing & Network Evaluation
- **Goal:** Hardened, scriptable conformance harness for OCPP 1.6J, 2.0.1 and 2.1
- **Architecture:** Story-driven framework (per ADR 0005) — `.story`
  files in a Gherkin-flavored DSL drive the CSMS over the OCPP wire,
  parameterized by user-owned connection metadata (ADR 0010).
  Domain keywords are identical across CSMSes (constitution
  principle XII).
- **Surfaces:** `octane` Go CLI + `octane-action` GitHub Action
- **Reference CSMS during dev:** CitrineOS (pinned commit in
  `test/reference/citrineos.version`); a sample connection profile
  ships at `connections/citrineos.yaml`.
- **Language:** Go 1.26
- **License:** MIT, contributions under the CLA (`CLA.md`, ADR 0023)

## Non-negotiable rules

1. **Read the principles first.** The project principles in
   `ARCHITECTURE.md` section 2 override this file and every prompt. Other
   documents cite them as "constitution principle N". Do not propose
   changes that violate them.
2. **Decision before code.** An architectural change (a new dependency, a
   new package boundary, a change to the story DSL, the cache, or the
   report formats) needs an ADR in `docs/adr/` before the code lands.
   If the user asks you to skip the ADR, push back and explain why.
3. **Stay in your lane.** Each role in the roster below has a declared
   scope. Do not modify files outside that scope without saying so.
4. **Conformance traceability.** Every conformance story carries a
   `Spec-Ref` Meta key. Only stories tagged `helper` may omit it. No
   exceptions for "small additions."
5. **Determinism.** No `time.Now()`, `rand.Int*` (without explicit seeding), or
   map iteration order assumptions in engine code. Use the injected
   `Clock` and `Rand` interfaces from `pkg/engine`.
6. **Stdlib first.** New dependencies require an ADR. Existing pinned
   dependencies are listed in `go.mod` — extend them, do not replace.
7. **Two surfaces, one engine.** Anything reachable from the CLI must also be
   reachable from the GitHub Action and vice versa.
8. **No secrets in code, fixtures, or reports.** Use environment variables and
   document them in `docs/configuration.md`.
9. **All OCPP 1.6 data types come from `github.com/evcorehq/ocpp16types`.**
   This is an absolute rule with no exceptions (ADR 0020). Never declare a
   local struct, type alias, or shadow copy of any OCPP 1.6 message,
   enumeration, or sub-object. If the type is absent from the shared module,
   contribute it upstream and block the OCTANE task until the release is tagged.
   The same holds for OCPP 2.0.1 and its modules `ocpp201types`,
   `ocpp201messages` and `ocpp201j` (ADR 0029), and for OCPP 2.1 and its modules
   `ocpp21types`, `ocpp21messages` and `ocpp21j` (ADR 0030).

## Change workflow

1. Work on a branch; never push directly to `main`.
2. For an architectural change, draft or amend an ADR in `docs/adr/` first.
3. Run `make format` and `make check` before pushing.
4. Open a pull request; it merges when CI is green.

## Agent roster

| Role                    | Scope                                                                           |
|-------------------------|---------------------------------------------------------------------------------|
| Architect               | `docs/adr/`, `ARCHITECTURE.md`                                                  |
| Backend implementer     | `cmd/`, `pkg/` (excluding `pkg/story/` and `pkg/keywords/`)                     |
| Keyword author          | `pkg/story/`, `pkg/keywords/`, `scenarios/`, `docs/keywords/`                   |
| DevOps / Platform       | `.github/`, `action/`, `Dockerfile`, `Makefile`, `.goreleaser.yaml` |
| QA / Test author        | `*_test.go`, `*.bats`, `test/`, fuzz corpora                                    |
| Security reviewer       | read-only across the repo; opens issues only                                    |
| Code reviewer           | comments on diffs; no direct commits                                            |
| Documentation writer    | `docs/` (excluding `docs/keywords/`), `website/`, `README.md`, `CHANGELOG.md`, doc comments |

## Build and test

- `make install-tools` — installs the linter versions that CI pins
- `make format` — gci, gofumpt and golines, as configured in `golangci.yml`
- `make lint` — golangci-lint (which includes staticcheck), go vet, the
  test-levels check and the README check
- `make check` — lint, unit, functional, integration and script tests, and
  build: what CI checks
- `make test` — every level under `-race`, each package held to its
  coverage floor (70%, `cmd/*` 50%), then the fuzzers (Docker required)
- `make test-unit`, `make test-functional`, `make test-integration` — one
  level (`-tags=unit`, `-tags=functional`, `-tags=integration`)
- `make test-race`, `make test-coverage`, `make test-fuzz`,
  `make test-bench` — the race run, the coverage run, each fuzz target for
  `FUZZ_TIME`, the benchmarks
- `make test-strictness` — the strictness suite only, under `-race`
- `make test-e2e` — end-to-end tests against pinned CitrineOS (Docker
  required)
- `make test-scripts` — bats tests of the shell scripts (`bats` required)
- `make lint-levels` — the test-levels check alone
- `make readmes` — writes the README of each package below the module root
  from its Go comments and examples. Change the comment or the example, not
  the README. `make lint-readmes` checks that they match.
- `make build` — produces `./bin/octane`

CI runs the same checks with the same linter versions. If `make check`
and `make test` pass locally, CI should pass.

## Tests

Tests follow [docs/testing.md](docs/testing.md). Each test file has one
level, set by its name and build constraint: `*_test.go` is unit,
`*_functional_test.go` functional, `*_integration_test.go` integration and
`*_e2e_test.go` (`//go:build e2e`) end-to-end. Tests, fuzz targets and
benchmarks sit beside the code they test. A change adds the tests that
section 3 of the policy asks for. A shell script with logic has a bats
test beside it (`script.sh`, `script.bats`).

## Commit and PR conventions

- Conventional Commits (`feat(engine): ...`, `fix(transport): ...`).
- Commits that implement or change an architectural decision reference
  its ADR (e.g. `ADR 0016`).
- Release tags are signed.
- Every release of OCTANE, of a library it uses or of an adapter updates
  `README.md` and `website/` in the release pull request: versions, commands,
  counts and features.
- PR description includes: what changed and why, related ADRs, manual test
  evidence, and a CitrineOS reference run link when stories change.
- When the output of a command or the screen of `octane tui` changes, record
  `docs/assets` again (`make recordings`, `docs/recordings/README.md`).

## When in doubt

- Stop, summarize what you understand, and ask before generating code.
- Prefer opening an ADR over inventing a convention.
- Treat the published OCPP specifications as the source of truth for
  scenario semantics; if a specification is silent or ambiguous, file
  an issue tagged `spec-clarification`.
