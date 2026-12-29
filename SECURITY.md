# Security policy

## Supported versions

Security fixes go into the next release. Only the
[latest release](https://github.com/evcorehq/octane/releases/latest) is
supported, so update before you report a problem.

## Report a vulnerability

Report a vulnerability in private. Do not open an issue or a pull request for
it.

Write to `aasanchez@gmail.com`, with "OCTANE security" in the subject. Include:

- The version (`octane --version`) and how you installed it.
- What an attacker can do, and what they need for it.
- The steps or the files that reproduce the problem.

Remove passwords, private keys and personal data from what you send.

Please keep the problem private until a release fixes it. The release notes
name you as the reporter, unless you prefer otherwise.

## Scope

This policy covers the code of this repository: the `octane` program, the
GitHub Action, the container image, the packages and the website.

These problems belong elsewhere:

- **A vulnerability in a CSMS that OCTANE tests.** Report it to the maintainer
  of that CSMS.
- **A story with a wrong verdict.** Open an
  [issue](https://github.com/evcorehq/octane/issues/new/choose).
