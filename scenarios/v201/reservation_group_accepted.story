# Reservation group accepted.
#
# The CSMS reserves an EVSE for an id token and its group (use case H03).
# Every id token of the group can use the reservation.

Meta
    Name:        Reservation group accepted
    Id:          reservation_group_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -H03 Use a reserved EVSE
    Tags:        ocpp2.0.1, ocpp2.1, reservation, csms-initiated, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "GROUP01" of type "Central" with status "Accepted"
    And   the operator has provisioned id token "04AAAA01" of type "ISO14443" in group "GROUP01" of type "Central" with status "Accepted"

Scenario: CSMS reserves an EVSE for a group
    When  the operator asks the CSMS to send ReserveNow
          {"id": 801, "expiryDateTime": "<now+300s>", "idToken": {"idToken": "04AAAA01", "type": "ISO14443"},
          "evseId": 1, "groupIdToken": {"idToken": "GROUP01", "type": "Central"}} to station "CP01"
    Then  the CSMS sends ReserveNow {"id": "<reservation>", "expiryDateTime": "<any>", "idToken":
          {"idToken": "04AAAA01", "type": "ISO14443"}, "evseId": 1, "groupIdToken": {"idToken": "GROUP01",
          "type": "Central"}, "connectorType": "<none>"} to station "CP01" within 30 seconds [H01]

    When  station "CP01" answers ReserveNow {"status": "Accepted"}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Reserved", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Reserved", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send CancelReservation {"reservationId": 801} to station "CP01"
    Then  the CSMS sends CancelReservation
          {"reservationId": "<reservation>"} to station "CP01" within 30 seconds [H02]

    When  station "CP01" answers CancelReservation {"status": "Accepted"}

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
