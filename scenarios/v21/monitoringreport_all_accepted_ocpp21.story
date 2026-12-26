# Monitoring report all accepted OCPP 2.1.
#
# The CSMS asks for the monitors without criteria and without variables (use
# case N02). The station accepts, and sends all of them in two messages. The
# field tbc says that another message follows.

Meta
    Name:        Monitoring report all accepted OCPP 2.1
    Id:          monitoringreport_all_accepted_ocpp21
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

Scenario: CSMS asks for every monitor
    When  the operator asks the CSMS to send GetMonitoringReport {"requestId": 913} to station "CP01"
    Then  the CSMS sends GetMonitoringReport
          {"requestId": "<monitoring-report>", "monitoringCriteria": "<none>", "componentVariable": "<none>"} to
          station "CP01" within 30 seconds [N02]

    When  station "CP01" answers GetMonitoringReport {"status": "Accepted"}

    When  station "CP01" sends NotifyMonitoringReport
          {"requestId": "<monitoring-report>", "seqNo": 0, "generatedAt": "<now>", "tbc": true, "monitor":
          [{"component": {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"},
          "variableMonitoring": [{"id": 71, "transaction": false, "value": 1, "type": "Delta", "severity": 8,
          "eventNotificationType": "CustomMonitor"}]}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyMonitoringReport
          {"requestId": "<monitoring-report>", "seqNo": 1, "generatedAt": "<now>", "tbc": false, "monitor":
          [{"component": {"name": "ChargingStation"}, "variable": {"name": "Power"}, "variableMonitoring":
          [{"id": 72, "transaction": false, "value": 22000, "type": "UpperThreshold", "severity": 8,
          "eventNotificationType": "CustomMonitor"}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
