# Variables get multiple accepted.
#
# The CSMS reads variables of two components with one request (use case
# B06). The station answers with one result for each element of the request.

Meta
    Name:        Variables get multiple accepted
    Id:          variables_get_multiple_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B06 Get Variables
    Tags:        ocpp2.0.1, ocpp2.1, devicemodel, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS reads two variables of the station
    When  the operator asks the CSMS to send GetVariables
          {"getVariableData": [{"component": {"name": "OCPPCommCtrlr"}, "variable": {"name":
          "OfflineThreshold"}}, {"component": {"name": "AuthCtrlr"}, "variable": {"name":
          "AuthorizeRemoteStart"}}]} to station "CP01"
    Then  the CSMS sends GetVariables {"getVariableData": [{"component": {"name": "OCPPCommCtrlr"},
          "variable": {"name": "OfflineThreshold"}}, {"component": {"name": "AuthCtrlr"}, "variable": {"name":
          "AuthorizeRemoteStart"}}]} to station "CP01" within 30 seconds [B06]

    When  station "CP01" answers GetVariables
          {"getVariableResult": [{"component": {"name": "OCPPCommCtrlr"}, "variable": {"name":
          "OfflineThreshold"}, "attributeStatus": "Accepted", "attributeValue": "60"}, {"component": {"name":
          "AuthCtrlr"}, "variable": {"name": "AuthorizeRemoteStart"}, "attributeStatus": "Accepted",
          "attributeValue": "true"}]}

Teardown
    Disconnect station "CP01"
