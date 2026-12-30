# SPDX-License-Identifier: MIT
"""A control adapter for My CSMS. It needs Python 3.10 or later, and nothing else.

The guide "Build an adapter" on the OCTANE website explains each part.
"""

import json
import os
import re
import threading
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, quote, unquote

# region settings
CSMS_URL = os.environ["CSMS_API_URL"].rstrip("/")
CSMS_KEY = os.environ.get("CSMS_API_KEY", "")
TOKEN = os.environ.get("CONTROL_TOKEN", "")
ADDRESS = os.environ.get("CONTROL_LISTEN_ADDRESS", "127.0.0.1:8100")
HOST, _, PORT = ADDRESS.rpartition(":")
# endregion


# region errors
class Failure(Exception):
    """An error answer of the contract."""

    def __init__(self, status, code, message):
        super().__init__(message)
        self.status, self.code = status, code


def invalid(message):
    return Failure(400, "invalid_request", message)


def unknown_station(message):
    return Failure(404, "unknown_station", message)


def not_supported(message):
    return Failure(501, "not_supported", message)


def refused(message):
    return Failure(502, "csms_refused", message)


def unavailable(message):
    return Failure(503, "csms_unavailable", message)
# endregion


# region csms
def encode(text):
    """Encode an id for a path. An id token may hold a slash."""
    return quote(text, safe="")


def csms(method, path, body):
    """Call the API of the CSMS, and give each failure its meaning."""
    request = urllib.request.Request(
        CSMS_URL + path,
        method=method,
        data=json.dumps(body).encode(),
        headers={
            "Content-Type": "application/json",
            "Authorization": f"Bearer {CSMS_KEY}",
        },
    )
    try:
        urllib.request.urlopen(request, timeout=60).close()
    except urllib.error.HTTPError as error:
        answer = error.read(2000).decode(errors="replace")
        text = f"{method} {path}: HTTP {error.code}: {answer}"
        if error.code == 404:
            raise unknown_station(text) from error
        raise refused(text) from error
    except OSError as error:
        raise unavailable(f"{method} {path}: {error}") from error
# endregion


# region register
# The 16 to 20 bytes of a password as hexadecimal digits, or its text.
PASSWORD_16 = re.compile(r"([0-9a-fA-F]{2}){16,20}")
PASSWORD_2X = re.compile(r"[a-zA-Z0-9*_=:+|@.-]{16,64}")


def register_station(station_id, body):
    check_members(body, "ocppVersion", "securityProfile",
                  "basicAuthPassword", "serialNumber", "organizationName")
    version = text(body, "ocppVersion")
    if version not in ("1.6", "2.0.1", "2.1"):
        raise invalid("ocppVersion: want 1.6, 2.0.1 or 2.1")
    form = PASSWORD_16 if version == "1.6" else PASSWORD_2X
    password = text(body, "basicAuthPassword")
    if "basicAuthPassword" in body and not form.fullmatch(password):
        raise invalid("basicAuthPassword: not valid in this version of OCPP")
    if body.get("securityProfile", 0) != 0:
        raise not_supported("My CSMS has no API for security profiles")

    csms("PUT", f"/stations/{encode(station_id)}",
         {"ocppVersion": version})
    return 204
# endregion


# region token
STATUSES_16 = {"Accepted", "Blocked", "Expired", "Invalid"}
STATUSES_2X = STATUSES_16 | {
    "NoCredit", "NotAllowedTypeEVSE", "NotAtThisLocation", "NotAtThisTime",
    "Unknown",
}


# Each version of OCPP has its own rules for an id token.
TYPES_201 = {"Central", "eMAID", "ISO14443", "ISO15693", "KeyCode", "Local",
             "MacAddress"}
# An identifierString of OCPP 2.0.1 and 2.1.
IDENTIFIER = re.compile(r"[a-zA-Z0-9*_=:+|@.-]+")
MAX_TOKEN = {"1.6": 20, "2.0.1": 36, "2.1": 255}
TOKEN_MEMBERS = {
    "1.6": ("parentIdTag",),
    "2.0.1": ("type", "groupIdToken"),
    "2.1": ("type", "groupIdToken", "account"),
}


