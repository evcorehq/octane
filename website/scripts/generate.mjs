// SPDX-License-Identifier: MIT

// Writes src/data/octane.json: the stories, areas and keywords that the pages
// show. They come from the octane command of this checkout, so a page cannot
// fall behind the code. Needs Go. It also copies the OpenAPI file of the control
// contract to its address on the site.

import {execFileSync} from 'node:child_process';
import {copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {dirname, join} from 'node:path';
import {fileURLToPath} from 'node:url';

const website = dirname(dirname(fileURLToPath(import.meta.url)));
const root = dirname(website);
const work = mkdtempSync(join(tmpdir(), 'octane-website-'));
const binary = join(work, 'octane');

const run = (command, args) =>
  execFileSync(command, args, {cwd: root, encoding: 'utf8', maxBuffer: 1 << 26});
const octane = (...args) => run(binary, args);

// `octane score` knows which area of the specification a story belongs to. A
// report in which every story passed gives the areas and their stories.
function areasOf(stories) {
  const time = '2026-01-01T00:00:00Z';
  const report = join(work, 'octane.json');
  writeFileSync(
    report,
    JSON.stringify({
      schemaVersion: 1,
      octaneVersion: 'website',
      runId: 'website',
      startedAt: time,
      finishedAt: time,
      summary: {total: stories.length, passed: stories.length, failed: 0, skipped: 0, cacheHits: 0},
      stories: stories.map((story) => ({
        testId: story.id,
        scopeKey: 'CP01',
        ocppVersion: story.ocppVersion,
        specRef: story.specRef,
        status: 'passed',
        cacheStatus: 'miss',
        startedAt: time,
        finishedAt: time,
        durationMs: 0,
        findings: [],
        tracePresent: false,
      })),
    }),
  );
  const {versions} = JSON.parse(octane('score', report, '--format', 'json'));
  return new Map(
    versions.map(({ocppVersion, areas}) => [
      ocppVersion,
      areas.map(({name, stories: count}) => ({name, stories: count})),
    ]),
  );
}

// The same pattern can be there for more than one OCPP version. The list
// prints "[layer] [version] pattern", with "unknown" for every version.
function keywordsOf(list) {
  const byPattern = new Map();
  for (const line of list.split('\n').filter(Boolean)) {
    const match = /^\[(\w+)\]\s+\[([^\]]+)\]\s+(.+)$/.exec(line);
    if (!match) {
      throw new Error(`octane keywords list printed an unknown line: ${line}`);
    }
    const [, layer, version, pattern] = match;
    const key = `${layer} ${pattern}`;
    const keyword = byPattern.get(key) ?? {layer, pattern, versions: []};
    if (version !== 'unknown') {
      keyword.versions.push(version);
    }
    byPattern.set(key, keyword);
  }
  return [...byPattern.values()];
}

// The operation of the control contract that does each operator step, in the
// order in which the guide builds them.
const OPERATIONS = [
  ['registerStation', /^the operator has registered station/],
  ['sendCommand', /^the operator asks the CSMS to /],
  ['provisionIdToken', /^the operator has provisioned id token/],
  ['setBootNotification', /^the operator has set the BootNotification answer/],
  ['limitTransaction', /^the operator limits the transaction/],
  ['provideChargingProfiles', /^the operator turns charging profiles/],
  ['pay', /^a driver pays at the payment terminal/],
  ['scanQRCode', /^a driver scans the QR code/],
];

// The command that a step asks for. Two steps of OCPP 1.6 do not name it.
function commandOf(step) {
  const [, name] = /^the operator asks the CSMS to send (\w+)/.exec(step) ?? [];
  if (name) {
    return name;
  }
  if (/to reserve connector/.test(step)) {
    return 'ReserveNow';
  }
  if (/a new password$/.test(step)) {
    return 'ChangeConfiguration';
  }
  throw new Error(`which command does this step ask for? ${step}`);
}

