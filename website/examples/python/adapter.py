# SPDX-License-Identifier: MIT
"""A control adapter for My CSMS. It needs Python 3.10 or later, and nothing else.

The guide "Build an adapter" on the OCTANE website explains each part.
"""

import json
import os
import threading
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import quote, unquote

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
def register_station(station_id, body):
    check_members(body, "ocppVersion", "securityProfile",
                  "basicAuthPassword", "serialNumber", "organizationName")
    if body.get("ocppVersion") not in ("1.6", "2.0.1", "2.1"):
        raise invalid("ocppVersion: want 1.6, 2.0.1 or 2.1")
    if body.get("securityProfile", 0) != 0:
        raise not_supported("My CSMS has no API for security profiles")

    csms("PUT", f"/stations/{encode(station_id)}",
         {"ocppVersion": body["ocppVersion"]})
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
MAX_TOKEN = {"1.6": 20, "2.0.1": 36, "2.1": 255}
TOKEN_MEMBERS = {
    "1.6": ("parentIdTag",),
    "2.0.1": ("type", "groupId"),
    "2.1": ("type", "groupId", "account"),
}


def check_token(token, body):
    version = body.get("ocppVersion")
    if version not in MAX_TOKEN:
        raise invalid("ocppVersion: want 1.6, 2.0.1 or 2.1")
    check_members(body, "ocppVersion", "status", "expiryDate",
                  *TOKEN_MEMBERS[version])
    if len(token) > MAX_TOKEN[version]:
        raise invalid(f"the id token has more than {MAX_TOKEN[version]} characters")
    statuses = STATUSES_16 if version == "1.6" else STATUSES_2X
    if body.get("status") not in statuses:
        raise invalid(f"status: want one of {sorted(statuses)}")
    kind = body.get("type", "")
    if version == "2.0.1" and kind not in TYPES_201:
        raise invalid(f"type: want one of {sorted(TYPES_201)}")
    if version == "2.1" and not 1 <= len(kind) <= 20:
        raise invalid("type: want 1 to 20 characters")


def provision_id_token(token, body):
    check_token(token, body)
    for member in ("parentIdTag", "groupId", "account"):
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
def send_command(station_id, action, payload):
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


def route(method, path, body):
    """Do the operation of a request, and return the status of the answer."""
    # Split first and decode then: an id token may hold a slash.
    match method, [unquote(part) for part in path.split("/")]:
        case "PUT", ["", "v1", "stations", station]:
            return register_station(station, body)
        case "PUT", ["", "v1", "stations", station, "boot-notification"]:
            return set_boot_notification(station, body)
        case "POST", ["", "v1", "stations", station, "commands", action]:
            return send_command(station, action, body)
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
