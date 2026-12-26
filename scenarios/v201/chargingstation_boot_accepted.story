# Charging station boot accepted.
#
# A station that starts sends BootNotification. The CSMS accepts it, and
# gives its time and the heartbeat interval (use case B01). The station
# then reports its connector, with StatusNotification and as the variable
# AvailabilityState in NotifyEvent, and sends a Heartbeat, which the CSMS
# answers with its time (use case G02).

Meta
    Name:        Charging station boot accepted
    Id:          chargingstation_boot_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B01 Cold Boot Charging Station, -G02 Heartbeat
    Tags:        ocpp2.0.1, ocpp2.1, boot, lifecycle, wire-only
    Stations:    1
    Timeout:     90s
    Depends:
      - id:    chargingstation_connection_established
        scope: per-station

Background
    Given the CSMS is reachable

Scenario: CSMS accepts a station that starts
    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 0, "timestamp": "<now>",
          "trigger": "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification",
          "component": {"name": "Connector", "evse": {"id": 1, "connectorId": 1}},
          "variable": {"name": "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends Heartbeat
    Then  the CSMS answers {"currentTime": "<any>"} within 10 seconds [G02.FR.03]

Teardown
    Disconnect station "CP01"
