# Charging station boot triggered.
#
# A station whose BootNotification got the answer Pending waits for the
# interval before it sends another one. The CSMS does not have to wait: it
# asks for the BootNotification with TriggerMessage (B02.FR.01, use case
# F06). The station sends it with the reason Triggered, and the CSMS
# accepts it.
#
# The CSMS may ask a pending station for a report too (B02.FR.01). This station
# answers that it cannot give one now.

Meta
    Name:        Charging station boot triggered
    Id:          chargingstation_boot_triggered
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B02 Cold Boot Charging Station Pending, -F06 Trigger Message
    Tags:        ocpp2.0.1, ocpp2.1, boot, trigger, wire-only
    Stations:    1
    Timeout:     120s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has set the BootNotification answer for station "CP01" to status "Pending" with interval 300
    And   station "CP01" is ready to answer GetBaseReport {"status": "Rejected"}

Scenario: CSMS asks for a BootNotification before the interval ends
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Pending"} within 30 seconds [B01.FR.02]

    Given the operator has set the BootNotification answer for station "CP01" to status "Accepted" with interval 60
    When  the operator asks the CSMS to send TriggerMessage {"requestedMessage": "BootNotification"} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "BootNotification"} to station "CP01" within 30 seconds
          [F06.FR.01]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}
    And   station "CP01" sends BootNotification
          {"reason": "Triggered", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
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
