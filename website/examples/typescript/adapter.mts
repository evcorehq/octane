// SPDX-License-Identifier: MIT

// A control adapter for My CSMS. It needs Node.js 22.18 or later, and nothing
// else. The guide "Build an adapter" on the OCTANE website explains each part.

import {createServer, type IncomingMessage} from 'node:http';

type Body = Record<string, unknown>;

// region settings
const env = process.env;
const CSMS_URL = (env.CSMS_API_URL ?? '').replace(/\/$/, '');
const CSMS_KEY = env.CSMS_API_KEY ?? '';
const TOKEN = env.CONTROL_TOKEN ?? '';
const ADDRESS = new URL(`http://${env.CONTROL_LISTEN_ADDRESS ?? '127.0.0.1:8100'}`);
if (!CSMS_URL) {
  throw new Error('set CSMS_API_URL');
}
// endregion

// region errors
/** An error answer of the contract. */
class Failure extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

const invalid = (message: string) => new Failure(400, 'invalid_request', message);
const unknownStation = (message: string) => new Failure(404, 'unknown_station', message);
const notSupported = (message: string) => new Failure(501, 'not_supported', message);
const refused = (message: string) => new Failure(502, 'csms_refused', message);
const unavailable = (message: string) => new Failure(503, 'csms_unavailable', message);
// endregion

