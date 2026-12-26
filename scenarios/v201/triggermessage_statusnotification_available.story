# Trigger message status notification available.
#
# The CSMS triggers a StatusNotificationRequest for one connector, which
# F06.FR.13 asks for. The connector is Available, and the station says so.

Meta
    Name:        Trigger message status notification available
    Id:          triggermessage_statusnotification_available
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -F06 Trigger Message
    Tags:        ocpp2.0.1, ocpp2.1, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for the status of an available connector
    When  the operator asks the CSMS to send TriggerMessage
          {"requestedMessage": "StatusNotification", "evse": {"id": 1, "connectorId": 1}} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "StatusNotification",
          "evse": {"id": 1, "connectorId": 1}} to station "CP01" within 30 seconds [F06.FR.13]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
