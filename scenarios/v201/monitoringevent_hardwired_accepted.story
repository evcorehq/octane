# Monitoring event hard wired accepted.
#
# A monitor that is part of the firmware is triggered (use case N07). The
# station sends an event with the type HardWiredMonitor, and the CSMS
# answers (N07.FR.03).

Meta
    Name:        Monitoring event hard wired accepted
    Id:          monitoringevent_hardwired_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N07 Alert Event
    Tags:        ocpp2.0.1, ocpp2.1, monitoring, station-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: A monitor in the firmware reports an event
    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Alerting", "actualValue": "true", "variableMonitoringId": 73, "eventNotificationType":
          "HardWiredMonitor", "component": {"name": "ChargingStation"}, "variable": {"name": "Problem"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
