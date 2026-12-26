octane.story(5)

# NAME

octane.story - Gherkin-flavored DSL for OCPP conformance scenarios

# SYNOPSIS

Files with the *.story* extension hold a single conformance scenario
each. *octane*(1) discovers and executes them via *octane-run*(1).

# DESCRIPTION

A story file declares an OCPP conformance scenario in two required
sections, *Meta* and *Scenario*. Optional *Background*, *Setup* and
*Teardown* sections may also appear. The order is fixed.

Stories are executed by the keyword library. CSMS connection details
(URL, port, subprotocol) live in connection profiles (see
*octane.yml*(5)). Stories must not embed CSMS-specific assumptions.

# GRAMMAR

```
story        := meta_section background? setup? scenario+ teardown?
meta_section := "Meta" NEWLINE meta_entry+
meta_entry   := INDENT IDENT ":" value NEWLINE
background   := "Background" NEWLINE step+
setup        := "Setup" NEWLINE step+
scenario     := "Scenario" ":" text NEWLINE step+
teardown     := "Teardown" NEWLINE step+
step         := INDENT step_keyword text NEWLINE
step_keyword := "Given" | "When" | "Then" | "And" | "But"
```

Indentation is whitespace-significant: bodies are indented by exactly
four spaces. Tabs are forbidden.

# META KEYS

*Name* (required)
	Free text human-readable name.

*Id* (required)
	A snake_case slug identifying the story. Used in *Depends:*
	references from other stories.

*Spec-Ref* (required for conformance tests, forbidden for helpers)
	Such as *OCPP-J 1.6 -5.13 ReserveNow*. Identifies the
	OCPP specification section the test derives from. Helper stories
	tagged *helper* must omit this key; conformance stories must
	include it.

*Tags* (required)
	Comma-separated list. At least one of *wire-only*,
	*multi-station*, *operator-assisted*, *helper*. *pure-protocol*
	may be added to declare independence from any fixture.

*Stations* (required)
	Integer >= 1. Pre-allocated station handles.

*Timeout* (optional)
	A duration above zero, such as *30s* or *2m*: the longest time for the
	story and its prerequisites, without the Teardown. Then the story stops
	and fails. It must leave time for each step.

*Parameters* (optional)
	Comma-separated names of the values that the story takes from
	*octane.yml*(5) or *--param*. A step uses one as *{name}*.

*Cache-TTL* (optional)
	How long a stored result is valid, such as *24h*. Default: no limit.

*Depends* (optional)
	List of the stories that must pass first, each with an *id* and a
	*scope*: *per-station* (default), *per-run* or *global*.

# STEPS

Step text is matched against keyword patterns from the layered keyword
library (domain, then primitive). A step that does not match any keyword
fails its story when it runs, as a mistake in the setup.

A quoted value is one word, even when it holds spaces, and the keyword
gets it without the quotes. Quotes are optional around a value with no
spaces.

A step may wrap onto the next lines: a line with no step keyword that is
indented deeper than the keyword above it continues that step. It may hold a
colon, such as a payload in JSON.

A step may end with the requirements that it enforces, in square brackets, such
as *[M01.FR.07]* or *[OCPP 1.6 section 4.2]*. A comma separates two of them. The
report names them when the step fails. Each one must exist in every OCPP version
in the tags.

Patterns use *{name:type}* placeholders. Supported types:

. *string*    - double-quoted text
. *int*       - integer
. *float*     - floating-point number
. *bool*      - *true* or *false*
. *duration*  - *30 seconds*, *5 minutes*, *500 milliseconds*, *1 hour*,
  or a Go duration such as *30s*
. *station*   - alias of string, must be a registered station handle
. *any*       - any of the above; the keyword coerces

# PARALLEL BLOCKS

*Parallel ... End-Parallel* is reserved for steps that run at the same
time. Today the steps of a block run one after the other:

```
Parallel
    When  station "CP01" sends StartTransaction
    When  station "CP02" sends StartTransaction
End-Parallel
```

# COMMENTS

A line whose first character after the spaces is *#* is a comment. It can
stand between any two lines. Trailing comments are not permitted.

# EXAMPLE

```
Meta
    Name:        Registration on first boot accepted
    Id:          first_boot_accepted
    Spec-Ref:    OCPP-J 1.6 -4.2 BootNotification
    Tags:        boot, wire-only
    Stations:    1
    Timeout:     30s

Background
    Given the CSMS is reachable
    And   station "CP01" connects to the CSMS

Scenario: Accepted registration on first boot
    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds
    And   station "CP01" is in the registered state

Teardown
    Disconnect station "CP01"
```

# DIAGNOSTICS

Parser errors include the file path, line number and column. When a step
matches no keyword, the finding names the closest pattern, if one
differs in 5 letters or fewer. The values of the step do not count.

# SEE ALSO

*octane*(1), *octane-run*(1), *octane-validate*(1), *octane.yml*(5),
*octane*(7)

Authoring guide: <https://evcorehq.github.io/octane/docs/authoring/first-story>.

The DSL grammar is defined in ADR 0006 of the OCTANE source tree.
