# Variables set multiple accepted.
#
# The CSMS sets variables of two components with one request (use case B05).
# The station answers with one result for each element of the request.

Meta
    Name:        Variables set multiple accepted
    Id:          variables_set_multiple_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B05 Set Variables
    Tags:        ocpp2.0.1, ocpp2.1, devicemodel, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets two variables of the station
    When  the operator asks the CSMS to send SetVariables
          {"setVariableData": [{"component": {"name": "OCPPCommCtrlr"}, "variable": {"name":
          "OfflineThreshold"}, "attributeValue": "123"}, {"component": {"name": "AuthCtrlr"}, "variable":
          {"name": "AuthorizeRemoteStart"}, "attributeValue": "false"}]} to station "CP01"
    Then  the CSMS sends SetVariables {"setVariableData": [{"component": {"name": "OCPPCommCtrlr"},
          "variable": {"name": "OfflineThreshold"}, "attributeType": "<none|Actual>", "attributeValue":
          "123"}, {"component": {"name": "AuthCtrlr"}, "variable": {"name": "AuthorizeRemoteStart"},
          "attributeType": "<none|Actual>", "attributeValue": "false"}]} to station "CP01" within 30 seconds
          [B05]

    When  station "CP01" answers SetVariables
          {"setVariableResult": [{"component": {"name": "OCPPCommCtrlr"}, "variable": {"name":
          "OfflineThreshold"}, "attributeStatus": "Accepted"}, {"component": {"name": "AuthCtrlr"}, "variable":
          {"name": "AuthorizeRemoteStart"}, "attributeStatus": "Accepted"}]}

Teardown
    Disconnect station "CP01"
