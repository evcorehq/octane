# Reservation station full.
#
# The CSMS makes as many reservations without an EVSE as the station has
# EVSEs (use case H01). After the last one, the station reports every
# connector as Reserved (H01.FR.20).

Meta
    Name:        Reservation station full
    Id:          reservation_station_full
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -H01 Reservation
    Tags:        ocpp2.0.1, ocpp2.1, reservation, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Reservations take every EVSE
    When  the operator asks the CSMS to send ReserveNow
          {"id": 801, "expiryDateTime": "<now+300s>", "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}} to
          station "CP01"
    Then  the CSMS sends ReserveNow {"id": "<reservation>", "expiryDateTime": "<any>", "idToken":
          {"idToken": "04A1B2C3", "type": "ISO14443"}, "evseId": "<none>", "connectorType": "<none>"} to station
          "CP01" within 30 seconds [H01]

    When  station "CP01" answers ReserveNow {"status": "Accepted"}

    When  the operator asks the CSMS to send ReserveNow
          {"id": 802, "expiryDateTime": "<now+300s>", "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}} to
          station "CP01"
    Then  the CSMS sends ReserveNow {"id": "<second-reservation>", "expiryDateTime": "<any>",
          "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}, "evseId": "<none>", "connectorType": "<none>"}
          to station "CP01" within 30 seconds [H01]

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

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Reserved", "evseId": 2, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Reserved", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 2, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send CancelReservation {"reservationId": 801} to station "CP01"
    Then  the CSMS sends CancelReservation
          {"reservationId": "<reservation>"} to station "CP01" within 30 seconds [H02]

    When  station "CP01" answers CancelReservation {"status": "Accepted"}

    When  the operator asks the CSMS to send CancelReservation {"reservationId": 802} to station "CP01"
    Then  the CSMS sends CancelReservation
          {"reservationId": "<second-reservation>"} to station "CP01" within 30 seconds [H02]

    When  station "CP01" answers CancelReservation {"status": "Accepted"}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 3, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 2, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 4, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 2, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
