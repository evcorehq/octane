# Remote start times out and the connector returns to Available.
#
# Validates that a CSMS handles a remote start that never becomes a
# transaction: the cable is not plugged in before the station's
# ConnectionTimeOut (OCPP 1.6 section 9.1.6) runs out. The sequence
# under test:
#
#   1. The CSMS sends RemoteStartTransaction.req (section 5.11) and the
#      station accepts it.
#   2. The station authorizes the idTag of the request (section 4.1).
#   3. The station reports the connector as Preparing (section 4.9).
#   4. ConnectionTimeOut passes with no cable: the station reports the
#      connector as Available again, and no transaction starts.
#
# OCTANE sends the frames the spec prescribes; the wait stands for the
# station's own timer. The station boot and connector availability are
# part of the story, so it runs on an empty CSMS. The idTag must be known
# to the CSMS as Accepted: the operator step provisions it.

Meta
    Name:        Transaction remote start connection timeout returns connector available
    Id:          transaction_remotestart_connection_timeout_available
    Spec-Ref:    OCPP-J 1.6 -5.11 RemoteStartTransaction, -4.1 Authorize, -4.9 StatusNotification
    Tags:        ocpp1.6, transaction, csms-initiated, timeout, wire-only
    Stations:    1
    Timeout:     600s
    Parameters:  connectorId, valid_idTag, connectionTimeOut

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: The CSMS starts a transaction remotely; no cable before the timeout
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds
    And   station "CP01" is in the registered state

    When  station "CP01" sends StatusNotification for connector 0 with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    Given the operator asks the CSMS to send RemoteStartTransaction to station "CP01"
          with fields connectorId={connectorId},idTag="{valid_idTag}"
    When  the CSMS sends RemoteStartTransaction with connectorId {connectorId}
          and idTag "{valid_idTag}" to station "CP01" within 30 seconds
    Then  station "CP01" responds to RemoteStartTransaction with status "Accepted"

    When  station "CP01" sends Authorize with idTag "{valid_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Accepted" within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    Then  the CSMS acknowledges the status within 10 seconds

    When  wait {connectionTimeOut}
    And   station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds
    And   connector {connectorId} of station "CP01" is in state "Available"

Teardown
    Disconnect station "CP01"
