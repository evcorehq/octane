# ADR 0023: MIT License With a Contributor License Agreement

- **Status:** Accepted
- **Date:** 2026-12-20
- **Deciders:** Project maintainer
- **Supersedes:** [ADR 0001](0001-license.md) (Adopt Apache-2.0 License)
- **Constitution principles touched:** I (Conformance Above Convenience),
  II (Two Distribution Surfaces)

## Context

ADR 0001 chose Apache-2.0 for OCTANE. Since then OCTANE became part of
the EVCore family of repositories: the OCPP primitive libraries, the
OCPP engine and its pieces, and the conformance rig. All of them use the
MIT license, with a Contributor License Agreement (CLA), and one
copyright holder, Alexis Sánchez.

One license across the family lets any project take any piece without
a second license review. One copyright holder keeps the option to
relicense later.

Every change so far was made by the maintainer or on the maintainer's
behalf. No outside contributor has submitted a change, so no outside
consent is needed.

## Decision

- OCTANE is distributed under the **MIT License**. `LICENSE` holds the
  text, copyright "Alexis Sánchez".
- Contributions are accepted under the **Individual Contributor License
  Agreement** in `CLA.md`, the same text as the other EVCore
  repositories. Opening a pull request accepts it (`CONTRIBUTING.md`).
- The SPDX identifier is `MIT`. Release metadata (goreleaser, nfpm, the
  container image label, the GitHub Action) and the website use it.
- Source files (Go, shell, TypeScript, CSS, Dockerfiles) start with the
  header `SPDX-License-Identifier: MIT`, in the comment style of the file,
  as in virtual-evse. A shell script keeps its shebang on the first line.

## Consequences

### Positive

- Same license and CLA as every other EVCore repository.
- MIT is shorter and recognised by every package registry and license
  scanner.
- CitrineOS (Apache-2.0) stays compatible: OCTANE talks to it over the
  wire and runs it in a container; it does not include its code.

### Negative

- MIT has no explicit patent grant, unlike Apache-2.0 section 3. The CLA
  covers contributions: each contributor grants a patent license for
  their contribution (`CLA.md` section 2).

### Neutral

- Releases up to v0.1.1 stay under Apache-2.0. The next release is the
  first under MIT.

## References

- ADR 0001 (superseded)
- `LICENSE`, `CLA.md`, `CONTRIBUTING.md`
