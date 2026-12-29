---
sidebar_position: 4
---

# Questions and Answers

## Do I have to change my CSMS?

No. OCTANE connects as a charging station does.

## Can I test it in production?

Do not. The stories register stations and id tokens, start transactions and
install certificates. Use a test installation, and only a CSMS that you may test.

## My CSMS refuses stations without credentials. Can I use it?

Yes. Set `--security-profile` and give the password or the client certificate:
[Station credentials](./station-credentials.mdx) has every case.

## Which OCPP versions does it test?

OCPP 1.6J with the Security Whitepaper, OCPP 2.0.1 and OCPP 2.1.
[OCPP coverage](./reference/ocpp-coverage.mdx) has the list.

## Do I need a control adapter?

For one story, no. For most of them, yes: a CSMS has to send a command, or know an id
token, at a moment that the story decides. An adapter does that through the API that
your CSMS has. [Test your CSMS](./test-your-csms/index.mdx) shows how many stories run
with and without one.

## How much work is an adapter?

The [complete example](./test-your-csms/build-an-adapter.mdx) has 160 to 340
lines, in Python, Go, TypeScript, Java, C# or Rust, and most of them do not change for
your CSMS. You need one call of your API to register a station, one to send a command,
and one to store an id token.

## Does an adapter for my CSMS exist?

There are [adapters for nine CSMSs](./test-your-csms/ready-adapters.md), such as CitrineOS,
Codetics OCPP, EVtivity and SteVe.

## A story fails, but I think that my CSMS is right. What now?

Read the section that the story names in `Spec-Ref`. The specification decides,
not OCTANE. When the story is wrong,
[open an issue](https://github.com/evcorehq/octane/issues) with the report and the
section.

## Does a passed run mean that I am certified?

No. See [What OCTANE is not](./concepts/what-octane-is-not.md).

## Does OCTANE send data anywhere?

It connects to the addresses that you give it, and writes files on your machine. A
report holds the messages of the run, so use test data. Passwords and tokens are
hidden.

## Do I need Go to write a story?

No. A story is a text file. You need Go only for a new
[keyword](./authoring/keywords-reference.md), and OCPP 2.x stories can already use
every message.

## What does it cost?

Nothing. OCTANE is open source under the
[MIT license](https://github.com/evcorehq/octane/blob/main/LICENSE).
