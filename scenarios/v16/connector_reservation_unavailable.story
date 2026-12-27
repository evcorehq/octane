# Connector reservation unavailable.
#
# A station answers ReserveNow with status "Unavailable" when the
# connector is in the Unavailable state (OCPP 1.6 section 5.13). The
# CSMS itself takes the connector out of service first, with
# ChangeAvailability (section 5.2), and the station reports the new
# state (section 4.9). The story checks that the CSMS then takes the
# refused reservation without a protocol error.

Meta
    Name:        Connector reservation unavailable
    Id:          connector_reservation_unavailable
    Spec-Ref:    OCPP-J 1.6 -5.13 ReserveNow, -5.2 ChangeAvailability, -4.9 StatusNotification
    Tags:        ocpp1.6, reservation, availability, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId, valid_idTag, reservationId
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: CSMS asks to reserve a connector out of service; station answers Unavailable
    Given the operator asks the CSMS to send ChangeAvailability to station "CP01"
          with fields connectorId={connectorId},type="Inoperative"
    When  the CSMS sends ChangeAvailability with connectorId {connectorId}
          and type "Inoperative" to station "CP01" within 30 seconds
    Then  station "CP01" responds to ChangeAvailability with status "Accepted"

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Unavailable"
    Then  the CSMS acknowledges the status within 10 seconds

    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Unavailable"
    And   the CSMS accepts the response without error within 5 seconds

Teardown
    Disconnect station "CP01"
