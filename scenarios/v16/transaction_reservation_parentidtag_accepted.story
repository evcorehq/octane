# Transaction by a member of the reserved group accepted.
#
# A reservation can name a parentIdTag, so that every idTag of a group
# can use it (OCPP 1.6 sections 3.11 and 5.13). Here the CSMS reserves
# the connector for one idTag and its parentIdTag, and a driver with
# another idTag of the group charges.
#
# A station may look up the parent of an idTag in its Local
# Authorization List or Authorization Cache (section 5.13). OCTANE plays
# a station that knows the driver belongs to the group, so the story
# does not check parentIdTag in Authorize.conf, which is optional there.
# It checks that the CSMS sends the parentIdTag in ReserveNow.req and
# accepts a transaction that carries the reservationId with the other
# idTag.
#
# Teardown stops the transaction, because a CSMS may refuse a new
# transaction for an idTag that is still in one (section 7.2,
# ConcurrentTx).

Meta
    Name:        Transaction by a member of the reserved group accepted
    Id:          transaction_reservation_parentidtag_accepted
    Spec-Ref:    OCPP-J 1.6 -5.13 ReserveNow, -4.8 StartTransaction, -4.1 Authorize, -4.9 StatusNotification
    Tags:        ocpp1.6, reservation, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  connectorId, valid_idTag, member_idTag, parent_idTag, reservationId, meterStart, meterStop
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "{valid_idTag}" with parentIdTag "{parent_idTag}" and status "Accepted"
    And   the operator has provisioned id token "{member_idTag}" with parentIdTag "{parent_idTag}" and status "Accepted"

Scenario: Another member of the group charges on the reserved connector
    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          and parentIdTag "{parent_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          and parentIdTag "{parent_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Accepted"

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Reserved"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends Authorize with idTag "{member_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Accepted" within 30 seconds

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{member_idTag}"
          and meterStart {meterStart} for the reservation
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Accepted" within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Charging"
    Then  the CSMS acknowledges the status within 10 seconds

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
