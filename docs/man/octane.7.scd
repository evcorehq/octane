octane(7)

# NAME

octane - OCPP Conformance Testing & Network Evaluation: concepts

# DESCRIPTION

OCTANE is an open-source conformance harness for OCPP 1.6J, 2.0.1,
and 2.1 Charging Station Management Systems (CSMS). It runs against an
unmodified CSMS and verifies wire-level conformance to the publicly
published OCPP specifications, automated and CI-friendly.

This page explains the concepts. *octane*(1) is the command-line
reference; *octane.story*(5) and *octane.yml*(5) document the file
formats; the website at <https://evcorehq.github.io/octane/> hosts tutorials and the
keyword catalog.

# WIRE CONFORMANCE

OCTANE drives the CSMS by impersonating one or more charging stations
over OCPP-J WebSocket connections. It sends OCPP messages, observes
responses, and matches them against the OCPP specification.

OCTANE *never* requires changes to the CSMS. Some stories need an
operator step, such as asking the CSMS to send a command. A control
adapter does it: a small HTTP server that calls the API of the CSMS.
Without one, OCTANE logs the step for a person. The verdict always comes
from the wire.

The honest scope of this approach is *wire conformance to OCPP*.
What is invisible on the wire (audit log content, billing, internal
state) is out of scope.

# STORIES

Conformance scenarios are written as *.story* files in a Gherkin-
flavored DSL. Each conformance story carries its OCPP specification
reference in a *Meta* section, declares how many simulated charging
stations it needs, and specifies steps in *Given/When/Then* form.

Stories are the executable specification. Certification reviewers
read them as a description of what conformance looks like; the same
file is what OCTANE executes.

See *octane.story*(5) for the grammar.

# KEYWORDS

A story step (*the CSMS responds with status "Accepted"*) is matched
against patterns registered in a layered keyword library:

. Domain keywords (OCPP semantics, scoped per OCPP version)
. Primitive keywords (transport-level escape hatch)

The runner resolves a step against domain first, then primitive. The
first match wins. Stories use domain keywords almost exclusively;
primitive keywords are escape hatches for unusual scenarios.

Domain keywords are identical for every CSMS implementing a given
OCPP version. There is no per-CSMS override layer (constitution
principle XII).

# CONNECTION PROFILES

A connection profile is a small YAML file that describes how to reach
the CSMS at the network level: its addresses, and the address of its
control adapter. Connection profiles are user
configuration, not vendor adaptation. They contain *no* conformance
logic and *no* keyword overrides — by constitutional rule they cannot
let a non-conformant CSMS pass a conformance test.

The flag *--connection* selects the profile. *octane.yml*(5) has its
fields.

# MULTI-STATION ORCHESTRATION

Many stateful OCPP scenarios are reachable on the wire by
coordinating two or more simulated stations. A story declares the
station count in its *Meta* section; the runner allocates handles
*"CP01"*, *"CP02"*, and so on. Steps reference stations by handle.

Steps run one after the other, in declared order. The DSL reserves
*Parallel ... End-Parallel* blocks; their steps run in order too.

# REPORTS

Every run produces *octane.json* in OCTANE's native, byte-deterministic
format. The flag *--report-format* selects the other files: *output.xml*
in Robot Framework's output schema, for reporting tools such as Allure and
ReportPortal, and *junit.xml*, which CI systems show as test results. A run
writes these three by default. *report.html*, *report.md* and *report.csv* are
written on request. The native JSON is the source of truth for
certification submissions.

All files are written from the same in-memory report, so they agree by
construction. Identical inputs produce identical reports
modulo timestamps.

# EXIT CODES

*0*
	No story failed. A skipped story does not change the code.

*1*
	A story failed.

*2*
	I/O error, internal error, or a run that was stopped.

*64*
	Wrong flag, configuration or story file.

# CONFORMANCE SCOPE

OCTANE asserts wire-level conformance to the publicly published OCPP
specifications. Operators using OCTANE can be confident their CSMS
implements the OCPP wire protocol correctly under the scenarios
exercised by the test suite.

OCTANE neither replaces nor implies any formal certification process
operated by the Open Charge Alliance. Formal OCA certification is a
separate undertaking with its own process, scope, and authority.

OCTANE's scenarios trace to specific sections of the OCPP
specifications via the *Spec-Ref* meta key in each story file.

# SEE ALSO

*octane*(1), *octane.story*(5), *octane.yml*(5)

Project home: <https://evcorehq.github.io/octane/>
Source code:  <https://github.com/evcorehq/octane>
