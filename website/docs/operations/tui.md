---
sidebar_position: 1
---

# The Terminal Interface

`octane tui` is a full screen to choose stories, run them, and read every OCPP
message while it is sent. It works over SSH, with the keys of vim, the arrows or
the mouse.

![The terminal interface during a run: the stories on the left, the steps and the OCPP messages of the selected story on the right](/img/tui/run.png)

It runs the stories as `octane run` does and writes the same reports. Everything
that it does is also a command, so what you try here you can put in a script: `y`
copies the command.

## Open it

```bash
octane tui scenarios --ocpp-version all --csms-endpoint ws://localhost:9210
```

The terminal needs 80 columns and 24 lines. It takes the flags of
[`octane run`](../reference/cli.md#octane-tui), such as `--connection`,
`--control-endpoint` and the filters. Without `--csms-endpoint` it shows the
stories and earlier reports, and runs nothing.

## Choose the stories

| Key | Does |
|---|---|
| `/` | Search for words |
| `f` | Filter by words, section of the specification, OCPP version and tags |
| `space` | Mark a story |
| `a` | Mark every story of the list |

![The filter form](/img/tui/filter.png)

## Run them

| Key | Does |
|---|---|
| `r` | Run the marked stories, or the selected one |
| `R` | Run every story of the list |
| `F` | Run the failed stories again |
| `s` | Stop. The story that runs still cleans up. |

The cursor follows the run until you move it. `1` follows it again.

## Find out why a story failed

The pane **Failures** lists the stories that failed, with the reason. Select one
to see its steps and messages. `enter` opens a message in full, and `z` makes a
pane fill the screen.

![One OCPP message in full](/img/tui/message.png)

`>` is a message from the station to the CSMS, `<` one from the CSMS.

## After the run

| Key | Does |
|---|---|
| `S` | The [score](./score.md) of the CSMS |
| `t` | How the results change from run to run, as `octane trend` |
| `x` | Record that a story must not run, as `octane skip`. It counts as failed. |
| `o` | Open an earlier report |
| `y` | Copy the `octane run` command that does the same |

![The score of a CSMS](/img/tui/score.png)

`?` shows all keys. To read a report later, no CSMS is needed:

```bash
octane tui --report reports/
```

## Next

- **[`octane tui`](../reference/cli.md#octane-tui)** — every pane, key and flag.
- **[Test your CSMS](../test-your-csms/index.mdx)** — let an adapter do the operator steps.
- **[CI integration](./ci-integration.md)** — the same run without a screen.
