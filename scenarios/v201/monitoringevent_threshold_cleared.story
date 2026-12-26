# Monitoring event threshold cleared.
#
# The power of the station goes over the threshold of a monitor (use case
# N07). The station restarts, and the power is below the threshold again. So
# the station sends an event with cleared true (N07.FR.14).

Meta
    Name:        Monitoring event threshold cleared
    Id:          monitoringevent_threshold_cleared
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

Scenario: A value is back below its threshold after a restart
    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Alerting", "actualValue": "23000", "variableMonitoringId": 72, "eventNotificationType":
          "CustomMonitor", "component": {"name": "ChargingStation"}, "variable": {"name": "Power"}}]}
    Then  the CSMS answers within 10 seconds

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 3, "timestamp": "<now>", "trigger":
          "Alerting", "actualValue": "0", "cleared": true, "variableMonitoringId": 72, "eventNotificationType":
          "CustomMonitor", "component": {"name": "ChargingStation"}, "variable": {"name": "Power"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
