# ADR 0034: A Score for a CSMS

- **Status:** Accepted
- **Date:** 2026-12-26
- **Amended:** 2026-12-27 — a story whose `Spec-Ref` names no known section
  does not count, and the score names it (section 3). A certificate with an
  unknown OCPP version is an error (section 6). A `502` without `csms_refused`,
  a value that the control contract does not take, and a step that finds no
  earlier step are setup failures (section 2)
- **Amended by:** ADR 0045 — one score over all areas of all OCPP versions, each area
  with the share of its stories that passed. It replaces the formula, the scope and the
  comparison of this ADR
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept;
  IV (Determinism) — kept, see section 7; V (Stdlib-Heavy) — kept, no new
  dependency; XI (Conformance Is Verified On the Wire) — kept, see section 2
- **Amends:** ADR 0026, section 4 (which adapter errors are setup failures),
  and the JSON report

## Context

`octane run` says which stories passed. A person who wants to know how good a
CSMS is counts them. The share of passed stories is a poor measure:

- Smart charging has many stories and booting has few, so the count follows the
  number of stories that OCTANE has, not what matters.
- One area that does not work at all disappears among the areas that do.
- A story that could not run is not a failure, and not a success either.
- A CSMS without reservations by design is not a CSMS with broken
  reservations.
- One number without its uncertainty invites comparisons that mean nothing.

## Decision

### 1. One score for each OCPP version

`octane score <report>...` reads one or more `octane.json` files and gives each
OCPP version a score from 0 to 1000. The scores of two versions are never
combined. The command contacts no CSMS and runs no story.

The score is calculated in four steps.

1. **Story.** 1 when it passed, 0 when it did not. With more runs it is the
   share of the runs that passed.
2. **Use case.** The mean of its stories. The first section or use case in the
   `Spec-Ref` of a story names it. A `helper` story has no `Spec-Ref` and does
   not count.
3. **Area.** The weighted mean of its use cases. An essential use case has
   weight 2, any other one weight 1.
4. **Version.** The power mean of its areas with exponent 0.5:

   ```text
   score = 1000 * ( sum(w * sqrt(s)) / sum(w) )^2
   ```

   where `s` is the value of an area, and `w` the square root of the sum of the
   weights of its use cases.

The exponent makes a weak area cost more than a plain mean does: an area at 0
cannot be hidden by the others. The square root in `w` lets a large area count
more than a small one, but not in proportion to its number of stories.

The areas and the essential use cases come from the published specifications:

| Version | Areas | Essential |
| --- | --- | --- |
| 1.6 | The feature profiles of OCPP 1.6. The Security Whitepaper is four areas: station security, signed firmware, certificates, security log | The Core profile |
| 2.0.1, 2.1 | The functional blocks of Part 2, and Transport for Part 4 | The use cases of the basic implementation in the specification, and Transport |

### 2. Wire failures and setup failures

Each failed story in `octane.json` gets the field `failure`:

| Value | The first step that failed |
| --- | --- |
| `wire` | saw something on the wire that the specification does not allow, or did not see what it requires |
| `setup` | could not do its work, because the test setup is wrong |

The first failure decides, since the later ones often follow from it. These are
setup failures: the control adapter cannot be reached, or answers with an error
other than `501` and `502 csms_refused`; no keyword matches the step, or a
parameter of it is missing or empty; the step needs an earlier step that the run
does not have, as when one file runs without its prerequisites.

`502 csms_refused` is no setup failure. The adapter passed on a valid request
and the CSMS refused it, so the message that the specification requires never
came. ADR 0026 section 4 listed `502` with the setup failures; this changes
only its class, not the status of the story.

The status stays `failed` in both cases, and the exit code of `octane run` does
not change.

A skipped story gets the field too, when a failure is the reason: the class of
the prerequisite that failed, or `setup` when the run was stopped. A skipped
story without it could not run against this CSMS (ADR 0026).

Each story also gets the field `specRef`, so that a report is enough to
calculate a score. Both fields are new and optional, and `schemaVersion` stays
1.

### 3. What is not proven

A skipped story and a setup failure prove nothing. They add 0 to the score. A
second number, "could reach", is the score when each of them passes. A CSMS
cannot raise its score by leaving stories out.

A story whose `Spec-Ref` names no known section or use case has no area and no
weight, so it does not count. The score names it as "not rated". When every
story is such a story, the command ends with an error.

### 4. Scope

An area that a CSMS does not have at all is not wrong behaviour. It leaves the
score:

- when every story of it was skipped in every run; or
- when `--out-of-scope <version>:<area>` names it.

