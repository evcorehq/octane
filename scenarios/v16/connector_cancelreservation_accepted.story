# Connector cancel reservation accepted.
#
# Validates that a CSMS implementing OCPP 1.6 section 5.1 Cancel
# Reservation sends a well-formed CancelReservation.req CALL with the
# expected reservationId to the station, and accepts the station's
# CancelReservation.conf with status "Accepted".
#
# Per OCPP 1.6 section 5.1 the station returns "Accepted" only if it has
# a reservation matching the reservationId in the request; otherwise it
# returns "Rejected". OCTANE plays the station, so the "Accepted" answer
# states that station CP01 holds reservation {reservationId}. The CSMS
# cannot see station state, so this story checks only the CSMS side of
# the exchange: the CALL and how the CSMS takes the answer. The
# connector_reservation_faulted dependency is used for connection setup.

Meta
    Name:        Connector cancel reservation accepted
    Id:          connector_cancelreservation_accepted
    Spec-Ref:    OCPP-J 1.6 -5.1 CancelReservation
    Tags:        reservation, csms-initiated, wire-only
    Stations:    1
    Timeout:     30s
    Parameters:  connectorId, idTag, reservationId
    Depends:
      - id:    connector_reservation_faulted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS cancels a reservation; station accepts
    Given the operator asks the CSMS to send CancelReservation to station "CP01"
          with fields reservationId={reservationId}
    When  the CSMS sends CancelReservation with reservationId {reservationId}
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to CancelReservation with status "Accepted"

Teardown
    Disconnect station "CP01"
