# Charging station messages refused before acceptance.
#
# A station that the CSMS did not accept yet may send only
# BootNotification, unless the CSMS asks for another message. The CSMS
# answers every other message with the error SecurityError (B02.FR.09 for
# Pending, B03.FR.07 for Rejected). The station waits the interval of the
# CSMS between its two BootNotification messages (B02.FR.08).

Meta
    Name:        Charging station messages refused before acceptance
    Id:          chargingstation_boot_messages_refused
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B02 Cold Boot Charging Station Pending, -B03 Cold Boot Charging Station Rejected
    Tags:        ocpp2.0.1, ocpp2.1, boot, security, wire-only
    Stations:    1
    Timeout:     120s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has set the BootNotification answer for station "CP01" to status "Pending" with interval 5

Scenario: CSMS refuses the messages of a station that it did not accept
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Pending"} within 30 seconds [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers with error "SecurityError" within 10 seconds [B02.FR.09]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>",
          "trigger": "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification",
          "component": {"name": "Connector", "evse": {"id": 1, "connectorId": 1}},
          "variable": {"name": "AvailabilityState"}}]}
    Then  the CSMS answers with error "SecurityError" within 10 seconds [B02.FR.09]

    Given the operator has set the BootNotification answer for station "CP01" to status "Rejected" with interval 5
    And   wait 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Rejected"} within 30 seconds [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers with error "SecurityError" within 10 seconds [B03.FR.07]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>",
          "trigger": "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification",
          "component": {"name": "Connector", "evse": {"id": 1, "connectorId": 1}},
          "variable": {"name": "AvailabilityState"}}]}
    Then  the CSMS answers with error "SecurityError" within 10 seconds [B03.FR.07]

Teardown
    Given the operator has set the BootNotification answer for station "CP01" to status "Accepted" with interval 60
    Disconnect station "CP01"
