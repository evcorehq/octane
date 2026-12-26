// SPDX-License-Identifier: MIT

import type {ReactNode} from 'react';
import Link from '@docusaurus/Link';
import Admonition from '@theme/Admonition';
import CodeBlock from '@theme/CodeBlock';
import TabItem from '@theme/TabItem';
import Tabs from '@theme/Tabs';
import {release} from './data';

const REPO = 'https://github.com/evcorehq/octane';
const FILES = `${REPO}/releases/download/v${release}`;

// v0.1 has no terminal interface, no score, no adapters and no OCPP 2.x, and its
// module path is the old one, so `go install …@latest` fails.
const outdated = release.startsWith('0.1.');

const SYSTEMS = [
  {
    value: 'debian',
    label: 'Debian, Ubuntu',
    language: 'bash',
    code: `curl -fLO "${FILES}/octane_${release}_$(dpkg --print-architecture).deb"
sudo apt install ./octane_${release}_*.deb`,
  },
  {
    value: 'fedora',
    label: 'Fedora, RHEL',
    language: 'bash',
    code: `sudo dnf install "${FILES}/octane-${release}-1.$(uname -m).rpm"`,
  },
  {
    value: 'macos',
    label: 'macOS',
    language: 'bash',
    code: `curl -fL "${FILES}/octane_${release}_darwin_$(uname -m | sed s/x86_64/amd64/).tar.gz" | tar xz octane
sudo mkdir -p /usr/local/bin
sudo mv octane /usr/local/bin/`,
  },
  {
    value: 'windows',
    label: 'Windows',
    language: 'powershell',
    code: `# PowerShell
Invoke-WebRequest ${FILES}/octane_${release}_windows_amd64.zip -OutFile octane.zip
Expand-Archive octane.zip "$HOME\\octane"
$env:Path += ";$HOME\\octane"   # for this window`,
  },
  {
    value: 'go',
    label: 'Go',
    language: 'bash',
    code: `go install github.com/evcorehq/octane/cmd/octane@${outdated ? 'master' : 'latest'}`,
  },
  {
    value: 'docker',
    label: 'Docker',
    language: 'bash',
    code: `docker run --rm ghcr.io/evcorehq/octane:v${release} octane --version`,
  },
];

/** The commands that install the newest release, with a tab for each system. */
export function Install(): ReactNode {
  return (
    <Tabs groupId="system">
      {SYSTEMS.map(({value, label, language, code}) => (
        <TabItem key={value} value={value} label={label}>
          <CodeBlock language={language}>{code}</CodeBlock>
        </TabItem>
      ))}
    </Tabs>
  );
}

/** The commands that get the stories of the newest release. */
export function GetStories({then = ''}: {then?: string}): ReactNode {
  return (
    <CodeBlock language="bash">
      {`curl -fL ${REPO}/archive/refs/tags/v${release}.tar.gz | tar xz
cd octane-${release}${then && `\n${then}`}`}
    </CodeBlock>
  );
}

/** A warning while the newest release lacks most of what the site describes. */
export function OutdatedRelease(): ReactNode {
  if (!outdated) {
    return null;
  }
  return (
    <Admonition type="caution" title={`v${release} is older than this site`}>
      It runs OCPP 1.6 only, and has no <code>octane tui</code>, no{' '}
      <code>octane score</code> and no control adapters. Until the next release,{' '}
      <Link to="/docs/installation#build-from-source">build from source</Link> to follow
      this site.
    </Admonition>
  );
}
