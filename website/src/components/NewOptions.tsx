// SPDX-License-Identifier: MIT

import type {ReactNode} from 'react';
import Admonition from '@theme/Admonition';
import {release} from './data';

/** The last release without the options for the credentials of a station. */
const WITHOUT = '0.4.1';

/** Says that the newest release does not have the options yet. The next release hides it. */
export function CredentialsNeedNewerRelease(): ReactNode {
  if (release !== WITHOUT) {
    return null;
  }
  return (
    <Admonition type="note" title="In the next release">
      <p>
        OCTANE {WITHOUT} does not have <code>--security-profile</code> and{' '}
        <code>--station-id</code>. To use them now, install OCTANE from <code>main</code>:{' '}
        <code>go install github.com/evcorehq/octane/cmd/octane@main</code>.
        The GitHub Action gets them with that release.
      </p>
    </Admonition>
  );
}
