# Connector change availability operative.
#
# The connector is out of service. The CSMS sets it to Operative (G03). The
# station accepts, and reports Available for each connector that this
# changes.

Meta
    Name:        Connector change availability operative
    Id:          connector_changeavailability_operative
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -G03 Change Availability EVSE/Connector
    Tags:        ocpp2.0.1, ocpp2.1, availability, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS puts the connector back in service
    When  the operator asks the CSMS to send ChangeAvailability
          {"operationalStatus": "Inoperative", "evse": {"id": 1, "connectorId": 1}} to station "CP01"
    Then  the CSMS sends ChangeAvailability
          {"operationalStatus": "Inoperative", "evse": {"id": 1, "connectorId": 1}} to station "CP01" within 30
          seconds [G03]

    When  station "CP01" answers ChangeAvailability {"status": "Accepted"}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Unavailable", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Unavailable", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send ChangeAvailability
          {"operationalStatus": "Operative", "evse": {"id": 1, "connectorId": 1}} to station "CP01"
    Then  the CSMS sends ChangeAvailability
          {"operationalStatus": "Operative", "evse": {"id": 1, "connectorId": 1}} to station "CP01" within 30
          seconds [G03]

    When  station "CP01" answers ChangeAvailability {"status": "Accepted"}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
