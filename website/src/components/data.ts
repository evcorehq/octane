// SPDX-License-Identifier: MIT

// scripts/generate.mjs writes the JSON file before each build.
import json from '../data/octane.json';

export type Area = {name: string; stories: number};
export type Story = {id: string; name: string; specRef: string; path: string};
/** `reached` counts the stories that run with this operation and those before it. */
export type Operation = {name: string; stories: number; reached: number};
export type Command = {name: string; stories: number};
export type Version = {
  version: string;
  areas: Area[];
  stories: Story[];
  operations: Operation[];
  /** Stories that need no adapter once a person has set up the station and id tokens. */
  byHand: number;
  commands: Command[];
};
export type Keyword = {layer: string; pattern: string; versions: string[]};

type Data = {
  /** Number of `.story` files. A file can be a story of two OCPP versions. */
  storyFiles: number;
  versions: Version[];
  keywords: Keyword[];
  /** The parts of the example adapters, by language and name. */
  examples: Record<string, Record<string, string>>;
  /** The newest released version, without the "v". */
  release: string;
};

const data: Data = json;

export const {storyFiles, versions, keywords, examples, release} = data;

export function versionNamed(name: string): Version {
  const found = versions.find(({version}) => version === name);
  if (!found) {
    throw new Error(`no stories for OCPP ${name}`);
  }
  return found;
}
