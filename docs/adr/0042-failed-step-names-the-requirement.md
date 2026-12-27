# ADR 0042: A Failed Step Names the Requirement It Enforces

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** III (Stories Are the Source of Truth) —
  strengthened; IV (Determinism) — kept; XI (Conformance Is Verified On the
  Wire) — kept
- **Amends:** ADR 0034 (findings of a story)

## Context

A story names its test case and use case in `Spec-Ref`. A failed step said only
what was wrong: `want "Rejected", got "Accepted"`. The exact requirement, such
as M01.FR.07, was in the comments of some stories, and in no report. The owner of
a CSMS had to search the specification to learn which rule the CSMS broke.

A strict test tool must say which rule it enforces, for every failure.

## Decision

### 1. A step can name its requirements

The requirements stand in square brackets at the end of the step:

```story
Then the CSMS answers {"status": "Rejected"} within 10 seconds [Q01.FR.04]
And  the CSMS sends nothing to station "CP01" for 5 seconds [E05.FR.09, E05.FR.10]
```

They are not part of the text that a keyword gets.

### 2. How to write a requirement

| Reference | Where |
| --- | --- |
| `M01.FR.07` | a requirement of OCPP 2.0.1 or 2.1 Part 2, or of the OCPP 1.6 Security Whitepaper |
| `FR.04` | a general requirement of OCPP 2.0.1 or 2.1 Part 2 |
| `C16` | a use case, when the specification gives the rule no id |
| `OCPP 1.6 section 4.2` | OCPP 1.6, which has no ids |
| `OCPP-J 1.6 section 4.2` | OCPP-J 1.6 |
| `Security Whitepaper section 5.1` | the messages of the Security Whitepaper |
| `Part 4 section 4.2.2` | OCPP-J 2.0.1 or 2.1 |

OCTANE has the list of all references of each version. A story with one that does
not exist in every version of its `Tags` does not parse. So a typing error cannot
reach a report.

### 3. A keyword has a default

A keyword that always checks the same rule names it in `Keyword.Requirement`. For
example, `station {station} connects to the CSMS` enforces the section about the
WebSocket handshake. The brackets of the step win over the default.

A keyword can also find that the CSMS broke another rule than the one of the
step, such as an answer that is not a valid frame. It returns an
`api.RequirementError`, and that requirement wins over both. `the CSMS answers
within {timeout}` of OCPP 2.x uses it too: the message that the station sent
decides the rule, such as J02.FR.19 for TransactionEvent.

A test checks that every step of a shipped story that checks the CSMS names a
requirement.

### 4. When a failure names no requirement

- The setup is wrong (ADR 0034): the CSMS broke nothing.
- An earlier step failed, so this step had nothing to check
  (`api.MissingStepError`).
- The CSMS does not support the function.

### 5. Reports

The text of a finding starts with the requirements, after the step:

```text
step "the CSMS answers {...}": Q01.FR.04: status: want "Rejected", got "Accepted"
```

So the terminal, Robot Framework and the terminal interface all show them. In
`octane.json` and in `--progress json`, a finding has the new optional field
`requirements`, a list. A `step-finished` event has it too. The schema version
does not change, because the field is an addition.

## Consequences

- The author of a story names the rule beside the check, and a reviewer can
  compare the two.
- The lists of references must follow the errata of the specification. They hold
  ids and section numbers only, no text of the specification (ADR 0014).
- The verdict of a story does not change.

## Alternatives

- **Read the requirement from the comments of the story.** A comment is for
  people. OCTANE cannot tell which step it belongs to.
- **One list of requirements in Meta.** It would not say which step enforces
  which requirement.
- **Only defaults on keywords.** Most OCPP 2.x steps are general, such as `the CSMS
  answers {...}`. Only the story knows the rule.
