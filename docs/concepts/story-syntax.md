# Story DSL Syntax Reference

OCTANE test scenarios are written in `.story` files using a structured
plain-text DSL. Each file describes one test: its metadata, prerequisite
state, and the Gherkin-style steps that exercise the CSMS wire behavior.

---

## File layout

A `.story` file follows this section order:

```text
[comments]
Meta
    <key-value entries>

[Background]
    <steps>

[Setup]
    <steps>

Scenario: <title>
    <steps>

[Scenario: <additional-title>]
    <steps>

[Teardown]
    <steps>
```

Rules:

- **Meta** is the only mandatory section and must come first (after optional
  file-level comments).
- At least one **Scenario** is required.
- **Background**, **Setup**, and **Teardown** are optional.
- Sections appear in the order shown above; extra Scenario sections follow
  the first.

---

## Comments

Lines beginning with `#` are comments and are ignored by the parser.
Comments may appear at the top of the file (before `Meta`) and between
sections. Inline comments (trailing `#` on a content line) are not
supported.

```story
# This is a file-level comment explaining the test purpose.

Meta
    Name: My Test
```

---

## Meta section

The Meta section declares structured metadata about the test. Each entry is
indented with exactly four spaces and uses the form `Key: value`.

### Required keys

| Key        | Type         | Description                                                                                                  |
|------------|--------------|--------------------------------------------------------------------------------------------------------------|
| `Name`     | free text    | Human-readable name for the test (displayed in reports).                                                     |
| `Id`       | `snake_case` | Stable identifier used in `Depends` references. Must be unique across the test suite.                        |
| `Tags`     | CSV          | Comma-separated list of tags. At least one is required. The `helper` tag is structural (see Spec-Ref rules). |
| `Stations` | integer >= 1 | Number of charging-station handles the test requires.                                                        |

### Optional keys

| Key          | Type            | Default          | Description                                                                                                                                   |
|--------------|-----------------|------------------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| `Spec-Ref`   | free text       | (none)           | OCPP specification section reference (e.g. `OCPP-J 1.6 -4.2 BootNotification`). Required for conformance stories; forbidden for helper stories. |
| `Timeout`    | Go duration     | (none)           | The longest time for the story and its prerequisites, without the Teardown. Then the story stops and fails. It must leave time for each step.   |
| `Parameters` | CSV identifiers | (none)           | Comma-separated list of parameter names that the story accepts from `octane.yml`.                                                             |
| `Cache-TTL`  | Go duration     | no limit         | Cache validity window for this story's result.                                                                                                |
| `Depends`    | YAML list       | (none)           | Prerequisite stories (see Depends block).                                                                                                     |

### Spec-Ref and helper-tag rules

- Stories tagged `helper` must **not** have `Spec-Ref`.
- Stories without the `helper` tag **must** have `Spec-Ref`.

### OCPP version tags

The tags `ocpp1.6`, `ocpp2.0.1` and `ocpp2.1` declare the OCPP version of a
story. A story without one runs in the version of `--ocpp-version`, or in OCPP 1.6. A story with more than one of them runs once in each version. The run for
the first one keeps the `Id`. The others have the version after it in the report,
for example `chargingstation_boot_accepted@2.1`
([ADR 0030](../adr/0030-ocpp-2-1-stories.md)).

```story
# Conformance story — Spec-Ref required, no helper tag.
Meta
    Name:      Cold boot sequence accepted
    Id:        boot_sequence_accepted
    Spec-Ref:  OCPP-J 1.6 -4.2 BootNotification
    Tags:      ocpp1.6, boot, lifecycle, wire-only
    Stations:  1
    Timeout:   30s
```

```story
# Helper story — no Spec-Ref, helper tag required.
Meta
    Name:     Station connection established
    Id:       station_connection_established
    Tags:     helper, lifecycle
    Stations: 1
    Timeout:  10s
```

---