// region csms
/** Calls the API of the CSMS, and gives each failure its meaning. */
async function csms(method: string, path: string, body: Body): Promise<void> {
  let status: number;
  let answer: string;
  try {
    const response = await fetch(CSMS_URL + path, {
      method,
      body: JSON.stringify(body),
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${CSMS_KEY}`,
      },
      signal: AbortSignal.timeout(60_000),
    });
    status = response.status;
    answer = (await response.text()).slice(0, 2000);
  } catch (error) {
    const {message, cause} = error as Error;
    throw unavailable(`${method} ${path}: ${message} ${cause ?? ''}`);
  }
  if (status >= 200 && status < 300) {
    return;
  }
  const text = `${method} ${path}: HTTP ${status}: ${answer}`;
  throw status === 404 ? unknownStation(text) : refused(text);
}
// endregion

// region register
// The 16 to 20 bytes of a password as hexadecimal digits, or its text.
const PASSWORD_16 = /^([0-9a-fA-F]{2}){16,20}$/;
const PASSWORD_2X = /^[a-zA-Z0-9*_=:+|@.-]{16,64}$/;

async function registerStation(station: string, body: Body): Promise<number> {
  checkMembers(body, 'ocppVersion', 'securityProfile', 'basicAuthPassword',
    'serialNumber', 'organizationName');
  if (!['1.6', '2.0.1', '2.1'].includes(body.ocppVersion as string)) {
    throw invalid('ocppVersion: want 1.6, 2.0.1 or 2.1');
  }
  const form = body.ocppVersion === '1.6' ? PASSWORD_16 : PASSWORD_2X;
  if ('basicAuthPassword' in body && !form.test(text(body, 'basicAuthPassword'))) {
    throw invalid('basicAuthPassword: not valid in this version of OCPP');
  }
  if ((body.securityProfile ?? 0) !== 0) {
    throw notSupported('My CSMS has no API for security profiles');
  }

  await csms('PUT', `/stations/${encodeURIComponent(station)}`, {
    ocppVersion: body.ocppVersion,
  });
  return 204;
}
// endregion

// region token
const STATUSES_16 = ['Accepted', 'Blocked', 'Expired', 'Invalid'];
const STATUSES_2X = [
  ...STATUSES_16, 'NoCredit', 'NotAllowedTypeEVSE', 'NotAtThisLocation',
  'NotAtThisTime', 'Unknown',
];

// Each version of OCPP has its own rules for an id token.
const TYPES_201 = ['Central', 'eMAID', 'ISO14443', 'ISO15693', 'KeyCode', 'Local',
  'MacAddress'];
// An identifierString of OCPP 2.0.1 and 2.1.
const IDENTIFIER = /^[a-zA-Z0-9*_=:+|@.-]+$/;
const TOKEN_RULES = new Map([
  ['1.6', {max: 20, statuses: STATUSES_16, members: ['parentIdTag']}],
  ['2.0.1', {max: 36, statuses: STATUSES_2X, members: ['type', 'groupIdToken']}],
  ['2.1', {max: 255, statuses: STATUSES_2X, members: ['type', 'groupIdToken', 'account']}],
]);

function checkToken(token: string, body: Body): void {
  const version = body.ocppVersion as string;
  const rules = TOKEN_RULES.get(version);
  if (!rules) {
    throw invalid('ocppVersion: want 1.6, 2.0.1 or 2.1');
  }
  checkMembers(body, 'ocppVersion', 'status', 'expiryDate', ...rules.members);
  if (!rules.statuses.includes(body.status as string)) {
    throw invalid(`status: want one of ${rules.statuses.join(', ')}`);
  }
  checkId(version, rules.max, token, text(body, 'type'));
  if ('groupIdToken' in body) {
    if (!isObject(body.groupIdToken)) {
      throw invalid('groupIdToken: want an object');
    }
    const group = body.groupIdToken;
    checkMembers(group, 'idToken', 'type');
    checkId(version, rules.max, text(group, 'idToken'), text(group, 'type'));
  }
}

function checkId(version: string, max: number, token: string, type: string): void {
  if (token.length < 1 || token.length > max) {
    throw invalid(`the id token: want 1 to ${max} characters`);
  }
  if (version !== '1.6' && !IDENTIFIER.test(token)) {
    throw invalid('the id token: want an identifierString');
  }
  if (version === '2.0.1' && !TYPES_201.includes(type)) {
    throw invalid(`type: want one of ${TYPES_201.join(', ')}`);
  }
  if (version === '2.1' && (type.length < 1 || type.length > 20)) {
    throw invalid('type: want 1 to 20 characters');
  }
  // Its idToken is empty, so there is nothing to provision.
  if (type === 'NoAuthorization') {
    throw invalid('type: NoAuthorization has no id token');
  }
}

async function provisionIdToken(token: string, body: Body): Promise<number> {
  checkToken(token, body);
  for (const member of ['parentIdTag', 'groupIdToken', 'account']) {
    if (member in body) {
      throw notSupported(`My CSMS has no API for ${member}`);
    }
  }

  // Every member goes along, also an empty one. So the values of an earlier
  // story do not stay.
  await csms('PUT', `/tokens/${encodeURIComponent(token)}`, {
    status: body.status,
    type: body.type ?? null,
    expiryDate: body.expiryDate ?? null,
  });
  return 204;
}
// endregion

// region command
// Each version of OCPP has its own commands.
const ACTIONS_16 = [
  'CancelReservation', 'CertificateSigned', 'ChangeAvailability', 'ChangeConfiguration',
  'ClearCache', 'ClearChargingProfile', 'DataTransfer', 'DeleteCertificate',
  'ExtendedTriggerMessage', 'GetCompositeSchedule', 'GetConfiguration',
  'GetDiagnostics', 'GetInstalledCertificateIds', 'GetLocalListVersion', 'GetLog',
  'InstallCertificate', 'RemoteStartTransaction', 'RemoteStopTransaction', 'ReserveNow',
  'Reset', 'SendLocalList', 'SetChargingProfile', 'SignedUpdateFirmware',
  'TriggerMessage', 'UnlockConnector', 'UpdateFirmware',
];
const ACTIONS_201 = [
  'CancelReservation', 'CertificateSigned', 'ChangeAvailability', 'ClearCache',
  'ClearChargingProfile', 'ClearDisplayMessage', 'ClearVariableMonitoring',
  'CostUpdated', 'CustomerInformation', 'DataTransfer', 'DeleteCertificate',
  'GetBaseReport', 'GetChargingProfiles', 'GetCompositeSchedule', 'GetDisplayMessages',
  'GetInstalledCertificateIds', 'GetLocalListVersion', 'GetLog', 'GetMonitoringReport',
  'GetReport', 'GetTransactionStatus', 'GetVariables', 'InstallCertificate',
  'PublishFirmware', 'RequestStartTransaction', 'RequestStopTransaction', 'ReserveNow',
  'Reset', 'SendLocalList', 'SetChargingProfile', 'SetDisplayMessage',
  'SetMonitoringBase', 'SetMonitoringLevel', 'SetNetworkProfile',
  'SetVariableMonitoring', 'SetVariables', 'TriggerMessage', 'UnlockConnector',
  'UnpublishFirmware', 'UpdateFirmware',
];
const ACTIONS_21 = [
  ...ACTIONS_201,
  'AFRRSignal', 'AdjustPeriodicEventStream', 'ChangeTransactionTariff',
  'ClearDERControl', 'ClearTariffs', 'GetDERControl', 'GetPeriodicEventStream',
  'GetTariffs', 'NotifyAllowedEnergyTransfer', 'NotifyWebPaymentStarted',
  'RequestBatterySwap', 'SetDERControl', 'SetDefaultTariff', 'UpdateDynamicSchedule',
  'UsePriorityCharging',
];
const ACTIONS = new Map([['1.6', ACTIONS_16], ['2.0.1', ACTIONS_201], ['2.1', ACTIONS_21]]);

async function sendCommand(
  station: string, version: string, action: string, payload: Body,
): Promise<number> {
  const actions = ACTIONS.get(version);
  if (!actions) {
    throw invalid('ocppVersion: want 1.6, 2.0.1 or 2.1');
  }
  if (!actions.includes(action)) {
    throw invalid(`a CSMS sends no ${action} in OCPP ${version}`);
  }

  // My CSMS answers when the station has answered, and in a story the station
  // answers only after this call has ended. So wait a short time, in which an
  // early refusal arrives, and let the request go on in the background.
  const path =
    `/stations/${encodeURIComponent(station)}/commands/${encodeURIComponent(action)}`;
  const sent = csms('POST', path, payload);
  sent.catch((failure) => console.error(`${action} for ${station}: ${failure.message}`));

  await Promise.race([sent, new Promise((resolve) => setTimeout(resolve, 2000))]);
  return 202;
}
// endregion

// region boot
async function setBootNotification(station: string, body: Body): Promise<number> {
  checkMembers(body, 'status', 'interval');
  if (!['Accepted', 'Pending', 'Rejected'].includes(body.status as string)) {
    throw invalid('status: want Accepted, Pending or Rejected');
  }

  await csms('PUT', `/stations/${encodeURIComponent(station)}/boot-notification`, body);
  return 204;
}
// endregion

// region server
function checkMembers(body: Body, ...known: string[]): void {
  for (const member of Object.keys(body)) {
    if (!known.includes(member)) {
      throw invalid(`${member}: the contract has no such member`);
    }
  }
}

/** Returns the text of a member, or '' when it is absent or no text. */
function text(body: Body, member: string): string {
  const value = body[member];
  return typeof value === 'string' ? value : '';
}

function isObject(value: unknown): value is Body {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function decode(part: string): string {
  try {
    return decodeURIComponent(part);
  } catch {
    throw invalid(`${part}: wrong encoding in the path`);
  }
}

/** Does the operation of a request, and returns the status of the answer. */
function route(method: string, target: string, body: Body): Promise<number> {
  const [path, query] = target.split('?');
  // Split first and decode then: an id token may hold a slash.
  const [, version, kind, id, operation, action, ...rest] = path.split('/').map(decode);
  if (version === 'v1' && id && rest.length === 0) {
    const request = [method, kind, operation, action && '*'].filter(Boolean).join(' ');
    switch (request) {
      case 'PUT stations':
        return registerStation(id, body);
      case 'PUT stations boot-notification':
        return setBootNotification(id, body);
      case 'POST stations commands *':
        return sendCommand(id, new URLSearchParams(query).get('ocppVersion') ?? '', action, body);
      case 'PUT id-tokens':
        return provisionIdToken(id, body);
    }
  }
  throw notSupported(`this adapter has no ${method} ${path}`);
}

async function read(request: IncomingMessage): Promise<Body> {
  const chunks: Buffer[] = [];
  for await (const chunk of request) {
    chunks.push(chunk);
  }
  let body: unknown;
  try {
    body = JSON.parse(Buffer.concat(chunks).toString());
  } catch (error) {
    throw invalid(`the body is not JSON: ${error}`);
  }
  if (!isObject(body)) {
    throw invalid('the body is not a JSON object');
  }
  return body;
}

const server = createServer(async (request, response) => {
  let status: number;
  let content = '';
  try {
    if (TOKEN && request.headers.authorization !== `Bearer ${TOKEN}`) {
      throw new Failure(401, 'unauthorized', 'wrong bearer token');
    }
    status = await route(request.method ?? '', request.url ?? '', await read(request));
  } catch (error) {
    if (!(error instanceof Failure)) {
      throw error;
    }
    status = error.status;
    content = JSON.stringify({error: error.code, message: error.message});
  }
  response.writeHead(status, {'Content-Type': 'application/json'}).end(content);
});

server.listen(Number(ADDRESS.port || 80), ADDRESS.hostname, () => {
  console.log(`control adapter on ${ADDRESS.origin}`);
});
// endregion
