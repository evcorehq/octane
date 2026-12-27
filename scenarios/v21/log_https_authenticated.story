# Log uploaded with HTTPS and authentication.
#
# The CSMS asks for the diagnostics log, with a location that has the user
# and the password for HTTP Basic authentication (use case N01). The HTTPS
# server refuses a file without them, and takes the file with them.

Meta
    Name:        Log uploaded with HTTPS and authentication
    Id:          log_https_authenticated
    Spec-Ref:    OCPP 2.1 Part 2 -N01 Retrieve Log Information
    Tags:        ocpp2.1, diagnostics, log, csms-initiated, https, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the run has the value "https-log-location"

Scenario: Station uploads a log over HTTPS with the user of the location
    When  the operator asks the CSMS to send GetLog
          {"logType": "DiagnosticsLog", "requestId": 2103, "log": {"remoteLocation": "<https-log-location>"}} to
          station "CP01"
    Then  the CSMS sends GetLog {"logType": "DiagnosticsLog", "requestId": "<log-request>", "log":
          {"remoteLocation": "<https-log-location>"}} to station "CP01" within 30 seconds [N01]

    When  station "CP01" answers GetLog {"status": "Accepted", "filename": "diagnostics.log"}

    When  station "CP01" uploads a file to "<https-log-location>" without credentials and gets HTTP status "401" [N01]
    Then  station "CP01" uploads a file to "<https-log-location>" and gets HTTP status "2xx" [N01]

    When  station "CP01" sends LogStatusNotification {"status": "Uploading", "requestId": "<log-request>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends LogStatusNotification {"status": "Uploaded", "requestId": "<log-request>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
