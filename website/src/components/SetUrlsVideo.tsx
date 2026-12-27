// SPDX-License-Identifier: MIT

import type { ReactNode } from 'react';
import useBaseUrl from '@docusaurus/useBaseUrl';

/** The recording of docs/recordings/set-the-urls.tape. */
export default function SetUrlsVideo(): ReactNode {
  return (
    <video
      className="docVideo"
      controls
      muted
      playsInline
      preload="none"
      width={1600}
      height={900}
      poster={useBaseUrl('/video/set-the-urls.png')}
      src={useBaseUrl('/video/set-the-urls.mp4')}
      aria-label="octane tui without an address, then with the two addresses as flags, then with a connection profile"
    />
  );
}
