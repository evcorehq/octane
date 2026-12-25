# Monitoring event periodic repeated.
#
# A periodic monitor reports the power of the station after each interval
# (use case N08). The CSMS answers each of the three events.

Meta
    Name:        Monitoring event periodic repeated
    Id:          monitoringevent_periodic_repeated
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N08 Periodic Event
    Tags:        ocpp2.0.1, ocpp2.1, monitoring, station-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: A periodic monitor reports a value again and again
    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Periodic", "actualValue": "11000", "variableMonitoringId": 74, "eventNotificationType":
          "CustomMonitor", "component": {"name": "ChargingStation"}, "variable": {"name": "Power"}}]}
    Then  the CSMS answers within 10 seconds

    When  wait 1 second

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Periodic", "actualValue": "10800", "variableMonitoringId": 74, "eventNotificationType":
          "CustomMonitor", "component": {"name": "ChargingStation"}, "variable": {"name": "Power"}}]}
    Then  the CSMS answers within 10 seconds

    When  wait 1 second

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 3, "timestamp": "<now>", "trigger":
          "Periodic", "actualValue": "10500", "variableMonitoringId": 74, "eventNotificationType":
          "CustomMonitor", "component": {"name": "ChargingStation"}, "variable": {"name": "Power"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
