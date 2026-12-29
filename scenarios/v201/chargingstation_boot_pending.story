# Charging station boot pending.
#
# A CSMS that is not ready for a station answers its BootNotification with
# Pending and an interval (use case B02). The station waits that interval,
# and sends BootNotification again. Now the CSMS accepts it, and the
# station reports its connector.

Meta
    Name:        Charging station boot pending
    Id:          chargingstation_boot_pending
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B02 Cold Boot Charging Station Pending
    Tags:        ocpp2.0.1, ocpp2.1, boot, lifecycle, wire-only
    Stations:    1
    Timeout:     120s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has set the BootNotification answer for station "CP01" to status "Pending" with interval 30

Scenario: CSMS accepts the station at its second BootNotification
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Pending", "interval": "<any>"} within 30 seconds [B01.FR.02]

    Given the operator has set the BootNotification answer for station "CP01" to status "Accepted" with interval 60
    And   wait 30 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<now>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>",
          "trigger": "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification",
          "component": {"name": "Connector", "evse": {"id": 1, "connectorId": 1}},
          "variable": {"name": "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Given the operator has set the BootNotification answer for station "CP01" to status "Accepted" with interval 60
    Disconnect station "CP01"
