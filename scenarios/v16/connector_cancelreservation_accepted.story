# Connector cancel reservation accepted.
#
# A station returns "Accepted" to CancelReservation when it has a
# reservation with the reservationId of the request (OCPP 1.6 section
# 5.1). The sequence under test:
#
#   1. The CSMS reserves the connector, and the station accepts and
#      reports the connector as Reserved.
#   2. The CSMS sends CancelReservation with the reservationId of its
#      ReserveNow.req, and the station accepts.
#   3. The station reports the connector as Available (section 4.9) and
#      the CSMS acknowledges it.

Meta
    Name:        Connector cancel reservation accepted
    Id:          connector_cancelreservation_accepted
    Spec-Ref:    OCPP-J 1.6 -5.1 CancelReservation, -5.13 ReserveNow, -4.9 StatusNotification
    Tags:        ocpp1.6, reservation, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  connectorId, valid_idTag, reservationId
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: CSMS cancels a reservation; station accepts
    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Accepted"

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Reserved"
    Then  the CSMS acknowledges the status within 10 seconds

    Given the operator asks the CSMS to send CancelReservation for the reservation to station "CP01"
    When  the CSMS sends CancelReservation for the reservation to station "CP01" within 30 seconds
    Then  station "CP01" responds to CancelReservation with status "Accepted"

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds
    And   connector {connectorId} of station "CP01" is in state "Available"

Teardown
    Disconnect station "CP01"
