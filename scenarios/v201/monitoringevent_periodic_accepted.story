# Monitoring event periodic accepted.
#
# The interval of a periodic monitor has passed (use case N08). The station
# sends an event with the trigger Periodic, and the CSMS answers
# (N08.FR.02).

Meta
    Name:        Monitoring event periodic accepted
    Id:          monitoringevent_periodic_accepted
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

Scenario: A periodic monitor reports a value
    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Periodic", "actualValue": "11000", "variableMonitoringId": 74, "eventNotificationType":
          "CustomMonitor", "component": {"name": "ChargingStation"}, "variable": {"name": "Power"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