def check_token(token, body):
    version = text(body, "ocppVersion")
    if version not in MAX_TOKEN:
        raise invalid("ocppVersion: want 1.6, 2.0.1 or 2.1")
    check_members(body, "ocppVersion", "status", "expiryDate",
                  *TOKEN_MEMBERS[version])
    statuses = STATUSES_16 if version == "1.6" else STATUSES_2X
    if text(body, "status") not in statuses:
        raise invalid(f"status: want one of {sorted(statuses)}")
    check_id(version, token, text(body, "type"))
    if "groupIdToken" in body:
        group = body["groupIdToken"]
        if not isinstance(group, dict):
            raise invalid("groupIdToken: want an object")
        check_members(group, "idToken", "type")
        check_id(version, text(group, "idToken"), text(group, "type"))


def check_id(version, token, kind):
    if not 1 <= len(token) <= MAX_TOKEN[version]:
        raise invalid(f"the id token: want 1 to {MAX_TOKEN[version]} characters")
    if version != "1.6" and not IDENTIFIER.fullmatch(token):
        raise invalid("the id token: want an identifierString")
    if version == "2.0.1" and kind not in TYPES_201:
        raise invalid(f"type: want one of {sorted(TYPES_201)}")
    if version == "2.1" and not 1 <= len(kind) <= 20:
        raise invalid("type: want 1 to 20 characters")
    # Its idToken is empty, so there is nothing to provision.
    if kind == "NoAuthorization":
        raise invalid("type: NoAuthorization has no id token")


def provision_id_token(token, body):
    check_token(token, body)
    for member in ("parentIdTag", "groupIdToken", "account"):
        if member in body:
            raise not_supported(f"My CSMS has no API for {member}")

    # Every member goes along, also an empty one. So the values of an earlier
    # story do not stay.
    csms("PUT", f"/tokens/{encode(token)}", {
        "status": body["status"],
        "type": body.get("type"),
        "expiryDate": body.get("expiryDate"),
    })
    return 204
# endregion


# region command
# Each version of OCPP has its own commands.
ACTIONS_16 = {
    "CancelReservation", "CertificateSigned", "ChangeAvailability",
    "ChangeConfiguration", "ClearCache", "ClearChargingProfile", "DataTransfer",
    "DeleteCertificate", "ExtendedTriggerMessage", "GetCompositeSchedule",
    "GetConfiguration", "GetDiagnostics", "GetInstalledCertificateIds",
    "GetLocalListVersion", "GetLog", "InstallCertificate",
    "RemoteStartTransaction", "RemoteStopTransaction", "ReserveNow", "Reset",
    "SendLocalList", "SetChargingProfile", "SignedUpdateFirmware",
    "TriggerMessage", "UnlockConnector", "UpdateFirmware",
}
ACTIONS_201 = {
    "CancelReservation", "CertificateSigned", "ChangeAvailability",
    "ClearCache", "ClearChargingProfile", "ClearDisplayMessage",
    "ClearVariableMonitoring", "CostUpdated", "CustomerInformation",
    "DataTransfer", "DeleteCertificate", "GetBaseReport", "GetChargingProfiles",
    "GetCompositeSchedule", "GetDisplayMessages", "GetInstalledCertificateIds",
    "GetLocalListVersion", "GetLog", "GetMonitoringReport", "GetReport",
    "GetTransactionStatus", "GetVariables", "InstallCertificate",
    "PublishFirmware", "RequestStartTransaction", "RequestStopTransaction",
    "ReserveNow", "Reset", "SendLocalList", "SetChargingProfile",
    "SetDisplayMessage", "SetMonitoringBase", "SetMonitoringLevel",
    "SetNetworkProfile", "SetVariableMonitoring", "SetVariables",
    "TriggerMessage", "UnlockConnector", "UnpublishFirmware", "UpdateFirmware",
}
ACTIONS_21 = ACTIONS_201 | {
    "AFRRSignal", "AdjustPeriodicEventStream", "ChangeTransactionTariff",
    "ClearDERControl", "ClearTariffs", "GetDERControl",
    "GetPeriodicEventStream", "GetTariffs", "NotifyAllowedEnergyTransfer",
    "NotifyWebPaymentStarted", "RequestBatterySwap", "SetDERControl",
    "SetDefaultTariff", "UpdateDynamicSchedule", "UsePriorityCharging",
}
ACTIONS = {"1.6": ACTIONS_16, "2.0.1": ACTIONS_201, "2.1": ACTIONS_21}


