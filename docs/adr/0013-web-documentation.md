# ADR 0013: Web Documentation — Docusaurus, Separate from Man Pages

- **Status:** Accepted
- **Date:** 2026-04-26
- **Amended:** 2026-12-27 — the site loads Google Tag Manager after consent, and has a privacy notice
- **Deciders:** Project maintainer, Docs
- **Constitution principles touched:** II (Two Distribution Surfaces)

## Context

Man pages (ADR 0011) cover operator reference for users with the
binary installed. They are not appropriate for:

- Onboarding flows ("getting started in 5 minutes").
- Conceptual narrative with diagrams.
- Deep tutorials that walk through writing a story and running it.
- Conformance scenario catalog browsing with cross-references.
- Profile registry discovery.
- Public-facing project marketing.

A web docs site is the right surface for these. The question is
whether the website should re-render man-page content (single source,
two outputs) or maintain its own content tree separate from man
sources.

## Decision

Adopt **Docusaurus** under `website/`, with content **separate** from
man-page sources. The website is its own information architecture,
not an HTML render of the man pages.

### Rationale for separation

- Man pages and web docs serve different reading modes. `man octane.7`
  is a 400-line concept dump; the website's "Getting Started" is a
  guided walkthrough with screenshots and code samples that wouldn't
  render in a terminal.
- Single-source-pipelines collapse under different content shapes:
  forcing a tutorial into the section-7 mdoc format makes both the
  man page and the web page worse.
- Cross-references work naturally between the two surfaces:
  - Web pages link to man pages via `man:octane(1)` style hints.
  - Man pages cite the website as `https://evcorehq.github.io/octane/docs/<topic>`.

### Site structure

```text
website/
├── docs/
│   ├── intro.md                      # what is OCTANE, why use it
│   ├── getting-started.md            # 5-minute first run
│   ├── installation.md               # apt/dnf/brew/scoop/docker
│   ├── concepts/
│   │   ├── wire-conformance.md
│   │   ├── stories.md
│   │   ├── profiles.md
│   │   └── multi-station.md
│   ├── authoring/
│   │   ├── first-story.md
│   │   ├── keywords-reference.md
│   │   └── multi-station-patterns.md
│   ├── operations/
│   │   ├── ci-integration.md
│   │   ├── reports.md
│   │   └── troubleshooting.md
│   ├── reference/
│   │   ├── cli.md
│   │   ├── config-schema.md
│   │   ├── story-grammar.md          # cross-link to ADR 0006
│   │   └── exit-codes.md
│   └── adrs/                         # symlink to docs/adr/
├── src/
├── docusaurus.config.ts
├── sidebars.ts
└── package.json
```

### Generated content (the limited single-source pipeline)

`website/scripts/generate.mjs` builds the `octane` binary and writes what it
prints to `website/src/data/octane.json`, which git ignores:

1. the stories of each OCPP version, with their areas;
2. the registered keywords, with their layers and versions.

The pages `reference/ocpp-coverage.mdx` and `reference/keyword-catalog.mdx`, and
every number of stories on the site, come from that file. The script runs before
each build, so the site cannot fall behind the code. That is why the site needs Go
to build.

The first plan was to generate `reference/cli.md` and
`reference/config-schema.md` as well. They are written by hand.

Everything else is hand-written.

### Hosting and deployment

- Hosted at `https://evcorehq.github.io/octane/`, on GitHub Pages. A domain of its own can
  come later.
- Workflow `.github/workflows/docs.yml` runs on every push to `main` that
  changes the site, the stories or the keywords:
  - Generates the data.
  - Builds the Docusaurus site.
  - Validates internal links.
  - Deploys.
- A versioned snapshot is taken on every release tag using
  Docusaurus's built-in versioning (`docusaurus docs:version`).

### Search

Algolia DocSearch (free for open-source) indexes the site. Until the
DocSearch application is approved, the local `@easyops-cn/docusaurus-search-local`
plugin provides client-side search.

### Themes and styling

- Default Docusaurus theme with a custom logo and a single accent
  colour aligned with the OCTANE brand (decision deferred to a
  brand sub-issue).

### Analytics

- The site loads one Google Tag Manager container, `GTM-TNFVD8R9`, and only after the
  visitor accepts it. Nothing goes to Tag Manager or Google Analytics before that, or after
  a refusal. So a visitor who refuses is not counted.
- "Refuse" is as easy as "Accept", and "Cookie settings" in the footer changes the choice,
  as the cookie guide of the Spanish data protection agency (AEPD) asks. The site asks
  again after 12 months.
- Consent mode v2 states the choice to the Google tags. Consent for advertising is always
  `denied`.
- `website/src/analytics/` does this without the Tag Manager plugin of Docusaurus, because
  the plugin loads the container before the visitor can choose.
- The container holds the Google Analytics property `G-DGHSR5KEY5`. It forwards an event
  that the site sends with `gtag('event', ...)`, and needs no tag for it. It ignores a
  plain `dataLayer.push({event: ...})`. The site sends these events:

  | Event | Parameters | When |
  | ----- | ---------- | ---- |
  | `copy_code` | `code_language`, `code_text` (first line, 100 characters) | the copy button of a code block |
  | `select_tab` | `tab_label` | a tab of a system or a language |
  | `search` | `search_term` (100 characters) | the visitor stops typing in the search field |
  | `read_section` | `section_id` | a section heading stays on the screen for a second, once per page view |
  | `video_start`, `video_complete` | `video_title` | a video of the site |

- Enhanced measurement in Google Analytics counts pages, scrolls, downloads and links to
  other sites. The site does not send events for those. Leave "Page changes based on browser
  history events" on, because the site changes pages without a new load.
- `website/src/pages/privacy.md` is the privacy notice. Update it when a tag or an event
  changes what the site collects.
- The first version of this ADR had no analytics.

### Build dependencies

- Node 26+ LTS for Docusaurus.
- Confined to `website/`; the rest of the repo remains Go-only.
- `package-lock.json` committed; CI runs `npm ci`, never `npm install`.

## Consequences

### Positive

- Onboarding, tutorials, and concept narrative get the right medium.
- The man pages remain terse and reference-grade, which is what they
  should be.
- Generated lists eliminate drift between the binary and the pages about
  stories and keywords.
- Versioned snapshots let users targeting an older OCTANE release
  read the docs for that release.

### Negative

- Node toolchain in a Go-first project. Confined to `website/`;
  contributors who do not edit docs do not need Node.
- Docusaurus version churn. Mitigated by pinning the major version
  and bumping deliberately on a documented cadence.

### Neutral

- The site competes for the project's mindshare with the README and
  the man pages. Resolved by treating each surface as having a
  specific job: README is repository-level introduction, man pages
  are reference, website is everything in between.

## Alternatives considered

- **Single-source-of-truth with man pages as input.** Considered and
  rejected: man-flavored content is too constrained for tutorials.
- **mdBook / Hugo / Zola.** Considered. Docusaurus has stronger
  versioning, search, and CSDS-friendly defaults; ecosystem
  familiarity is also higher among the OCPP / industrial-IT user
  base.
- **No website — README + GitHub wiki only.** Rejected: GitHub Wiki
  is unindexed by search engines and discourages PR-reviewable docs
  changes.
- **Hosted GitBook / ReadTheDocs.** Considered. Self-hosting via
  GitHub Pages avoids vendor lock-in and matches the project's
  open-source posture.

## References

- Constitution: principle II
- ADR 0011 (man pages)
- Docusaurus: <https://docusaurus.io/>
