# SPDX-License-Identifier: MIT
"""The API of My CSMS, the CSMS of the guide "Build an adapter".

It keeps the stations and the id tokens, and speaks no OCPP. check.sh runs the
example adapters against it.
"""

import json
import os
import sys
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import unquote

stations, tokens = {}, {}


class Handler(BaseHTTPRequestHandler):
    def answer(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        status, text = self.do(self.command, [unquote(part) for part in self.path.split("/")[1:]], body)
        content = json.dumps({"message": text}).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(content)))
        self.end_headers()
        self.wfile.write(content)

    def do(self, method, path, body):
        if self.headers["Authorization"] != f"Bearer {os.environ['CSMS_API_KEY']}":
            return 401, "wrong API key"
        match method, path:
            case "PUT", ["stations", station]:
                stations[station] = body
                return 200, "stored"
            case "PUT", ["tokens", token]:
                tokens[token] = body
                return 200, "stored"
            case _, ["stations", station, *_] if station not in stations:
                return 404, f"no station {station}"
            case "PUT", ["stations", station, "boot-notification"]:
                stations[station]["boot"] = body
                return 200, "stored"
            case "POST", ["stations", station, "commands", "TriggerMessage"]:
                time.sleep(4)  # The station answers late, as in a story.
                return 200, "answered"
            case "POST", ["stations", station, "commands", action]:
                return 409, f"{station} is not connected"
        return 405, "no such operation"

    do_PUT = do_POST = answer


ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), Handler).serve_forever()
