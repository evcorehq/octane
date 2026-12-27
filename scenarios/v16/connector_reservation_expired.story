# Connector reservation expired.
#
# A reservation ends at its expiryDate. The station then makes the
# connector available again and tells the CSMS with a
# StatusNotification (OCPP 1.6 section 5.13).
#
# The story reserves the connector for 30 seconds and no driver comes:
#
#   1. The CSMS sends ReserveNow and the station accepts.
#   2. The station reports the connector as Reserved.
#   3. OCTANE waits until the expiryDate of the request. An expiryDate
#      more than a minute away fails the story: the operator asked for
#      30 seconds.
#   4. The station reports the connector as Available, and the CSMS
#      acknowledges it.

Meta
    Name:        Connector reservation expired
    Id:          connector_reservation_expired
    Spec-Ref:    OCPP-J 1.6 -5.13 ReserveNow, -4.9 StatusNotification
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

Scenario: Nobody uses the reservation; the station frees the connector at expiryDate
    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 30 seconds
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Accepted"

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Reserved"
    Then  the CSMS acknowledges the status within 10 seconds

    When  the reservation of station "CP01" expires within 60 seconds
    And   station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds
    And   connector {connectorId} of station "CP01" is in state "Available"

Teardown
    Disconnect station "CP01"
