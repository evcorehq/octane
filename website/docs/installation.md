---
sidebar_position: 3
---

# Installation

import {GetStories, Install, OutdatedRelease} from '@site/src/components/Install';

Install a package, get the stories, and check that OCTANE runs. You need no other
program.

<OutdatedRelease />

## 1. Install OCTANE

<Install />

The packages are for Linux and macOS on amd64 and arm64, and for Windows on amd64.
The `.deb` and `.rpm` packages also install the man pages and the completion for bash
and zsh. The archives contain both. The Go command needs Go 1.26 or newer.

For another Linux distribution, take the `linux` archive from
[GitHub Releases](https://github.com/evcorehq/octane/releases/latest). That page has
every file.

## 2. Get the stories

The stories are not in the packages. Take them from the same version, in the
directory where you want to work:

<GetStories />

That directory also has the `octane.yml` with the values that the stories need. Run
the commands of this site there.

## 3. Check it

```bash
octane --version
octane list scenarios/v16
```

Then go to [Test your CSMS](./test-your-csms/index.mdx).

## Verify a download

Each release has signed checksums. Download `checksums.txt` and
`checksums.txt.sigstore.json` from the release page, next to your package, and run:

```bash
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/evcorehq/octane/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
sha256sum --ignore-missing -c checksums.txt
```

## Build from source

For the newest code, or to change OCTANE. You need Go 1.26 or newer. The clone has the
stories too.

```bash
git clone https://github.com/evcorehq/octane
cd octane
go build ./cmd/octane          # produces ./octane in the repo root
```

Or via the project Makefile, which places the binary under `bin/`:

```bash
make build                     # produces ./bin/octane
```

Verify the build:

```bash
./octane --help
```

### Run without building

For one-off runs you can skip the binary entirely:

```bash
go run ./cmd/octane run --csms-endpoint ws://localhost:9210
```

## Shell completion

OCTANE generates completion scripts for bash, zsh, fish, and PowerShell.

```bash
# Load completion in the current session:
source <(octane completion bash)
source <(octane completion zsh)
octane completion fish | source
octane completion powershell | Out-String | Invoke-Expression
```

To install it permanently, write the script to your shell's completion
directory — for example:

```bash
# zsh
octane completion zsh > "${fpath[1]}/_octane"

# bash (Linux)
octane completion bash | sudo tee /etc/bash_completion.d/octane > /dev/null
```

Completion is both static (subcommands and flags) and dynamic (story file
paths and registered keywords).

## Man pages

OCTANE ships Unix-style manual pages generated from the command tree and
hand-written for the file formats:

```text
man 1 octane-run      # the run subcommand
man 5 octane.yml      # configuration file reference
man 5 octane.story    # story DSL reference
man 7 octane          # concepts overview
```

## Not available

- **Homebrew:** the release can update a tap at
  `evcorehq/homebrew-octane`, but the tap does not exist yet.
- **APT and DNF repositories:** packages are attached to each release; there
  is no package repository to add.
- **Scoop:** not configured.

## Next steps

- **[Getting started](./getting-started.md)** — your first conformance run.
- **[CLI reference](./reference/cli.md)** — every subcommand and flag.
- **[Configuration](./reference/config-schema.md)** — `octane.yml` and
  environment variables.
