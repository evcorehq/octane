// SPDX-License-Identifier: MIT

import type {ReactNode} from 'react';
import CodeBlock from '@theme/CodeBlock';
import TabItem from '@theme/TabItem';
import Tabs from '@theme/Tabs';
import {release} from './data';

const REPO = 'https://github.com/evcorehq/octane';
const PACKAGES = 'https://evcorehq.github.io/packages';
const FILES = `${REPO}/releases/download/v${release}`;

const SYSTEMS = [
  {
    value: 'debian',
    label: 'Debian, Ubuntu',
    language: 'bash',
    code: `sudo curl -fsSLo /etc/apt/keyrings/evcorehq.asc ${PACKAGES}/evcorehq.asc
sudo curl -fsSLo /etc/apt/sources.list.d/evcorehq.sources ${PACKAGES}/evcorehq.sources
sudo apt update
sudo apt install octane`,
  },
  {
    value: 'fedora',
    label: 'Fedora, RHEL',
    language: 'bash',
    code: `sudo curl -fsSLo /etc/yum.repos.d/evcorehq.repo ${PACKAGES}/evcorehq.repo
sudo dnf install octane`,
  },
  {
    value: 'macos',
    label: 'macOS',
    language: 'bash',
    code: `brew tap evcorehq/tap
brew trust evcorehq/tap
brew install octane`,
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
    code: 'go install github.com/evcorehq/octane/cmd/octane@latest',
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
