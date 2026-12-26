# Log diagnostics replaced.
#
# The CSMS asks for a log again while the station uploads the first one (use
# case N01). The station cancels the first upload, answers AcceptedCanceled,
# and uploads the log for the second request.

Meta
    Name:        Log diagnostics replaced
    Id:          log_diagnostics_replaced
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N01 Retrieve Log Information
    Tags:        ocpp2.0.1, ocpp2.1, log, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: A second request takes the place of the first
    When  the operator asks the CSMS to send GetLog
          {"requestId": 601, "logType": "DiagnosticsLog", "log": {"remoteLocation":
          "https://logs.example.com/upload"}} to station "CP01"
    Then  the CSMS sends GetLog {"requestId": "<log-request>", "logType": "DiagnosticsLog", "log":
          {"remoteLocation": "https://logs.example.com/upload"}} to station "CP01" within 30 seconds [N01]

    When  station "CP01" answers GetLog {"status": "Accepted", "filename": "octane.log"}

    When  station "CP01" sends LogStatusNotification {"status": "Uploading", "requestId": "<log-request>"}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send GetLog
          {"requestId": 602, "logType": "DiagnosticsLog", "log": {"remoteLocation":
          "https://logs.example.com/upload"}} to station "CP01"
    Then  the CSMS sends GetLog {"requestId": "<second-request>", "logType": "DiagnosticsLog", "log":
          {"remoteLocation": "https://logs.example.com/upload"}} to station "CP01" within 30 seconds [N01]

    When  station "CP01" answers GetLog {"status": "AcceptedCanceled", "filename": "octane.log"}

    When  station "CP01" sends LogStatusNotification
          {"status": "AcceptedCanceled", "requestId": "<log-request>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends LogStatusNotification {"status": "Uploading", "requestId": "<second-request>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends LogStatusNotification {"status": "Uploaded", "requestId": "<second-request>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
