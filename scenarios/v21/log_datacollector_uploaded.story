# Log of the data collector uploaded.
#
# The CSMS asks for the log of the data collector (use case N01, logType
# DataCollectorLog). The station accepts, uploads the file, and reports its
# progress.

Meta
    Name:        Log of the data collector uploaded
    Id:          log_datacollector_uploaded
    Spec-Ref:    OCPP 2.1 Part 2 -N01 Retrieve Log Information
    Tags:        ocpp2.1, diagnostics, log, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station uploads the log of its data collector
    When  the operator asks the CSMS to send GetLog
          {"logType": "DataCollectorLog", "requestId": 2101, "log": {"remoteLocation":
          "ftp://files.example.com/logs/"}} to station "CP01"
    Then  the CSMS sends GetLog {"logType": "DataCollectorLog", "requestId": "<log-request>", "log":
          {"remoteLocation": "ftp://files.example.com/logs/"}} to station "CP01" within 30 seconds [N01]

    When  station "CP01" answers GetLog {"status": "Accepted", "filename": "collector.log"}

    When  station "CP01" sends LogStatusNotification {"status": "Uploading", "requestId": "<log-request>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends LogStatusNotification {"status": "Uploaded", "requestId": "<log-request>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
