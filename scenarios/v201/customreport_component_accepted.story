# Custom report component accepted.
#
# The CSMS asks for the variable AvailabilityState of EVSE 1, among the
# components with a problem and then among the available ones (use case
# B08). The station has no result for the first request, and says so. For
# the second one it accepts and sends the report.

Meta
    Name:        Custom report component accepted
    Id:          customreport_component_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B08 Get Custom Report
    Tags:        ocpp2.0.1, ocpp2.1, devicemodel, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for a component in one state
    When  the operator asks the CSMS to send GetReport
          {"requestId": 901, "componentCriteria": ["Problem"], "componentVariable": [{"component": {"name":
          "EVSE", "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}}]} to station "CP01"
    Then  the CSMS sends GetReport {"requestId": "<first-report>", "componentCriteria": ["Problem"],
          "componentVariable": [{"component": {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name":
          "AvailabilityState"}}]} to station "CP01" within 30 seconds [B08]

    When  station "CP01" answers GetReport {"status": "EmptyResultSet"}

    When  the operator asks the CSMS to send GetReport
          {"requestId": 902, "componentCriteria": ["Available"], "componentVariable": [{"component": {"name":
          "EVSE", "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}}]} to station "CP01"
    Then  the CSMS sends GetReport {"requestId": "<second-report>", "componentCriteria":
          ["Available"], "componentVariable": [{"component": {"name": "EVSE", "evse": {"id": 1}}, "variable":
          {"name": "AvailabilityState"}}]} to station "CP01" within 30 seconds [B08]

    When  station "CP01" answers GetReport {"status": "Accepted"}

    When  station "CP01" sends NotifyReport
          {"requestId": "<second-report>", "generatedAt": "<now>", "seqNo": 0, "reportData": [{"component":
          {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}, "variableAttribute":
          [{"type": "Actual", "value": "Available", "mutability": "ReadOnly"}], "variableCharacteristics":
          {"dataType": "OptionList", "valuesList": "Available,Occupied,Reserved,Unavailable,Faulted",
          "supportsMonitoring": true}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
