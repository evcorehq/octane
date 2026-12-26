# Base report configuration accepted.
#
# The CSMS asks for the report ConfigurationInventory (use case B07). The
# station accepts, and sends the report in NotifyReport messages with the
# requestId of the request. The field tbc says that another message follows.

Meta
    Name:        Base report configuration accepted
    Id:          basereport_configuration_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B07 Get Base Report
    Tags:        ocpp2.0.1, ocpp2.1, devicemodel, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   station "CP01" is ready to answer GetBaseReport {"status": "Rejected"}

Scenario: Station sends the ConfigurationInventory report in two messages
    When  the operator asks the CSMS to send GetBaseReport
          {"requestId": 71, "reportBase": "ConfigurationInventory"} to station "CP01"
    Then  the CSMS sends GetBaseReport {"requestId": "<report>", "reportBase":
          "ConfigurationInventory"} to station "CP01" within 30 seconds [B07]

    When  station "CP01" answers GetBaseReport {"status": "Accepted"}

    When  station "CP01" sends NotifyReport
          {"requestId": "<report>", "generatedAt": "<now>", "seqNo": 0, "tbc": true, "reportData":
          [{"component": {"name": "OCPPCommCtrlr"}, "variable": {"name": "OfflineThreshold"},
          "variableAttribute": [{"type": "Actual", "value": "60", "mutability": "ReadWrite"}],
          "variableCharacteristics": {"dataType": "integer", "supportsMonitoring": false}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyReport
          {"requestId": "<report>", "generatedAt": "<now>", "seqNo": 1, "tbc": false, "reportData":
          [{"component": {"name": "AuthCtrlr"}, "variable": {"name": "AuthorizeRemoteStart"},
          "variableAttribute": [{"type": "Actual", "value": "true", "mutability": "ReadWrite"}],
          "variableCharacteristics": {"dataType": "boolean", "supportsMonitoring": false}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
