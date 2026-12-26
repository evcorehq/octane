# Reservation station accepted.
#
# The CSMS makes a reservation without an EVSE (use case H01). The station
# accepts and keeps one EVSE free.

Meta
    Name:        Reservation station accepted
    Id:          reservation_station_accepted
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

Scenario: CSMS reserves any EVSE
    When  the operator asks the CSMS to send ReserveNow
          {"id": 801, "expiryDateTime": "<now+300s>", "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}} to
          station "CP01"
    Then  the CSMS sends ReserveNow {"id": "<reservation>", "expiryDateTime": "<any>", "idToken":
          {"idToken": "04A1B2C3", "type": "ISO14443"}, "evseId": "<none>", "connectorType": "<none>"} to station
          "CP01" within 30 seconds [H01]

    When  station "CP01" answers ReserveNow {"status": "Accepted"}

    When  the operator asks the CSMS to send CancelReservation {"reservationId": 801} to station "CP01"
    Then  the CSMS sends CancelReservation
          {"reservationId": "<reservation>"} to station "CP01" within 30 seconds [H02]

    When  station "CP01" answers CancelReservation {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
