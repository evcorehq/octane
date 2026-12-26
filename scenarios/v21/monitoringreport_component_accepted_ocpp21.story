# Monitoring report component accepted OCPP 2.1.
#
# The CSMS asks for the monitors of the variable Power of the station, and
# then for those of AvailabilityState of EVSE 1 (use case N02). The station
# has no result for the first request, and answers EmptyResultSet
# (N02.FR.10). For the second one it accepts and sends the monitors.

Meta
    Name:        Monitoring report component accepted OCPP 2.1
    Id:          monitoringreport_component_accepted_ocpp21
    Spec-Ref:    OCPP 2.1 Part 2 -N02 Get Monitoring report
    Tags:        ocpp2.1, monitoring, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for the monitors of one variable
    When  the operator asks the CSMS to send GetMonitoringReport
          {"requestId": 911, "componentVariable": [{"component": {"name": "ChargingStation"}, "variable":
          {"name": "Power"}}]} to station "CP01"
    Then  the CSMS sends GetMonitoringReport
          {"requestId": "<first-report>", "componentVariable": [{"component": {"name": "ChargingStation"},
          "variable": {"name": "Power"}}], "monitoringCriteria": "<none>"} to station "CP01" within 30 seconds [N02]

    When  station "CP01" answers GetMonitoringReport {"status": "EmptyResultSet"}

    When  the operator asks the CSMS to send GetMonitoringReport
          {"requestId": 912, "componentVariable": [{"component": {"name": "EVSE", "evse": {"id": 1}},
          "variable": {"name": "AvailabilityState"}}]} to station "CP01"
    Then  the CSMS sends GetMonitoringReport
          {"requestId": "<second-report>", "componentVariable": [{"component": {"name": "EVSE", "evse": {"id":
          1}}, "variable": {"name": "AvailabilityState"}}], "monitoringCriteria": "<none>"} to station "CP01"
          within 30 seconds [N02]

    When  station "CP01" answers GetMonitoringReport {"status": "Accepted"}

    When  station "CP01" sends NotifyMonitoringReport
          {"requestId": "<second-report>", "seqNo": 0, "generatedAt": "<now>", "monitor": [{"component":
          {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}, "variableMonitoring":
          [{"id": 71, "transaction": false, "value": 1, "type": "Delta", "severity": 8, "eventNotificationType":
          "CustomMonitor"}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
