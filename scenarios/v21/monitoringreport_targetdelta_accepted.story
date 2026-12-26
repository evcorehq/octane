# Monitoring report of delta monitors.
#
# The CSMS asks for the monitors of a difference (use case N02, criterion
# DeltaMonitoring). The station reports a monitor on the difference with a
# target, as a value and as a percentage.

Meta
    Name:        Monitoring report of delta monitors
    Id:          monitoringreport_targetdelta_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -N02 Get Monitoring report
    Tags:        ocpp2.1, monitoring, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station reports its monitors with a target
    When  the operator asks the CSMS to send GetMonitoringReport
          {"requestId": 4101, "monitoringCriteria": ["DeltaMonitoring"]} to station "CP01"
    Then  the CSMS sends GetMonitoringReport
          {"requestId": "<report>", "monitoringCriteria": ["DeltaMonitoring"]} to station "CP01" within 30
          seconds [N02]

    When  station "CP01" answers GetMonitoringReport {"status": "Accepted"}

    When  station "CP01" sends NotifyMonitoringReport
          {"requestId": "<report>", "seqNo": 0, "tbc": false, "generatedAt": "<now>", "monitor": [{"component":
          {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name": "Power"}, "variableMonitoring": [{"id": 81,
          "transaction": false, "value": 5, "type": "TargetDeltaRelative", "severity": 8,
          "eventNotificationType": "CustomMonitor"}, {"id": 82, "transaction": false, "value": 5, "type":
          "TargetDelta", "severity": 8, "eventNotificationType": "CustomMonitor"}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
