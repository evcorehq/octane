// SPDX-License-Identifier: MIT

import type { SidebarsConfig } from '@docusaurus/plugin-content-docs';

const sidebars: SidebarsConfig = {
  docs: [
    'intro',
    'getting-started',
    'installation',
    'set-the-urls',
    'station-credentials',
    {
      type: 'category',
      label: 'Test your CSMS',
      collapsed: false,
      link: {type: 'doc', id: 'test-your-csms/index'},
      items: [
        'test-your-csms/build-an-adapter',
        'test-your-csms/control-contract',
        'test-your-csms/openapi',
        'test-your-csms/coding-agent',
        'test-your-csms/ready-adapters',
      ],
    },
    'faq',
    {
      type: 'category',
      label: 'Concepts',
      collapsed: false,
      items: [
        'concepts/wire-conformance',
        'concepts/what-octane-is-not',
        'concepts/architecture',
        'concepts/stories',
        'concepts/dependency-graph',
        'concepts/profiles',
        'concepts/multi-station',
      ],
    },
    {
      type: 'category',
      label: 'Authoring',
      items: [
        'authoring/first-story',
        'authoring/keywords-reference',
        'authoring/multi-station-patterns',
      ],
    },
    {
      type: 'category',
      label: 'Use it',
      collapsed: false,
      items: [
        'operations/tui',
        'operations/ci-integration',
        'operations/reports',
        'operations/score',
        'operations/troubleshooting',
      ],
    },
    {
      type: 'category',
      label: 'Reference',
      items: [
        'reference/cli',
        'reference/config-schema',
        'reference/story-grammar',
        'reference/keyword-catalog',
        'reference/ocpp-coverage',
        'reference/exit-codes',
      ],
    },
  ],
};

export default sidebars;