def send_command(station_id, version, action, payload):
    if version not in ACTIONS:
        raise invalid("ocppVersion: want 1.6, 2.0.1 or 2.1")
    if action not in ACTIONS[version]:
        raise invalid(f"a CSMS sends no {action} in OCPP {version}")

    # My CSMS answers when the station has answered, and in a story the station
    # answers only after this call has ended. So wait a short time, in which an
    # early refusal arrives, and let the request go on in the background.
    failures = []

    def send():
        try:
            csms("POST",
                 f"/stations/{encode(station_id)}/commands/{encode(action)}",
                 payload)
        except Failure as failure:
            failures.append(failure)
            print(f"{action} for {station_id}: {failure}", flush=True)

    thread = threading.Thread(target=send, daemon=True)
    thread.start()
    thread.join(timeout=2)
    if failures:
        raise failures[0]
    return 202
# endregion


# region boot
def set_boot_notification(station_id, body):
    check_members(body, "status", "interval")
    if body.get("status") not in ("Accepted", "Pending", "Rejected"):
        raise invalid("status: want Accepted, Pending or Rejected")

    csms("PUT", f"/stations/{encode(station_id)}/boot-notification", body)
    return 204
# endregion


# region server
def check_members(body, *known):
    for member in body:
        if member not in known:
            raise invalid(f"{member}: the contract has no such member")


def text(body, member):
    """Return the text of a member, or "" when it is absent or no text."""
    value = body.get(member)
    return value if isinstance(value, str) else ""


def route(method, target, body):
    """Do the operation of a request, and return the status of the answer."""
    path, _, query = target.partition("?")
    # Split first and decode then: an id token may hold a slash.
    match method, [unquote(part) for part in path.split("/")]:
        case "PUT", ["", "v1", "stations", station]:
            return register_station(station, body)
        case "PUT", ["", "v1", "stations", station, "boot-notification"]:
            return set_boot_notification(station, body)
        case "POST", ["", "v1", "stations", station, "commands", action]:
            version = parse_qs(query).get("ocppVersion", [""])[0]
            return send_command(station, version, action, body)
        case "PUT", ["", "v1", "id-tokens", token]:
            return provision_id_token(token, body)
    raise not_supported(f"this adapter has no {method} {path}")


class Handler(BaseHTTPRequestHandler):
    def answer(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        try:
            header = self.headers.get("Authorization")
            if TOKEN and header != f"Bearer {TOKEN}":
                raise Failure(401, "unauthorized", "wrong bearer token")
            try:
                body = json.loads(body)
            except ValueError as error:
                raise invalid(f"the body is not JSON: {error}") from error
            if not isinstance(body, dict):
                raise invalid("the body is not a JSON object")
            status, content = route(self.command, self.path, body), b""
        except Failure as failure:
            status = failure.status
            content = json.dumps(
                {"error": failure.code, "message": str(failure)}).encode()

        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(content)))
        self.end_headers()
        self.wfile.write(content)

    do_PUT = do_POST = answer


if __name__ == "__main__":
    print(f"control adapter on http://{HOST}:{PORT}", flush=True)
    ThreadingHTTPServer((HOST, int(PORT)), Handler).serve_forever()
# endregion
