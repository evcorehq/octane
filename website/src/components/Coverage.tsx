// SPDX-License-Identifier: MIT

import type {ReactNode} from 'react';
import {storyFiles, versionNamed} from './data';

const SOURCE = 'https://github.com/evcorehq/octane/blob/master/';

// A story writes "-5.13" for section 5.13, because it holds ASCII only.
const withSections = (specRef: string) => specRef.replace(/(^|\s)-(?=[A-Z]?\d)/g, '$1§');

/** The number of story files in the repository. */
export function StoryCount(): ReactNode {
  return <>{storyFiles}</>;
}

/** The areas of one OCPP version, with the number of stories of each. */
export function AreaTable({version}: {version: string}): ReactNode {
  return (
    <table>
      <thead>
        <tr>
          <th>Area</th>
          <th>Stories</th>
        </tr>
      </thead>
      <tbody>
        {versionNamed(version).areas.map(({name, stories}) => (
          <tr key={name}>
            <td>{name}</td>
            <td>{stories}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

/** Every story of one OCPP version, behind a line to open. */
export function StoryList({version}: {version: string}): ReactNode {
  const {stories} = versionNamed(version);
  return (
    <details>
      <summary>
        All {stories.length} stories of OCPP {version}
      </summary>
      <table>
        <thead>
          <tr>
            <th>Story</th>
            <th>Checks</th>
          </tr>
        </thead>
        <tbody>
          {stories.map(({id, name, specRef, path}) => (
            <tr key={id}>
              <td>
                <a href={SOURCE + path}>
                  <code>{id}</code>
                </a>
                <br />
                {name}
              </td>
              <td>{withSections(specRef) || 'Helper: brings the CSMS to a known state'}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </details>
  );
}
