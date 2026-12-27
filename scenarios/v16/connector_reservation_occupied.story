# Connector reservation occupied.
#
# A station answers ReserveNow with status "Occupied" when the
# connector is in use (OCPP 1.6 section 5.13). Here a driver plugs in a
# cable first, so the station reports the connector as Preparing
# (section 4.9) before the CSMS asks for the reservation. The story
# checks that the CSMS takes the refusal without a protocol error.

Meta
    Name:        Connector reservation occupied
    Id:          connector_reservation_occupied
    Spec-Ref:    OCPP-J 1.6 -5.13 ReserveNow, -4.9 StatusNotification
    Tags:        ocpp1.6, reservation, csms-initiated, wire-only
    Stations:    1
    Timeout:     90s
    Parameters:  connectorId, valid_idTag, reservationId
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: CSMS asks to reserve a connector in use; station answers Occupied
    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    Then  the CSMS acknowledges the status within 10 seconds

    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Occupied"
    And   the CSMS accepts the response without error within 5 seconds

Teardown
    Disconnect station "CP01"
