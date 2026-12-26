# Monitoring report criteria component accepted OCPP 2.1.
#
# The CSMS asks for the delta monitors of AvailabilityState of EVSE 1, and
# then for the threshold monitors of Power of the station (use case N02).
# The station has no result for the first request, and answers
# EmptyResultSet (N02.FR.10). For the second one it accepts and sends the
# monitors.

Meta
    Name:        Monitoring report criteria component accepted OCPP 2.1
    Id:          monitoringreport_criteriacomponent_accepted_ocpp21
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

Scenario: CSMS asks for the monitors of one kind and one variable
    When  the operator asks the CSMS to send GetMonitoringReport
          {"requestId": 911, "monitoringCriteria": ["DeltaMonitoring"], "componentVariable": [{"component":
          {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}}]} to station "CP01"
    Then  the CSMS sends GetMonitoringReport
          {"requestId": "<first-report>", "monitoringCriteria": ["DeltaMonitoring"], "componentVariable":
          [{"component": {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}}]} to
          station "CP01" within 30 seconds [N02]

    When  station "CP01" answers GetMonitoringReport {"status": "EmptyResultSet"}

    When  the operator asks the CSMS to send GetMonitoringReport
          {"requestId": 912, "monitoringCriteria": ["ThresholdMonitoring"], "componentVariable": [{"component":
          {"name": "ChargingStation"}, "variable": {"name": "Power"}}]} to station "CP01"
    Then  the CSMS sends GetMonitoringReport
          {"requestId": "<second-report>", "monitoringCriteria": ["ThresholdMonitoring"], "componentVariable":
          [{"component": {"name": "ChargingStation"}, "variable": {"name": "Power"}}]} to station "CP01" within
          30 seconds [N02]

    When  station "CP01" answers GetMonitoringReport {"status": "Accepted"}

    When  station "CP01" sends NotifyMonitoringReport
          {"requestId": "<second-report>", "seqNo": 0, "generatedAt": "<now>", "monitor": [{"component":
          {"name": "ChargingStation"}, "variable": {"name": "Power"}, "variableMonitoring": [{"id": 71,
          "transaction": false, "value": 22000, "type": "UpperThreshold", "severity": 8,
          "eventNotificationType": "CustomMonitor"}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
