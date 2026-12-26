// SPDX-License-Identifier: MIT

import type {ReactNode} from 'react';
import CodeBlock from '@theme/CodeBlock';
import TabItem from '@theme/TabItem';
import Tabs from '@theme/Tabs';
import {examples, versionNamed, versions} from './data';

const LANGUAGES = [
  {value: 'python', label: 'Python', file: 'adapter.py'},
  {value: 'go', label: 'Go', file: 'main.go'},
  {value: 'typescript', label: 'TypeScript', file: 'adapter.mts'},
  {value: 'java', label: 'Java', file: 'Adapter.java'},
  {value: 'csharp', label: 'C#', file: 'adapter.cs'},
  {value: 'rust', label: 'Rust', file: 'main.rs'},
];

/** One part of the example adapters, with a tab for each language. */
export function Example({part}: {part: string}): ReactNode {
  return (
    <Tabs groupId="adapter-language">
      {LANGUAGES.filter(({value}) => examples[value][part]).map(({value, label, file}) => (
        <TabItem key={value} value={value} label={label}>
          <CodeBlock language={value} title={file}>
            {examples[value][part]}
          </CodeBlock>
        </TabItem>
      ))}
    </Tabs>
  );
}

const OPERATIONS: Record<string, string> = {
  registerStation: 'Register a station',
  sendCommand: 'Send a command',
  provisionIdToken: 'Provision an id token',
  setBootNotification: 'Set the BootNotification answer',
  limitTransaction: 'Limit a transaction',
  provideChargingProfiles: 'Turn charging profiles on or off',
  pay: 'Pay at a terminal',
  scanQRCode: 'Scan a QR code',
};

/** How many stories run after each operation of an adapter, for the first few or all. */
export function OperationTable({first}: {first?: number}): ReactNode {
  return (
    <table>
      <thead>
        <tr>
          <th>Your adapter can</th>
          {versions.map(({version}) => (
            <th key={version}>OCPP {version}</th>
          ))}
        </tr>
      </thead>
      <tbody>
        {Object.entries(OPERATIONS).slice(0, first).map(([name, label], index) => (
          <tr key={name}>
            <td>
              {index > 0 && '+ '}
              {label}
            </td>
            {versions.map(({version, operations, stories}) => {
              const operation = operations.find((each) => each.name === name);
              if (!operation) {
                throw new Error(`no operation ${name} for OCPP ${version}`);
              }
              return (
                <td key={version}>
                  {operation.reached} of {stories.length}
                </td>
              );
            })}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

/** The stories that need no adapter once the station and the id tokens are there. */
export function ByHand(): ReactNode {
  return (
    <ul>
      {versions.map(({version, byHand, stories}) => (
        <li key={version}>
          OCPP {version}: {byHand} of {stories.length} stories
        </li>
      ))}
    </ul>
  );
}

/** The commands that the stories of one OCPP version ask the CSMS to send. */
export function CommandTable({version}: {version: string}): ReactNode {
  return (
    <table>
      <thead>
        <tr>
          <th>Command</th>
          <th>Stories</th>
        </tr>
      </thead>
      <tbody>
        {versionNamed(version).commands.map(({name, stories}) => (
          <tr key={name}>
            <td>
              <code>{name}</code>
            </td>
            <td>{stories}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
