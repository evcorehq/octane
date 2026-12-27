# Connector reservation rejected.
#
# A station that is configured not to accept reservations answers
# ReserveNow with status "Rejected" (OCPP 1.6 section 5.13). The story
# checks that the CSMS sends a valid ReserveNow.req and takes that
# answer without a protocol error.

Meta
    Name:        Connector reservation rejected
    Id:          connector_reservation_rejected
    Spec-Ref:    OCPP-J 1.6 -5.13 ReserveNow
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

Scenario: CSMS handles a Rejected reservation response
    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Rejected"
    And   the CSMS accepts the response without error within 5 seconds

Teardown
    Disconnect station "CP01"
