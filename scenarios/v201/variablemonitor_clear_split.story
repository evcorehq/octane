# Variable monitor clear split.
#
# The CSMS reads how many ids one ClearVariableMonitoringRequest may have,
# and the station answers 1. Then the operator clears two monitors (use case
# N06). The CSMS never sends more ids than the station allows (N06.FR.04),
# so it sends two requests.

Meta
    Name:        Variable monitor clear split
    Id:          variablemonitor_clear_split
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N06 Clear / Remove Monitoring
    Tags:        ocpp2.0.1, ocpp2.1, monitoring, csms-initiated, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS clears more monitors than one request may have
    When  the operator asks the CSMS to send GetVariables
          {"getVariableData": [{"component": {"name": "MonitoringCtrlr"}, "variable": {"name":
          "ItemsPerMessage", "instance": "ClearVariableMonitoring"}}]} to station "CP01"
    Then  the CSMS sends GetVariables {"getVariableData": [{"component": {"name": "MonitoringCtrlr"},
          "variable": {"name": "ItemsPerMessage", "instance": "ClearVariableMonitoring"}}]} to station "CP01"
          within 30 seconds [B06]

    When  station "CP01" answers GetVariables
          {"getVariableResult": [{"component": {"name": "MonitoringCtrlr"}, "variable": {"name":
          "ItemsPerMessage", "instance": "ClearVariableMonitoring"}, "attributeStatus": "Accepted",
          "attributeValue": "1"}]}

    When  the operator asks the CSMS to send ClearVariableMonitoring {"id": [71, 72]} to station "CP01"
    Then  the CSMS sends ClearVariableMonitoring {"id": ["<first>", "<none>"]} to station "CP01" within 30
          seconds [N06.FR.04]

    When  station "CP01" answers ClearVariableMonitoring {"clearMonitoringResult": [{"id": "<first>", "status":
          "Accepted"}]}

    Then  the CSMS sends ClearVariableMonitoring {"id": ["<second!first>", "<none>"]} to station "CP01" within 30
          seconds [N06.FR.04]

    When  station "CP01" answers ClearVariableMonitoring {"clearMonitoringResult": [{"id": "<second>",
          "status": "Accepted"}]}

Teardown
    Disconnect station "CP01"
