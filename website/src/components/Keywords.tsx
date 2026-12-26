// SPDX-License-Identifier: MIT

import type {ReactNode} from 'react';
import CodeBlock from '@theme/CodeBlock';
import {keywords} from './data';

type Props = {
  layer: 'domain' | 'primitive';
  /** The OCPP versions of the keywords, joined with a comma. Empty: every version. */
  versions?: string;
};

/** The keywords that a layer registers for exactly these OCPP versions. */
export default function Keywords({layer, versions = ''}: Props): ReactNode {
  const patterns = keywords
    .filter((keyword) => keyword.layer === layer && keyword.versions.join(',') === versions)
    .map(({pattern}) => pattern);
  if (patterns.length === 0) {
    throw new Error(`no ${layer} keywords for "${versions}"`);
  }
  return <CodeBlock language="text">{patterns.join('\n')}</CodeBlock>;
}
