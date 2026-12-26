# ADR 0043: Every Report Format Is Written From One Model

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept: the
  flag has an input of the action; IV (Determinism) — kept: the same result gives
  the same files
- **Amends:** ADR 0009 and ADR 0024 (`output.xml` has more facts), ADR 0038 (the
  skip in other formats)

## Context

OCTANE writes `octane.json` and Robot Framework's `output.xml`. Most CI systems
read neither. GitLab, Jenkins and Azure DevOps show test results from JUnit XML.

The two writers also shared too little. Each one made its own cause chain and its
own counts, each took its own options, and the credentials were removed in several
places. A third format would have copied that work once more.

## Decision

### 1. One model, one function for each format

`model.FromRunner` makes one `model.Report` from the result of a run. It does all
work that is not about a format: the counts, the pass rate, the score of the run,
the category of each story, the cause of a skip, and the removal of credentials.

A format is a package with the function `Write(io.Writer, *model.Report) error`,
and one line in `report.Formats`. It decides nothing about the results.

A run writes each file to memory first. A format that fails does not stop the
others, and leaves no part of a file. The reports are written before the exit code
is decided, so a failed run has them too.

### 2. The formats

| Name       | File          | For                                          |
|------------|---------------|----------------------------------------------|
| `json`     | `octane.json` | The record of the run, and OCTANE            |
| `junit`    | `junit.xml`   | CI systems                                   |
| `robot`    | `output.xml`  | Tools of the Robot Framework                 |
| `html`     | `report.html` | People: every story, with its messages       |
| `markdown` | `report.md`   | The summary of a CI job, and pull requests   |
| `csv`      | `report.csv`  | Spreadsheets and other programs              |

`--report-format` selects them, and `all` stands for all. The action has the input
`report-formats`. The default is `json`, `junit` and
`robot`. `octane.json` is always
written, because `compare`, `score`, `trend` and `--failed-from` read it.

`octane.json` keeps `schemaVersion` 1. This change only adds fields.

### 3. The identity of a story

CI systems follow a test from build to build by its name. So the name must be the
same in every run and in every shard, and no two stories may share it.

The label of a story is its id and its scope: `boot_accepted (CP01)`. The scope of a
story that runs once in each run is the id of the run, which changes each time. The
label has `run` in its place. The class is the OCPP version and the category, such
as `OCPP 1.6.Core`. The Robot Framework test has the same label.

The category is the area that `octane score` uses (ADR 0034). A story without a
`Spec-Ref` is in the category `Helper`.

A prerequisite can run in more than one shard. The name of the JUnit suite holds
the shard, so a CI system that merges the shards keeps both results.

### 4. The outcome of a story in JUnit XML

| OCTANE                                        | JUnit                    |
|-----------------------------------------------|--------------------------|
| passed                                        | no child element         |
| failed, `wire`                                | `<failure type="wire">`  |
| failed, `skip`: a person decided it (ADR 0038) | `<failure type="skip">` |
| failed, `setup`: the test setup is wrong      | `<error type="setup">`   |
| skipped: a prerequisite failed                | `<skipped>`              |

`summary.failed` in `octane.json` still counts the setup errors, and
`summary.errors` says how many of them there are. The exit codes do not change.

JUnit XML has no official schema. The file keeps the schema of the Jenkins xUnit
plugin, the strictest one in use. That schema has no properties in a `<testcase>`.
So the facts about the run are properties of the suite, and those about a story are
lines in its `<system-out>`.

### 5. The formats for people

`report.html` is one file. It runs no script, loads nothing, and forbids both with a
Content Security Policy. The filter is CSS. Jenkins blocks the style of a page by
default, and the page can be read without it.

`report.md` lists the stories that did not pass, at most 25 for each outcome, and
cuts long messages. So it fits in a GitHub comment, which may have 65,536
characters. The action adds it to the summary of the job.

`report.csv` has the facts about the run in each row, so the files of several shards
can be put together.

A message can hold text of the CSMS, which OCTANE does not trust. HTML escapes it.
Markdown has it in a code span, where it makes no link and no mention. In CSV, a
cell that a spreadsheet would run as a formula starts with an apostrophe.

### 6. No credentials, and traces only where they help

A finding can quote an address or a header. The model removes the user and the
password of an address, the credentials of an `Authorization` header, JSON Web
Tokens, and the fields of a payload that hold a credential. In a trace it also removes the
value of `AuthorizationKey` and `BasicAuthPassword`, which `ChangeConfiguration` and
`SetVariables` send. Every format gets the text after that.

The name of the CSMS in a report is the name of the connection profile. Without a
profile it is the scheme and the host of the address, never the path, the query or
the user.

Wire traces are in `octane.json`, `output.xml` and `report.html`. `junit.xml`,
`report.md` and `report.csv` have none, because more people see them.

## Consequences

- A run writes one more file by default.
- `output.xml` now has the cause of a skipped story, its tags, its `Spec-Ref` and
  the facts about the run. ADR 0024 left the cause out.
- A Robot test of a story that runs once in each run has a new name:
  `id (run)` in place of `id (<run id>)`. No story of this repository is one.
- The Go API changes: `report.JSONOptions`, `report.RobotXMLOptions`,
  `reportjson.WriteJSON` and `robotxml.WriteRobotXML` are gone. `model.FromRunner`
  and `report.WriteFiles` replace them.
- The tests check `output.xml` and `junit.xml` against copies of the schemas, so
  the tests need `xmllint`. OCTANE itself needs nothing new.

## Alternatives

- **Make JUnit XML from `octane.json` with another tool.** Every user would need the
  tool, and its mapping would not know a setup error from a failure.
- **A plugin interface for formats.** There is one kind of input and one kind of
  output. A list of functions is enough.
- **Count a recorded skip as skipped in JUnit XML.** The CI system would show a
  green result for a story that ADR 0038 counts as failed.
