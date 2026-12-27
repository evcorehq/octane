# Connector reservation faulted.
#
# Validates that a CSMS implementing OCPP-J 1.6 -5.13 ReserveNow
# correctly handles the case where a charging station rejects a
# reservation request by responding with status "Faulted". The CSMS
# must accept the response without raising an OCPP-level error;
# whether or not it surfaces the rejection to upstream operator
# tooling is out of OCTANE's wire-only scope.
#
# This is a CSMS-initiated, single-station scenario. The dependency
# chain ensures the connector under test is in the "Available" state
# (per OCPP-J 1.6 -4.9) before the reservation request is sent;
# without that prerequisite, the CSMS may legitimately respond
# differently and the test would fail for the wrong reason.

Meta
    Name:        Connector reservation faulted
    Id:          connector_reservation_faulted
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

Scenario: CSMS handles a Faulted reservation response
    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Faulted"
    And   the CSMS accepts the response without error within 5 seconds

Teardown
    Disconnect station "CP01"