These rules keep the scope honest:

- An area with an essential use case never leaves.
- `--out-of-scope` is refused for an area in which a story passed, because the
  CSMS then has it.
- A story that was skipped because of a failure (section 2) does not count as
  absent: the failure would hide the area.
- The scope is printed beside the score, as "7 of 10 areas", with the names of
  the areas that are left out.

### 5. Grades

| Grade | Score |
| --- | --- |
| A | 900 or more, and every essential story passed in every run |
| B | 750 or more |
| C | 600 or more |
| D | 400 or more |
| E | less than 400 |

A CSMS that fails an essential story gets at most a B.

### 6. Certificates

OCPP certificates are given for profiles, and a CSMS may need only some of
them. `--certificates <file>` names a JSON file that lists, for each
certificate, its cases, the stories that prove each case, and whether the case
is mandatory:

```json
{
  "certificates": [
    {
      "ocppVersion": "2.0.1",
      "name": "Core",
      "cases": [
        { "id": "case-1", "mandatory": true, "stories": ["chargingstation_boot_accepted"] }
      ]
    }
  ]
}
```

Each certificate then gets a score with the same formula over its own stories,
the number of mandatory cases that passed, and "ready" when all of them did. A
case passes when each of its stories passed in every run. A story that no
report has did not pass.

An `ocppVersion` that OCTANE does not know is an error. A certificate for a
version that the reports do not have is left out, so one file can serve all
versions.

The two answers can differ: a CSMS without reservations keeps its score, and is
not ready for a certificate that requires them.

OCTANE ships no such file. The list of cases belongs to a third-party test
catalog, which ADR 0014 keeps out of this repository. "Ready" is no
certificate, and the output says so.

### 7. How far to trust it

The weights are a choice. So the command calculates the score 4,000 times more,
each time with every weight multiplied by its own random factor between 0.5 and
1.5, and prints the range that holds the middle 95% of the results. The
generator has a fixed seed, so the same reports always give the same output.

`--against <report>` calculates a second CSMS and says which one ranks higher.
Both are calculated over the stories that both have, in the areas that are in
the scope of both, with the same random weights. One ranks higher only when it
wins in at least 95% of the calculations. Otherwise they tie.

The output names what the number depends on:

- the version of the formula, 1 for this ADR;
- the number of stories, and a short hash of their ids;
- the number of runs. A story from the cache did not run, and does not count as
  a run. A score that is published needs three runs, and the command says so
  when there are fewer.

Two scores are comparable only with the same formula version and the same hash.
Any change to sections 1, 3, 4 or 5 needs an ADR and a new formula version.

### 8. Where it shows

`pkg/score` holds the formula and knows nothing about files or terminals. The
command comes first (ADR 0033): `octane score` prints text, or JSON with
`--format json`. The action gets the input `score`, and `octane tui` shows the
same result for the report that it has open.

Exit codes: 0 when a score was calculated, whatever it is, and 64 for a report
or a flag that is wrong.

## Alternatives considered

- **The share of passed stories.** Rejected for the reasons in Context.
- **A plain mean of the areas (exponent 1).** A CSMS with a dead area can still
  look good.
- **A geometric mean (exponent 0).** One area at 0 gives a score of 0, so two
  CSMSs with one dead area each cannot be told apart.
- **Leave skipped stories out.** A CSMS could raise its score by offering no way
  to test its weak spots.
- **A Rasch model,** which measures the difficulty of each story from the
  results of many CSMSs. It needs about 30 of them. It can become a later
  version of the formula.
- **One number over all OCPP versions.** It would punish a CSMS for a version
  that it does not claim to support.
- **Weights from a certification catalog.** ADR 0014 forbids it.

## Consequences

### Positive

- The score is reproducible from the report files alone.
- It says what is missing: areas out of scope, stories that are not proven, and
  how much the choice of weights matters.
- `failure` tells a person whether to look at the CSMS or at the test setup.

### Negative

- Reports from before this ADR have no `specRef` and cannot be scored. The
  command says so.
- A story that is wrong now lowers a score. A story that fails without a broken
  rule of the specification must be corrected first.
- A run with a filter or a shard gives a score of only its stories. The hash of
  the story set shows it.

### Neutral

- The score is no certification, and does not measure speed or capacity
  (`docs/conformance-claim.md`).

## References

- ADR 0014: intellectual property and authoring guidelines
- ADR 0018: determinism
- ADR 0021 and ADR 0026: control contract, and steps that cannot run
- ADR 0033: the command line comes first
