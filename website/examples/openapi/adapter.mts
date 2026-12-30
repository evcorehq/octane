// SPDX-License-Identifier: MIT

// A control adapter for My CSMS that takes its routes and its checks from the
// OpenAPI file of the control contract. It needs Node.js 22.18 or later. The
// guide "Start from the OpenAPI file" on the OCTANE website explains it.

import {createServer} from 'node:http';
import {OpenAPIBackend, type Context} from 'openapi-backend';

type Answer = {status: number; body?: {error: string; message: string}};

const env = process.env;
const CSMS_URL = (env.CSMS_API_URL ?? '').replace(/\/$/, '');
const TOKEN = env.CONTROL_TOKEN ?? '';
const ADDRESS = new URL(`http://${env.CONTROL_LISTEN_ADDRESS ?? '127.0.0.1:8100'}`);
if (!CSMS_URL) {
  throw new Error('set CSMS_API_URL');
}

const failure = (status: number, error: string, message: string): Answer => ({
  status,
  body: {error, message},
});
const notSupported = (message: string) => failure(501, 'not_supported', message);

/** Calls the API of the CSMS. Gives `done`, or the error answer of the contract. */
async function csms(done: number, method: string, path: string, body: unknown): Promise<Answer> {
  const call = `${method} ${path}`;
  try {
    const response = await fetch(CSMS_URL + path, {
      method,
      body: JSON.stringify(body),
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${env.CSMS_API_KEY ?? ''}`,
      },
      signal: AbortSignal.timeout(60_000),
    });
    if (response.ok) {
      return {status: done};
    }
    const text = `${call}: HTTP ${response.status}: ${(await response.text()).slice(0, 2000)}`;
    return response.status === 404
      ? failure(404, 'unknown_station', text)
      : failure(502, 'csms_refused', text);
  } catch (error) {
    return failure(503, 'csms_unavailable', `${call}: ${error}`);
  }
}

// region operations
const id = encodeURIComponent;

// Each version of OCPP has its own commands. The file cannot say which.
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

// One function for each operationId of the file that My CSMS has an API for.
const operations = {
  registerStation({request}: Context): Promise<Answer> | Answer {
    const {ocppVersion, securityProfile = 0} = request.requestBody;
    if (securityProfile !== 0) {
      return notSupported('My CSMS has no API for security profiles');
    }
    return csms(204, 'PUT', `/stations/${id(request.params.stationId as string)}`, {ocppVersion});
  },

  provisionIdToken({request}: Context): Promise<Answer> | Answer {
    const {ocppVersion, status, type, expiryDate, ...others} = request.requestBody;
    // The file gives the longest id token of OCPP 2.1. The others are shorter.
    const max = new Map([['1.6', 20], ['2.0.1', 36]]).get(ocppVersion) ?? 255;
    if (request.params.idToken.length > max) {
      return failure(400, 'invalid_request', `the id token has more than ${max} characters`);
    }
    if (ocppVersion !== '1.6' && !/^[a-zA-Z0-9*_=:+|@.-]+$/.test(request.params.idToken as string)) {
      return failure(400, 'invalid_request', 'the id token is not an identifierString');
    }
    const [other] = Object.keys(others);
    if (other) {
      return notSupported(`My CSMS has no API for ${other}`);
    }
    // null removes the value of an earlier story.
    return csms(204, 'PUT', `/tokens/${id(request.params.idToken as string)}`, {
      status,
      type: type ?? null,
      expiryDate: expiryDate ?? null,
    });
  },

  setBootNotification({request}: Context): Promise<Answer> {
    const station = id(request.params.stationId as string);
    return csms(204, 'PUT', `/stations/${station}/boot-notification`, request.requestBody);
  },

  sendCommand({request}: Context): Promise<Answer> | Answer {
    const {stationId, action} = request.params as Record<string, string>;
    const version = request.query.ocppVersion as string;
    if (!ACTIONS.get(version)?.includes(action)) {
      return failure(400, 'invalid_request', `a CSMS sends no ${action} in OCPP ${version}`);
    }
    const sent = csms(202, 'POST', `/stations/${id(stationId)}/commands/${id(action)}`, request.requestBody);
    // My CSMS answers when the station has answered, and the station answers only
    // after this call. So wait for an early refusal, and no longer.
    const early = new Promise<Answer>((resolve) => setTimeout(resolve, 2000, {status: 202}));
    return Promise.race([sent, early]);
  },
};
// endregion

// region server
const api = new OpenAPIBackend({
  definition: process.argv[2] ?? 'openapi.yaml',
  strict: true, // A file that is absent or not valid stops the program.
  handlers: {
    ...operations,
    // The library calls these. Without them, it does not know the error answers.
    validationFail: ({validation}: Context) =>
      failure(400, 'invalid_request', JSON.stringify(validation.errors)),
    notImplemented: ({operation}: Context) =>
      notSupported(`this adapter has no ${operation.operationId}`),
    notFound: ({request}: Context) =>
      notSupported(`the contract has no ${request.method} ${request.path}`),
  },
});
await api.init();

createServer(async (request, response) => {
  let answer: Answer;
  // The token is optional in the contract, so check it only when there is one.
  if (TOKEN && request.headers.authorization !== `Bearer ${TOKEN}`) {
    answer = failure(401, 'unauthorized', 'missing or wrong bearer token');
  } else {
    let body = '';
    for await (const chunk of request.setEncoding('utf8')) {
      body += chunk;
    }
    answer = await api.handleRequest({
      method: request.method ?? '',
      path: request.url ?? '',
      headers: request.headers as Record<string, string>,
      body,
    });
  }
  response.writeHead(answer.status, {'Content-Type': 'application/json'});
  response.end(answer.body && JSON.stringify(answer.body));
}).listen(Number(ADDRESS.port), ADDRESS.hostname, () => {
  console.log(`control adapter on ${ADDRESS.origin}`);
});
// endregion
