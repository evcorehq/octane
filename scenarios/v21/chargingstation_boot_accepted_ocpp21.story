# Charging station boot accepted OCPP 2.1.
#
# The station connects with OCPP 2.1, and the CSMS accepts its
# BootNotification. The station then reports its connector as Available.
#
# The stories for OCPP 2.1 alone start with these steps, so that they need no
# story of another folder. The boot itself is under test in
# chargingstation_boot_accepted, which is for OCPP 2.0.1 and 2.1.

Meta
    Name:        Charging station boot accepted OCPP 2.1
    Id:          chargingstation_boot_accepted_ocpp21
    Tags:        ocpp2.1, helper, boot, lifecycle, wire-only
    Stations:    1
    Timeout:     90s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"

Scenario: CSMS accepts a station that starts
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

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
