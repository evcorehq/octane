# OCTANE

**Test your CSMS against the OCPP specification, from the wire.**

[![CI](https://github.com/evcorehq/octane/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/evcorehq/octane/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/evcorehq/octane)](https://github.com/evcorehq/octane/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/octane.svg)](https://pkg.go.dev/github.com/evcorehq/octane)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/octane?logo=go)](./go.mod)
[![OCPP 1.6J, 2.0.1 and 2.1](https://img.shields.io/badge/OCPP-1.6J%20%7C%202.0.1%20%7C%202.1-2ea44f)](#coverage)
[![Documentation](https://img.shields.io/badge/docs-evcorehq.github.io-blue)](https://evcorehq.github.io/octane/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)

OCTANE (OCPP Conformance Testing & Network Evaluation) plays the charging
station. It connects to your Charging Station Management System (CSMS) over
OCPP-J, runs test stories, and checks every answer against the specification.
Your CSMS needs no change and no test code.

![The OCTANE terminal interface filters the stories, runs two of them, and shows an OCPP message](./docs/assets/tui.gif)

- **401 stories** for OCPP 1.6J, 2.0.1 and 2.1. Each one cites the specification.
- **Verdicts from the wire only.** A failed step names the requirement that your
  CSMS broke.
- **Any CSMS.** A small [control adapter](#test-your-csms) connects OCTANE to the
  API of your CSMS.
- **Every security profile.** OCTANE signs in as your CSMS wants: with no credentials, a
  password or a [client certificate](#sign-in-to-your-csms).
- **For people and for CI.** A command line, a terminal interface and a GitHub
  Action run the same engine.
- **Reports** in JSON, JUnit XML, Robot Framework XML, HTML, Markdown and CSV, and a
  [score](#score-and-trend) from 0 to 1000.

> [!NOTE]
> OCTANE is in development, before v1.0.0: commands and report fields can still
> change.

## Contents

- [Quick start](#quick-start)
- [Test your CSMS](#test-your-csms)
- [Sign in to your CSMS](#sign-in-to-your-csms)
- [Command line](#command-line)
- [Terminal interface](#terminal-interface)
- [Results](#results)
- [Continuous integration](#continuous-integration)
- [Stories](#stories)
- [Coverage](#coverage)
- [Install](#install)
- [What OCTANE is not](#what-octane-is-not)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)

## Quick start

You need Go 1.26 or later, Git, and a CSMS that accepts OCPP-J connections. Install
OCTANE, here with Go or from a [package](#install), and clone the repository for the
stories:

```bash
go install github.com/evcorehq/octane/cmd/octane@latest
git clone --branch v0.6.0 https://github.com/evcorehq/octane
cd octane

octane run scenarios/v16 --story boot_sequence_accepted \
  --csms-endpoint ws://localhost:9210 --progress text
```

```text
[1/2] passed  station_connection_established (OCPP 1.6, 1.18s)
[2/2] passed  boot_sequence_accepted (OCPP 1.6, 1.52s)
passed=2 failed=0 skipped=0 cache-hits=0
report-dir=reports/18f4e1b13edb9766
```

`--csms-endpoint` is the address of your CSMS without the station id. OCTANE adds
the id, such as `/CP01`. It also runs the stories that the selected one depends on.

Does your CSMS answer `401`? Then [sign in to your CSMS](#sign-in-to-your-csms) with a
password or a client certificate.

No CSMS at hand? With Docker, start the CitrineOS that OCTANE is tested against. It
listens on `ws://localhost:9210`:

```bash
(cd test/reference && docker compose up -d --wait)
```

## Test your CSMS

Some stories need only a station. Others need an operator step first, such as "the
CSMS knows this id token as Blocked" or "the CSMS sends a Reset now". A **control
adapter** does these steps, so that the whole suite runs without a person.

```text
OCTANE ── control contract (HTTP) ──> adapter ── your API ──> CSMS
OCTANE <──────────────── OCPP over WebSocket ───────────────> CSMS
```

An adapter is a small HTTP server that calls the API your CSMS already has. It never
decides whether a story passes: OCTANE does, from the OCPP messages.

### 1. Get an adapter

| Your CSMS | What to do |
| --- | --- |
| CitrineOS, Codetics OCPP, EV Supervision Lite, Eveys, EVtivity, nano-csms, OCPP CS, OpenCPO Core or SteVe | Use the adapter in [octaneadapters](https://github.com/evcorehq/octaneadapters#adapters) |
| Another CSMS, adapter in Go | Copy the template and follow [Write a control adapter](https://github.com/evcorehq/octaneadapters/blob/main/docs/write-an-adapter.md). The SDK serves the contract, so you write only the calls to your API |
| Another CSMS, adapter in another language | [Start from the OpenAPI file](https://evcorehq.github.io/octane/docs/test-your-csms/openapi) of the contract |
| Another CSMS, written by a coding agent | Use the prompt and the steps in [Agentic](https://github.com/evcorehq/octaneadapters/blob/main/docs/write-an-adapter.md#agentic) |

[Build an adapter](https://evcorehq.github.io/octane/docs/test-your-csms/build-an-adapter)
is the full guide, with a complete example.

You do not have to support every operation. OCTANE skips a story when your adapter
answers that a step is not supported.

### 2. Describe your CSMS

Write the two addresses into a connection profile, `connections/my-csms.yaml`:

```yaml
csmsEndpoint: ws://localhost:9000
controlEndpoint: http://localhost:8100
```

### 3. Check the adapter

`octane adapter check` tries each operation of the contract. An adapter is ready when
no line says `breaks the contract`.

![octane adapter check lists each operation of the contract and whether it works](./docs/assets/adapter-check.gif)

### 4. Run the stories

```bash
octane run scenarios/v16 --connection my-csms --progress text
```

Without an adapter, OCTANE writes each operator step in the log for a person, and
then waits for the message on the wire until the step times out.

Does a story fail only because of what an earlier one left in your CSMS? With
`--own-stations`, the stations of each story get an identity of their own.

> [!WARNING]
> Use a test installation, never production. The stories register stations and id
> tokens in the CSMS, and they stay there.

## Sign in to your CSMS

Most stories do not say how the station signs in, and OCTANE then connects without
credentials. If your CSMS refuses that, choose a security profile of OCPP for the run:

| Your CSMS wants | Set |
| --- | --- |
| A password, without TLS | `--security-profile 1` and `OCTANE_STATION_PASSWORD` |
| A password, with TLS | `--security-profile 2` and `OCTANE_STATION_PASSWORD` |
| A client certificate | `--security-profile 3`, `--station-cert-file` and `--station-key-file` |
| A station identity that it knows | `--station-id`, with or without a security profile |

```bash
export OCTANE_STATION_PASSWORD='the password of the station'

octane run scenarios/v16 --csms-endpoint wss://csms.example.org/ocpp \
  --security-profile 2 --station-id EVSE-0042
```

The checks stay as strict as before. A story that names its own security profile, such as
one about a wrong password, keeps it. Reports and logs do not show the password.
[Station credentials](https://evcorehq.github.io/octane/docs/station-credentials) has the
forms of the password, the connection profile and the errors.

## Command line

![octane list and octane run select three stories by tag and run them](./docs/assets/cli.gif)

| Command | What it does |
| --- | --- |
| `octane run [paths...]` | Runs stories against a CSMS |
| `octane list [paths...]` | Prints the stories that a filter selects |
| `octane tui [paths...]` | Chooses, runs and watches stories on a full screen |
| `octane adapter check [address]` | Tests whether a control adapter keeps the contract |
| `octane score <report>...` | Rates a CSMS from 0 to 1000 |
| `octane trend [report]...` | Shows how the results change from run to run |
| `octane compare <base> <other>` | Compares two run reports on the wire |
| `octane skip add`, `remove`, `list` | Records which stories not to run. They count as failed |
| `octane validate stories [paths...]` | Checks the syntax of stories, without a CSMS |
| `octane keywords list`, `resolve` | Shows the steps that a story can use |
| `octane cache info`, `prune`, `clear`, `key` | Manages the result cache |
| `octane completion <shell>` | Writes the completion script of a shell |

The filters work in `run`, `list` and `tui`. A story must match all of them:

| Filter | Example | Selects |
| --- | --- | --- |
| `--story` | `--story 'chargingprofile_*'` | Stories by id |
| `--tag` | `--tag reservation` | Stories by tag |
| `--spec` | `--spec K01` | Stories that cite this section or use case |
| `--match` | `--match "local list"` | Stories with these words |
| `--ocpp-version` | `--ocpp-version 2.1` | Stories of one OCPP version, or `all` |
| `--failed-from` | `--failed-from reports/` | The stories that failed in an earlier run |

`octane.yml` in the repository limits a run to OCPP 1.6. For another version, give its
folders and `--ocpp-version`:

```bash
octane run scenarios/v201 --ocpp-version 2.0.1 --connection my-csms
octane run scenarios/v201 scenarios/v21 --ocpp-version 2.1 --connection my-csms
```

OCTANE stores the results of stories that passed, and does not run them again until
the story, a parameter, the CSMS address or the version of OCTANE changes. After you
change your CSMS, add `--no-cache`.

All commands and flags are in the [CLI reference](./docs/cli-reference.md). The fields
of `octane.yml` and the environment variables are in
[Configuration](./docs/configuration.md).

## Terminal interface

```bash
octane tui scenarios --connection my-csms
```

The screen shows the stories, their steps and the OCPP messages while they run. The
keys of vim, the arrows and the mouse work.

| Key | What it does |
| --- | --- |
| `/`, `f` | Search, or filter by tag, section and version |
| `space`, `a` | Mark the story, or all stories of the list |
| `r`, `R`, `F` | Run the marked stories, all of the list, or those that failed |
| `enter` | Open the story, or the whole message |
| `x` | Skip a story on purpose, with a reason |
| `S`, `t` | Show the score, or the trend |
| `y` | Copy the `octane run` command that does the same |
| `?` | Show all keys |

## Results

A story that failed names the step, the requirement and what the CSMS answered:

```text
[1/1] failed  authorize_idtag_invalid (OCPP 1.6, 1.32s)
        step "the CSMS responds to Authorize with idTagInfo.status \"Invalid\" within 30 seconds":
        OCPP 1.6 section 4.1: ocpp16: station "CP01": Authorize.conf idTagInfo.status: want "Invalid", got "Accepted"
```

Each run writes its reports to `reports/<run-id>/`. The first three come by default;
`--report-format all` writes every one:

| File | Format | For |
| --- | --- | --- |
| `octane.json` | `json` | Programs: every story, finding and OCPP message |
| `junit.xml` | `junit` | The test view of a CI system |
| `output.xml` | `robot` | Robot Framework tools, such as `rebot` |
| `report.html` | `html` | People: one page with the score, the findings and the messages |
| `report.md` | `markdown` | A pull request comment or a job summary: the stories that did not pass |
| `report.csv` | `csv` | A spreadsheet: one row for each story |

[Reports](./docs/concepts/reports.md) describes every field.

| Exit code | Meaning |
| --- | --- |
| `0` | No story failed. A skipped story does not change the code |
| `1` | A story failed |
| `2` | An I/O error, an internal error, or a run that was stopped |
| `64` | A wrong flag, configuration or story file |

### Score and trend

`octane score` turns the reports of a CSMS into a score from 0 to 1000 and a grade
from A to E. `octane trend` draws one bar for each run, so you see whether your CSMS
gets better.

The score is the mean of the 47 areas of OCPP 1.6, 2.0.1 and 2.1. An area counts by the
share of its stories that passed, so only a complete CSMS gets 1000.

```bash
octane score reports/<run-1> reports/<run-2> reports/<run-3>
octane trend reports
```

The score is OCTANE's own measure, not a certificate.
[ADR 0034](./docs/adr/0034-octane-score.md) and
[ADR 0045](./docs/adr/0045-score-over-all-areas.md) explain the formula.

## Continuous integration

The [GitHub Action](./action/README.md) runs the released image. The stories and
`octane.yml` come from your repository:

```yaml
- uses: actions/checkout@v7

- uses: evcorehq/octane/action@v0
  with:
    csms-endpoint: wss://csms.example.org/ocpp
    stories: scenarios/v16/
```

For a CSMS that wants credentials, add the inputs `security-profile` and `station-id`, and
give the password as a secret: `OCTANE_STATION_PASSWORD` in the `env` of the step.

[examples/ci](./examples/README.md) has complete workflows for GitHub Actions and
GitLab CI. [JUnit XML in CI systems](./docs/integrations/junit.md) also covers Jenkins
and Azure DevOps. To split a suite across jobs, use `--shard 1/4`.

## Stories

A story is a text file that reads like the specification:

```text
Meta
    Name:      Station boot accepted
    Id:        station_boot_accepted
    Tags:      ocpp1.6, helper, lifecycle, wire-only
    Stations:  1
    Timeout:   90s
    Depends:
      - id:    station_connection_established
        scope: per-station

Scenario: Station registers with the CSMS and is accepted
    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds
    And   station "CP01" is in the registered state
```

`Depends` names the stories that must pass first. When one of them fails, OCTANE skips
the stories that need it. See [Story syntax](./docs/concepts/story-syntax.md) and
[Dependency graph](./docs/concepts/dependency-graph.md).

## Coverage

| OCPP version | Stories | Folder | Areas |
| --- | --- | --- | --- |
| 1.6J | 82 | [scenarios/v16](./scenarios/v16) | Core, firmware, local list, remote trigger, reservation, smart charging, and the Security Whitepaper |
| 2.0.1 | 227 | [scenarios/v201](./scenarios/v201) | Security, configuration, authorization, transactions, meter values, remote control, firmware, logs, local list, reservation, smart charging, monitoring, display messages, cost, data transfer, ISO 15118 |
| 2.1 | 307 | [scenarios/v21](./scenarios/v21) and [scenarios/v201](./scenarios/v201) | 215 stories of 2.0.1 that also hold for 2.1, and 92 of its own: ISO 15118-20, payment, tariffs, bidirectional charging, distributed energy resources, battery swap, event streams |

`octane list scenarios --ocpp-version all` prints them all.

## Install

### Packages

[GitHub Releases](https://github.com/evcorehq/octane/releases/latest) has a package for
each system. The packages for Linux also install the man pages and the shell completion.

| System | File |
| --- | --- |
| Debian, Ubuntu | `octane_<version>_amd64.deb`, `octane_<version>_arm64.deb` |
| Fedora, RHEL, openSUSE | `octane-<version>-1.x86_64.rpm`, `octane-<version>-1.aarch64.rpm` |
| macOS | `octane_<version>_darwin_arm64.tar.gz` (Apple silicon), `octane_<version>_darwin_amd64.tar.gz` (Intel) |
| Windows | `octane_<version>_windows_amd64.zip` |
| Other Linux | `octane_<version>_linux_amd64.tar.gz`, `octane_<version>_linux_arm64.tar.gz` |

Debian 13 and Ubuntu 24.04, from the [repository of evcorehq](https://github.com/evcorehq/packages),
which also updates OCTANE:

```bash
sudo curl -fsSLo /etc/apt/keyrings/evcorehq.asc https://evcorehq.github.io/packages/evcorehq.asc
sudo curl -fsSLo /etc/apt/sources.list.d/evcorehq.sources https://evcorehq.github.io/packages/evcorehq.sources
sudo apt update
sudo apt install octane
```

Fedora and RHEL:

```bash
sudo curl -fsSLo /etc/yum.repos.d/evcorehq.repo https://evcorehq.github.io/packages/evcorehq.repo
sudo dnf install octane
```

macOS, with [Homebrew](https://brew.sh/):

```bash
brew tap evcorehq/tap
brew trust evcorehq/tap
brew install octane
```

Windows, in PowerShell:

```powershell
Invoke-WebRequest https://github.com/evcorehq/octane/releases/download/v0.6.0/octane_0.6.0_windows_amd64.zip -OutFile octane.zip
Expand-Archive octane.zip -DestinationPath octane
.\octane\octane.exe --version
```

### Go

With Go 1.26 or later, this installs the latest release into `$(go env GOPATH)/bin`:

```bash
go install github.com/evcorehq/octane/cmd/octane@latest
```

### Container

The image `ghcr.io/evcorehq/octane` is for amd64 and arm64.
[Distribution](./docs/distribution.md) has its tags.

### Stories

The stories are not in the packages or in the image. Clone the repository, and use the
Git tag of your version:

```bash
git clone --branch v0.6.0 https://github.com/evcorehq/octane
```

### Source

To change OCTANE itself, build it with `make build`, which writes `bin/octane`. See
[CONTRIBUTING.md](./CONTRIBUTING.md).

## What OCTANE is not

- **Not a certification.** Only the Open Charge Alliance certifies a CSMS. The
  [conformance claim](./docs/conformance-claim.md) says what a passing run means.
- **Not a CSMS**, and not a test tool for charging stations.
- **Not tolerant.** OCTANE has no exceptions for a CSMS. A deviation from the
  specification is a finding.
- **Not for OCPP-S (SOAP).** It speaks OCPP-J only.

## Documentation

| Read | To |
| --- | --- |
| [Website](https://evcorehq.github.io/octane/) | Learn OCTANE with guides and references |
| [Getting started](./docs/getting-started.md) | Make a first run |
| [Write a control adapter](https://github.com/evcorehq/octaneadapters/blob/main/docs/write-an-adapter.md) | Connect OCTANE to your CSMS |
| [CLI reference](./docs/cli-reference.md) | Look up a command or a flag |
| [Configuration](./docs/configuration.md) | Set up `octane.yml` and the environment |
| [Architecture](./ARCHITECTURE.md) | Understand the design and its principles |
| [Decision records](./docs/adr/) | See why it is built this way |
| [Changelog](./CHANGELOG.md) | See what changed |

## Contributing

Stories, keywords, fixes and documentation are welcome.
[CONTRIBUTING.md](./CONTRIBUTING.md) has the rules, and
[docs/testing.md](./docs/testing.md) says which tests a change needs.

```bash
make install-tools    # the linter versions that CI uses
make check            # lint, tests and build (needs Docker and bats)
make help             # every other target
```

By opening a pull request you accept the
[Contributor License Agreement](./CLA.md). The [Code of Conduct](./CODE_OF_CONDUCT.md)
applies to everyone who takes part.

## Security

Report a vulnerability in private, as the [security policy](./SECURITY.md) says. Do not
open an issue for it.

## License

[MIT](./LICENSE), copyright Alexis Sánchez.

OCTANE is not affiliated with or endorsed by the Open Charge Alliance, LF Energy or
CitrineOS.