## Depends block

The `Depends` key introduces a YAML-style list of prerequisite stories. Each
entry is a bullet starting with `- id:` indented at eight spaces (two levels).

```story
    Depends:
      - id:    station_boot_accepted
        scope: per-station
      - id:    another_prerequisite
        scope: per-run
```

### Depends entry fields

| Field   | Required | Values                             | Default       |
|---------|----------|------------------------------------|---------------|
| `id`    | yes      | `snake_case` story identifier      | —             |
| `scope` | no       | `per-station`, `per-run`, `global` | `per-station` |

Scope meanings:

- `per-station` — prerequisite runs once per station handle in the test.
- `per-run` — prerequisite runs once per `octane run` invocation.
- `global` — prerequisite runs once within the result cache validity window.

---

## Step keywords

Steps inside Background, Setup, Scenario, and Teardown sections use standard
Gherkin keywords, indented with four spaces:

| Keyword | Meaning                                   |
|---------|-------------------------------------------|
| `Given` | Establishes a precondition.               |
| `When`  | Describes an action or event.             |
| `Then`  | Asserts an expected outcome.              |
| `And`   | Continues the preceding keyword's intent. |
| `But`   | Introduces a negative continuation.       |

Teardown sections may also use bare action lines (no keyword prefix) for
cleanup commands such as `Disconnect station "CP01"`.

```story
Scenario: Station registers with the CSMS
    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds
    And   station "CP01" is in the registered state
```

### Requirements

A step can end with the requirements that it enforces, in square brackets. When
the step fails, the report names them (ADR 0042):

```story
    Then  the CSMS answers {"status": "Rejected"} within 10 seconds [Q01.FR.04]
    And   the CSMS sends nothing to station "CP01" for 5 seconds [E05.FR.09, E05.FR.10]
```

A requirement is an id of the specification, such as `M01.FR.07`, a use case, such
as `C16`, or a section: `OCPP 1.6 section 4.2`, `OCPP-J 1.6 section 4.2`,
`Security Whitepaper section 5.1` or `Part 4 section 4.2.2`. It must exist in each
OCPP version in the `Tags`, or the story does not parse.

Many keywords have a requirement of their own, which the brackets replace. A step
that checks nothing of the CSMS, such as `station "CP01" sends Heartbeat`, needs
none.

---

## Parameters

Parameters allow story steps to reference values provided at runtime via
`octane.yml`. Declare parameter names with `Parameters:` and reference them
in step text with `{name}` syntax.

```story
Meta
    Name:       Connector reservation faulted
    Id:         connector_reservation_faulted
    Spec-Ref:   OCPP-J 1.6 -5.13 ReserveNow
    Tags:       reservation, wire-only
    Stations:   1
    Parameters: connectorId, idTag

Scenario: CSMS handles a Faulted reservation response
    When  the CSMS sends ReserveNow with connectorId {connectorId}
          and idTag "{idTag}" to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Faulted"
```

Every `{placeholder}` in step text must be declared in `Parameters:`. The
parser reports an error for any undeclared placeholder. A placeholder
name is an identifier (a letter or `_`, then letters, digits or `_`), so
a JSON object in a step, such as `{"idTag": "ABC"}` in a raw frame, is
not a placeholder.

---

## Parallel blocks (reserved)

The `Parallel` / `End-Parallel` keyword pair is reserved for future
concurrent multi-station orchestration. Steps inside a Parallel block are
currently flattened into the enclosing scenario's step list. Both keywords
stand at the start of a line, and the steps between them have four spaces.

```story
Scenario: Concurrent authorization
    Given station "CP02" connects to the CSMS
Parallel
    When  station "CP01" sends Authorize with idTag "{idTag}"
    And   station "CP02" sends Authorize with idTag "{idTag}"
End-Parallel
    Then  the CSMS responds to Authorize with idTagInfo.status "Accepted" within 30 seconds
```