// Reads the operator steps and the prerequisites of a story file.
function operatorSteps(path) {
  const text = readFileSync(join(root, path), 'utf8').replace(/^\s*#.*$/gm, '');
  const operations = new Set();
  const commands = new Set();
  for (const [, step] of text.matchAll(/^\s*(?:Given|When|Then|And|But)\s+((?:the operator|a driver (?:pays|scans)) .*)$/gm)) {
    const operation = OPERATIONS.find(([, pattern]) => pattern.test(step));
    if (!operation) {
      throw new Error(`${path}: no operation for the step: ${step}`);
    }
    operations.add(operation[0]);
    if (operation[0] === 'sendCommand') {
      commands.add(commandOf(step));
    }
  }
  const depends = [...text.matchAll(/^\s*- id:\s*(\S+)/gm)].map(([, id]) => id);
  return {operations, commands, depends};
}

// For each OCPP version: how many stories need each operation, how many run
// with an adapter that has it and the ones before it, and how many need each
// command. A story also needs what its prerequisites need.
function operationsOf(stories) {
  // A story of two versions has the id "<id>@2.1" in the second one, and the
  // prerequisites name the id alone.
  const byId = new Map(stories.map(({id, path}) => [id.replace(/@.*$/, ''), operatorSteps(path)]));
  const needs = (id, seen = new Set()) => {
    const all = new Set();
    if (!seen.has(id)) {
      seen.add(id);
      if (!byId.has(id)) {
        throw new Error(`no story ${id} in this OCPP version`);
      }
      const {operations, depends} = byId.get(id);
      operations.forEach((name) => all.add(name));
      depends.forEach((other) => needs(other, seen).forEach((name) => all.add(name)));
    }
    return all;
  };
  const needed = [...byId.keys()].map((id) => needs(id));
  const operations = OPERATIONS.map(([name], index) => {
    const done = new Set(OPERATIONS.slice(0, index + 1).map(([each]) => each));
    return {
      name,
      stories: needed.filter((all) => all.has(name)).length,
      reached: needed.filter((all) => [...all].every((each) => done.has(each))).length,
    };
  });
  // A person can register the station and the id tokens before a run. The other
  // operations come at a moment that the story decides.
  const before = new Set(['registerStation', 'provisionIdToken']);
  const byHand = needed.filter((all) => [...all].every((each) => before.has(each))).length;
  const counts = new Map();
  for (const {commands} of byId.values()) {
    commands.forEach((name) => counts.set(name, (counts.get(name) ?? 0) + 1));
  }
  const commands = [...counts]
    .map(([name, count]) => ({name, stories: count}))
    .sort((a, b) => b.stories - a.stories || a.name.localeCompare(b.name));
  return {operations, byHand, commands};
}

// The parts of the example adapters that the guide shows. A part stands
// between "region <name>" and "endregion".
function examples() {
  const parts = {};
  const files = {
    python: 'python/adapter.py',
    go: 'go/main.go',
    typescript: 'typescript/adapter.mts',
    java: 'java/src/main/java/Adapter.java',
    csharp: 'csharp/adapter.cs',
    rust: 'rust/src/main.rs',
    openapi: 'openapi/adapter.mts',
  };
  for (const [language, file] of Object.entries(files)) {
    const text = readFileSync(join(website, 'examples', file), 'utf8');
    parts[language] = Object.fromEntries(
      [...text.matchAll(/^( *)(?:#|\/\/) region (\w+)\n([\s\S]*?)^\1(?:#|\/\/) endregion/gm)].map(
        // A region inside a class loses the indent of the class.
        ([, indent, name, code]) => [name, code.replaceAll(new RegExp(`^${indent}`, 'gm'), '').trim()],
      ),
    );
  }
  return parts;
}

// The newest version in CHANGELOG.md, for the names of the release files.
function latestRelease() {
  const found = readFileSync(join(root, 'CHANGELOG.md'), 'utf8').match(/^## \[(\d+\.\d+\.\d+)\]/m);
  if (!found) {
    throw new Error('CHANGELOG.md names no release');
  }
  return found[1];
}

try {
  run('go', ['build', '-o', binary, './cmd/octane']);

  const stories = JSON.parse(octane('list', 'scenarios', '--ocpp-version', 'all', '--format', 'json'));
  const areas = areasOf(stories);
  const versions = [...areas.keys()].map((version) => ({
    version,
    areas: areas.get(version),
    stories: stories
      .filter((story) => story.ocppVersion === version)
      .map(({id, name, specRef = '', path}) => ({id, name, specRef, path})),
    ...operationsOf(stories.filter((story) => story.ocppVersion === version)),
  }));

  const data = join(website, 'src', 'data');
  mkdirSync(data, {recursive: true});
  writeFileSync(
    join(data, 'octane.json'),
    JSON.stringify({
      storyFiles: new Set(stories.map(({path}) => path)).size,
      versions,
      keywords: keywordsOf(octane('keywords', 'list')),
      examples: examples(),
      release: latestRelease(),
    }),
  );

  // The address has the version of the contract, not of OCTANE.
  const contract = join(website, 'static', 'control-contract', 'v1');
  mkdirSync(contract, {recursive: true});
  copyFileSync(join(root, 'docs', 'control-contract', 'openapi.yaml'), join(contract, 'openapi.yaml'));
} finally {
  rmSync(work, {recursive: true});
}
