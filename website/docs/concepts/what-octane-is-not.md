---
sidebar_position: 2
---

# What OCTANE Is Not

OCTANE does one thing: it plays charging stations and checks what a CSMS sends
back. These are the things that people expect from it and that it does not do.

## It is not a certification

A passed run is evidence, not a certificate. The Open Charge Alliance (OCA) runs
the certification program for OCPP, and OCTANE has no relation with it. Use OCTANE
before and between certifications, to find faults early.

## It is not a test for charging stations

OCTANE is the station, so it cannot test one. It tests the CSMS, which OCPP 1.6
calls the Central System.

## It is not a CSMS

It has no users, tariffs or sessions to manage. You bring the CSMS.

## It is not a load test

A story can start a [fleet of virtual stations](./multi-station.md) while it
checks one of them. The result is still pass or fail. OCTANE does not report how
many stations a CSMS can hold, or how fast it answers.

## It does not look inside the CSMS

It reads the messages on the wire. It does not see the database, the invoices or
the logs. A CSMS that sends the right messages and stores the wrong price passes.

## It does not make exceptions

There is no list of accepted deviations and no setting for the habits of one CSMS.
Every CSMS gets the same stories. You can [skip](../reference/cli.md#octane-skip)
a story, and it then counts as failed.

## It is not complete

A CSMS that passes every story can still break the specification somewhere that no
story looks. [OCPP coverage](../reference/ocpp-coverage.mdx) lists what is checked.
OCPP 1.6 over SOAP is not covered, and OCPP 1.5 and 2.0 are not either.

## So what does a passed run say?

> Under the conditions of the stories that ran, the messages of this CSMS match
> what the cited sections of the OCPP specification require.

[Wire conformance](./wire-conformance.md) explains why OCTANE stops there.
