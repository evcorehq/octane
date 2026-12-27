---
sidebar_position: 3
---

# Story Grammar

This page is the formal syntax reference for `.story` files. For a
conceptual tour see [Stories](../concepts/stories.md); for a guided build
see [Authoring your first story](../authoring/first-story.md).

## Lexical rules

- A story is a UTF-8 text file with the `.story` extension.
- **Indentation is significant.** Nesting is expressed with leading
  spaces.
- **Tab characters are forbidden** anywhere in the file. The parser
  rejects them.
- A line whose first character after the spaces is `#` is a comment. A comment or an
  empty line can stand between any two lines. No comment can follow text on a line.
- The parser is a hand-written recursive-descent parser with no
  third-party dependency. On error it reports a line and column.

## Document structure

```text
story        = [ comment-block ] meta-section
               [ background-section ]
               [ setup-section ]
               scenario-section { scenario-section }
               [ teardown-section ]
```

| Section | Required | Contents |
|---|---|---|
| `Meta` | yes | Key/value declarations (see below). |
| `Background` | no | `Given` steps shared by the scenario. |
| `Setup` | no | Steps run before the scenario. |
| `Scenario:` | yes, one or more | A title line plus steps. The scenarios run in order, on the same connections. |
| `Teardown` | no | Cleanup steps, run regardless of outcome. |

Each section needs one step at least.

## `Meta` keys

```text
Meta
    Name:        <human-readable title>
    Id:          <stable identifier>
    Spec-Ref:    <OCPP section(s)>          # required for conformance stories
    Tags:        <tag>, <tag>, …
    Stations:    <integer>
    Timeout:     <duration>                 # e.g. 30s, 90s
    Parameters:  <name>, <name>, …
    Cache-TTL:   <duration>                 # optional
    Depends:
      - id:    <story-id>
        scope: per-station | per-run | global
```

| Key | Required | Notes |
|---|---|---|
| `Name` | yes | Display title. It cannot be empty. |
| `Id` | yes | It cannot be empty. Used by dependencies, cache key, and reports. |
| `Spec-Ref` | conditional | **Required** for conformance stories; **forbidden** for `helper` stories. |
| `Tags` | yes | Comma-separated; see [tags](#tags). |
| `Stations` | yes | Number of stations, from 1 to 10000. Their names are `CP01`, `CP02`, …. |
| `Timeout` | no | A Go duration above zero. The longest time for the story and its prerequisites, without the Teardown. Then the story stops and fails. It must leave time for each step. |
| `Parameters` | no | Names interpolated into steps as `{name}`, without a type. |
| `Cache-TTL` | no | A Go duration above zero. Time-based cache invalidation for this story. |
| `Depends` | no | List of prerequisites, each an `id` + `scope`, on the lines below the key. |

A key can stand only once.

### The helper/conformance rule

The parser enforces a hard invariant:

- a story **tagged `helper`** must **omit** `Spec-Ref`;
- a story **not tagged `helper`** must **include** `Spec-Ref`.

This keeps the conformance set honest: only stories that cite a
specification section count as conformance tests.

## Tags

Recognized classification tags include `wire-only`, `multi-station`,
`operator-assisted`, `helper`, and `pure-protocol`. Free-form domain tags
(`boot`, `lifecycle`, `transaction`, `reservation`, `csms-initiated`,
`charging`, …) are also allowed and useful for filtering.

## Steps

```text
step = ( "Given" | "When" | "Then" | "And" | "But" ) WS step-text
```

- `Given` introduces a precondition (typically in `Background`).
- `When` performs an action.
- `Then` asserts an outcome.
- `And` / `But` continue the step above.

Each step's text is matched against the [keyword](../authoring/keywords-reference.md)
registry. A step that matches no keyword fails the story.

### Values in step text

- A quoted value is one word, even when it holds spaces. The keyword
  gets it without the quotes: `station "CP01"` and `station CP01` give
  the same value. A backslash escapes a quote inside the value.
- A duration is a number and a unit in words, such as `30 seconds`,
  `1 minute` or `500 milliseconds`, or a Go duration such as `30s`.
  The units are millisecond, second, minute and hour, singular or plural.

### Long steps

A step may wrap onto the next lines. A line with no step keyword that is
indented deeper than the keyword above it continues that step:

```text
    When  the CSMS sends RemoteStopTransaction with transactionId {transactionId}
          to station "CP01" within 30 seconds
```

The next lines may hold a colon, such as a payload in JSON.

A line with no step keyword at the same indent as the steps, such as
`Disconnect station "CP01"` in `Teardown`, is a step of its own.

### Requirements

A step can end with the requirements that it enforces, in square brackets. The
report names them when the step fails:

```text
    Then  the CSMS answers {"status": "Rejected"} within 10 seconds [Q01.FR.04]
```

Write an id, a use case or a section, such as `M01.FR.07`, `C16`,
`OCPP 1.6 section 4.2` or `Part 4 section 4.2.2`, with a comma between two of them.
Each one must exist in every OCPP version in the `Tags`.

### Parameter interpolation

Parameters declared in `Meta` are substituted where they appear in step
text: bare for numeric placeholders, quoted for strings.

```text
Meta
    Parameters:  connectorId, idTag

Scenario: ...
    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    And   station "CP01" sends Authorize with idTag "{idTag}"
```

## `Depends` scopes

| Scope | Behavior |
|---|---|
| `per-station` *(default)* | Runs once per station handle. |
| `per-run` | Runs once per run. |
| `global` | Runs once across the cache validity window. |

See [dependency graph & caching](../concepts/dependency-graph.md) for how
the runner resolves and caches dependencies.

## Complete example

```text
# A conformance story with a dependency and parameters.
Meta
    Name:        Connector reservation faulted
    Id:          connector_reservation_faulted
    Spec-Ref:    OCPP-J 1.6 -5.13 ReserveNow
    Tags:        ocpp1.6, reservation, csms-initiated, wire-only
    Stations:    1
    Timeout:     90s
    Parameters:  connectorId, valid_idTag, reservationId
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: CSMS handles a Faulted reservation response
    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Faulted"
    And   the CSMS accepts the response without error within 5 seconds

Teardown
    Disconnect station "CP01"
```

## Next

- **[Keywords reference](../authoring/keywords-reference.md)** — the step
  vocabulary.
- **[Stories](../concepts/stories.md)** — the conceptual overview.
