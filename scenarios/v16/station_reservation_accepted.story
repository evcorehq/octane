# Station reservation accepted.
#
# ReserveNow with connectorId 0 reserves no specific connector: the
# station keeps one connector free for the idTag as long as the
# reservation lasts (OCPP 1.6 sections 5.13 and 6.37). A station that
# supports this has ReserveConnectorZeroSupported set to true (section
# 9.3.1).
#
# OCTANE plays a station with one connector. To keep one connector free
# it has to hold that one, so it reports it as Reserved. A transaction on
# any connector ends such a reservation, and StartTransaction.req carries
# the reservationId (section 4.8).
#
# Teardown stops the transaction, because a CSMS may refuse a new
# transaction for an idTag that is still in one (section 7.2,
# ConcurrentTx).

Meta
    Name:        Station reservation accepted
    Id:          station_reservation_accepted
    Spec-Ref:    OCPP-J 1.6 -5.13 ReserveNow, -4.8 StartTransaction, -4.1 Authorize, -4.9 StatusNotification
    Tags:        reservation, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  connectorId, valid_idTag, reservationId, meterStart, meterStop
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: CSMS reserves any connector of the station; the driver charges
    Given the operator asks the CSMS to reserve connector 0 of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId 0 and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Accepted"

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Reserved"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends Authorize with idTag "{valid_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Accepted" within 30 seconds

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{valid_idTag}"
          and meterStart {meterStart} for the reservation
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Accepted" within 30 seconds
    And   the StartTransaction response assigns a positive transactionId

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Charging"
    Then  the CSMS acknowledges the status within 10 seconds

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
