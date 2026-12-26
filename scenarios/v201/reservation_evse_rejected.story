# Reservation EVSE rejected.
#
# The CSMS reserves an EVSE (use case H01). The station does not accept
# reservations, and answers Rejected (H01.FR.01).

Meta
    Name:        Reservation EVSE rejected
    Id:          reservation_evse_rejected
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

Scenario: Station does not accept reservations
    When  the operator asks the CSMS to send ReserveNow
          {"id": 801, "expiryDateTime": "<now+300s>", "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"},
          "evseId": 1} to station "CP01"
    Then  the CSMS sends ReserveNow {"id": "<reservation>", "expiryDateTime": "<any>", "idToken":
          {"idToken": "04A1B2C3", "type": "ISO14443"}, "evseId": 1, "connectorType": "<none>"} to station "CP01"
          within 30 seconds [H01]

    When  station "CP01" answers ReserveNow {"status": "Rejected"}

Teardown
    Disconnect station "CP01"
