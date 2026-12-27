// SPDX-License-Identifier: MIT

import type { Config } from '@docusaurus/types';
import type * as Preset from '@docusaurus/preset-classic';

const config: Config = {
  title: 'OCTANE',
  tagline: 'Wire-level OCPP 1.6J, 2.0.1 and 2.1 conformance testing for CSMS teams',
  favicon: 'img/favicon.svg',

  url: 'https://evcorehq.github.io',
  baseUrl: '/octane/',

  organizationName: 'evcorehq',
  projectName: 'octane',

  onBrokenLinks: 'throw',

  markdown: {
    hooks: {
      onBrokenMarkdownLinks: 'warn',
    },
  },

  i18n: {
    defaultLocale: 'en',
    locales: ['en'],
  },

  headTags: [
    {
      tagName: 'link',
      attributes: { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
    },
    {
      tagName: 'link',
      attributes: {
        rel: 'preconnect',
        href: 'https://fonts.gstatic.com',
        crossorigin: 'anonymous',
      },
    },
  ],

  stylesheets: [
    'https://fonts.googleapis.com/css2?family=IBM+Plex+Mono:ital,wght@0,400;0,500;0,600;0,700;1,400;1,500&family=IBM+Plex+Sans:wght@400;500;600;700&display=swap',
  ],

  clientModules: ['./src/analytics/events.ts'],

  presets: [
    [
      'classic',
      {
        docs: {
          sidebarPath: './sidebars.ts',
          editUrl: 'https://github.com/evcorehq/octane/tree/main/website/',
          // Versioning per ADR 0013; enabled once the first release is tagged.
        },
        blog: false,
        theme: {
          customCss: './src/css/custom.css',
        },
      } satisfies Preset.Options,
    ],
  ],

  plugins: [
    [
      require.resolve('@easyops-cn/docusaurus-search-local'),
      {
        hashed: true,
        indexBlog: false,
        docsRouteBasePath: '/docs',
      },
    ],
  ],

  themeConfig: {
    // The picture of a shared link.
    image: 'img/preview.png',
    metadata: [
      {
        name: 'keywords',
        content:
          'OCPP, OCPP 1.6J, OCPP 2.0.1, OCPP 2.1, conformance testing, CSMS, EV charging, charge point, charging station, wire-level testing, Robot Framework',
      },
      {
        name: 'description',
        content:
          'OCTANE is an open-source conformance harness for OCPP 1.6J, 2.0.1 and 2.1. It impersonates charging stations over the wire and verifies your CSMS responds to spec — no CSMS changes required.',
      },
    ],
    colorMode: {
      defaultMode: 'dark',
      respectPrefersColorScheme: true,
    },
    navbar: {
      title: 'OCTANE',
      hideOnScroll: true,
      logo: {
        alt: 'OCTANE',
        src: 'img/logo.svg',
      },
      items: [
        {
          type: 'docSidebar',
          sidebarId: 'docs',
          position: 'left',
          label: 'Docs',
        },
        {
          to: '/docs/getting-started',
          label: 'Get started',
          position: 'left',
        },
        {
          to: '/docs/test-your-csms',
          label: 'Test your CSMS',
          position: 'left',
          activeBaseRegex: '/docs/test-your-csms/?$',
        },
        {
          to: '/docs/test-your-csms/build-an-adapter',
          label: 'Build an adapter',
          position: 'left',
        },
        {
          to: '/docs/reference/ocpp-coverage',
          label: 'Coverage',
          position: 'left',
        },
        {
          to: '/docs/faq',
          label: 'Questions',
          position: 'left',
        },
        {
          href: 'https://github.com/evcorehq/octane',
          label: 'GitHub',
          position: 'right',
        },
      ],
    },
    footer: {
      style: 'dark',
      links: [
        {
          title: 'Docs',
          items: [
            { label: 'Test your CSMS', to: '/docs/test-your-csms' },
            { label: 'Build an adapter', to: '/docs/test-your-csms/build-an-adapter' },
            { label: 'Introduction', to: '/docs/intro' },
            { label: 'Getting started', to: '/docs/getting-started' },
            { label: 'Set the URLs', to: '/docs/set-the-urls' },
            { label: 'Terminal interface', to: '/docs/operations/tui' },
            { label: 'Authoring stories', to: '/docs/authoring/first-story' },
            { label: 'CLI reference', to: '/docs/reference/cli' },
          ],
        },
        {
          title: 'Concepts',
          items: [
            { label: 'What OCTANE is not', to: '/docs/concepts/what-octane-is-not' },
            { label: 'The score', to: '/docs/operations/score' },
            { label: 'Wire conformance', to: '/docs/concepts/wire-conformance' },
            { label: 'Architecture', to: '/docs/concepts/architecture' },
            {
              label: 'Dependency graph & caching',
              to: '/docs/concepts/dependency-graph',
            },
            { label: 'OCPP coverage', to: '/docs/reference/ocpp-coverage' },
          ],
        },
        {
          title: 'Project',
          items: [
            { label: 'GitHub', href: 'https://github.com/evcorehq/octane' },
            {
              label: 'CSMS adapters',
              href: 'https://github.com/evcorehq/octane-adapters',
            },
            {
              label: 'Open Charge Alliance',
              href: 'https://openchargealliance.org/',
            },
            { label: 'Privacy', to: '/privacy' },
            {
              html: '<button type="button" class="footer__link-item cookie-settings" data-cookie-settings>Cookie settings</button>',
            },
          ],
        },
      ],
      copyright: `MIT · © ${new Date().getFullYear()} Alexis Sánchez · OCTANE is not affiliated with or endorsed by the Open Charge Alliance.`,
    },
    prism: {
      additionalLanguages: ['bash', 'yaml', 'json', 'go', 'java', 'csharp', 'rust', 'powershell'],
    },
  } satisfies Preset.ThemeConfig,
};

export default config;
