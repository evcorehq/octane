# Getting started with OCTANE

This guide takes a CSMS developer to a first run, and then to a run of a whole suite.
You need a CSMS that accepts OCPP-J connections. For a CSMS in Docker, see
[No CSMS at hand](#no-csms-at-hand).

## 1. Install OCTANE

With Go 1.26 or later, install the current version, and clone the repository for the
stories:

```bash
go install github.com/evcorehq/octane/cmd/octane@master
git clone https://github.com/evcorehq/octane
cd octane
```

There are also [packages](../README.md#install) for Linux, macOS and Windows. The latest
release, v0.1.1, has OCPP 1.6 only and lacks `octane adapter` and `--story`. No package
contains the stories.

## 2. Make a first run

```bash
octane run scenarios/v16 --story boot_sequence_accepted \
  --csms-endpoint ws://localhost:9210 --progress text
```

`--csms-endpoint` is the base WebSocket URL of your CSMS, without a station id. OCTANE
adds the id of each station, such as `/CP01`. When the CSMS refuses unknown stations,
register `CP01` in it first, or use a control adapter (step 4).

```text
[1/2] passed  station_connection_established (OCPP 1.6, 1.18s)
[2/2] passed  boot_sequence_accepted (OCPP 1.6, 1.52s)
passed=2 failed=0 skipped=0 cache-hits=0
report-dir=reports/18f4e1b13edb9766
```

| Field | Meaning |
|---|---|
| `passed` | Stories in which every check held. |
| `failed` | Stories in which a check failed, the setup was wrong, or that a person decided to skip. |
| `skipped` | Stories that did not run: a prerequisite failed, or a step cannot run against this CSMS. |
| `cache-hits` | Stories with a stored result from an earlier run. |

To run one story, give its folder and `--story`. OCTANE then finds the stories that it
depends on. With the path of one file, it does not see the other files.

## 3. Read a failure

`--progress text` prints the failed steps, the requirement and the answer of the CSMS:

```text
[1/1] failed  authorize_idtag_invalid (OCPP 1.6, 1.32s)
        step "the CSMS responds to Authorize with idTagInfo.status \"Invalid\" within 30 seconds":
        OCPP 1.6 section 4.1: ocpp16: station "CP01": Authorize.conf idTagInfo.status: want "Invalid", got "Accepted"
```

The OCPP messages of the story are in `octane.json`. `octane tui --report reports/`
shows them on a screen. Exit code 1 means that a story failed. See
[Reports](./concepts/reports.md).

After you change your CSMS, add `--no-cache`. OCTANE cannot see that the CSMS changed,
and would use the stored results of the stories that passed.

## 4. Run a whole suite

Many stories need an operator step, such as "the CSMS sends a Reset now". A control
adapter does these steps through the API of your CSMS.

1. Take the adapter of your CSMS from
   [octane-adapters](https://github.com/evcorehq/octane-adapters#adapters), or
   [write one](https://github.com/evcorehq/octane-adapters/blob/main/docs/write-an-adapter.md).
2. Write the addresses into `connections/my-csms.yaml`:

   ```yaml
   csmsEndpoint: ws://localhost:9210
   controlEndpoint: http://localhost:8100
   ```

3. Check the adapter, then run the suite:

   ```bash
   octane adapter check --connection my-csms
   octane run scenarios/v16 --connection my-csms --progress text
   ```

Without an adapter, OCTANE writes each operator step in the log for a person.

For OCPP 2.0.1 and 2.1, give the folders and the version:

```bash
octane run scenarios/v201 --ocpp-version 2.0.1 --connection my-csms
octane run scenarios/v201 scenarios/v21 --ocpp-version 2.1 --connection my-csms
```

Use a test installation, never production: the stories store stations and id tokens in
the CSMS.

## No CSMS at hand

With Docker, start the CitrineOS that OCTANE is tested against. It listens on
`ws://localhost:9210`:

```bash
(cd test/reference && docker compose up -d --wait)
```

## Next steps

- [Configuration](./configuration.md): the fields of `octane.yml` and the environment
  variables.
- [CLI reference](./cli-reference.md): all commands and flags.
- [CI examples](../examples/README.md): GitHub Actions and GitLab CI.
- [Story syntax](./concepts/story-syntax.md): how to write a story.
