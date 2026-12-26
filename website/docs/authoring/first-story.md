---
sidebar_position: 1
---

# Authoring Your First Story

This walkthrough builds a real conformance story from scratch — the
plug-in-first transaction start — explaining each section as it goes. By
the end you will have a story you can validate and run against a CSMS.

## 1. Pick the behavior and find its spec section

Conformance starts with the specification. We will test the **plug-in-first
transaction start**: the driver plugs in *before* presenting a token, the
connector moves to `Preparing`, the station authorizes, then starts the
transaction. That touches three OCPP 1.6 sections: StatusNotification
(4.9), Authorize (4.1), and StartTransaction (4.8).

Every conformance story must record this traceability in `Spec-Ref`.

## 2. Write the `Meta` block

```text
Meta
    Name:        Transaction start plugin-first accepted
    Id:          transaction_pluginfirst_accepted
    Spec-Ref:    OCPP-J 1.6 -4.9 StatusNotification, -4.1 Authorize, -4.8 StartTransaction
    Tags:        transaction, charging, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop
```

- `Id` is the stable identifier used by dependencies, the cache, and
  reports.
- `Spec-Ref` is mandatory here because this is a conformance story (a
  [helper](../concepts/stories.md) would omit it and add the `helper` tag).
- `Parameters` declares inputs interpolated into steps as `{connectorId}`,
  `"{valid_idTag}"`, and `{meterStart}`. The values are in
  `octane.yml`, and `--param` replaces one.
- This story sets up its own station. A story can also name others that must pass
  first, with `Depends`. See [dependency graph](../concepts/dependency-graph.md).

## 3. Set up the `Background`

`Background` holds the `Given` preconditions. Some preconditions are
external: a station cannot provision an `idTag` over the wire. The story states
it as an operator step, which a [control adapter](../test-your-csms/index.mdx) or
a person does.

```text
Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"
```

## 4. Write the `Scenario` steps

Each step maps to a [keyword](./keywords-reference.md). `When` performs an
action; `Then` / `And` assert the response.

```text
Scenario: Plug-in precedes authorization; transaction starts cleanly
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends Authorize with idTag "{valid_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Accepted" within 30 seconds

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{valid_idTag}" and meterStart {meterStart}
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Accepted" within 30 seconds
    And   the StartTransaction response assigns a positive transactionId

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Charging"
    Then  the CSMS acknowledges the status within 10 seconds
```

## 5. Clean up with `Teardown`

`Teardown` runs regardless of how the scenario ended. This one ends the
transaction, so that the id token is free for the next story.

```text
Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
```

## 6. Validate before running

Parse and structurally check the story without touching a CSMS:

```bash
octane validate stories scenarios/v16/transaction_pluginfirst_accepted.story
```

You will get one line per file:

```text
OK: scenarios/v16/transaction_pluginfirst_accepted.story
```

An invalid file reports `ERROR: <path>: <message>` and the command exits
non-zero.

:::warning Tabs are not allowed
The `.story` parser is whitespace-significant and rejects tab characters.
Indent with spaces. `octane validate` will flag the problem with a line
and column.
:::

## 7. Run it

```bash
octane run scenarios/v16 --story transaction_pluginfirst_accepted \
    --csms-endpoint ws://localhost:9210
```

`--story` also runs the stories under `Depends:`. A path to one
`.story` file runs that file alone, and a step that needs an earlier story fails.

OCTANE runs the scenario and prints a summary and the report location. To watch
the messages while they are sent, run it in [`octane tui`](../operations/tui.md).

## How a step finds its keyword

If a step does not match any registered keyword, the story fails with the closest
suggestion. To check a step before the run:

```bash
octane keywords resolve "station \"CP01\" sends Heartbeat"
```

## Next

- **[Keywords reference](./keywords-reference.md)** — the full vocabulary
  of steps.
- **[Multi-station patterns](./multi-station-patterns.md)** — scenarios
  with more than one station.
- **[Story grammar](../reference/story-grammar.md)** — the formal syntax.
