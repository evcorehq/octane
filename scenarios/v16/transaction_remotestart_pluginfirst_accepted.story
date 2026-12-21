# Remote start after the cable is plugged in, accepted.
#
# Validates that a CSMS can start a transaction remotely on a connector
# where the EV driver has already plugged in. The sequence under test:
#
#   1. The station reports the connector as Preparing (cable plugged in).
#   2. The CSMS sends RemoteStartTransaction.req (OCPP 1.6 section 5.11)
#      and the station accepts it.
#   3. The station authorizes the idTag of the request (section 4.1).
#   4. The station starts the transaction (section 4.8) and the CSMS
#      accepts it.
#   5. The station reports the connector as Charging (section 4.9).
#
# The station boot and connector availability are part of the story, so
# it runs on an empty CSMS. The idTag must be known to the CSMS as
# Accepted: the operator step provisions it.
#
# Teardown ends the transaction with StopTransaction (transactionId 0
# stands for the id the CSMS assigned, which OCTANE keeps from the
# StartTransaction response). A CSMS may answer a new StartTransaction
# for an idTag that is still in a transaction with ConcurrentTx (OCPP
# 1.6 section 7.2), so a story never leaves a transaction open.

Meta
    Name:        Transaction remote start after plug-in accepted
    Id:          transaction_remotestart_pluginfirst_accepted
    Spec-Ref:    OCPP-J 1.6 -5.11 RemoteStartTransaction, -4.1 Authorize, -4.8 StartTransaction, -4.9 StatusNotification
    Tags:        transaction, csms-initiated, charging, wire-only
    Stations:    1
    Timeout:     150s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop

Background
    Given the CSMS is reachable
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: Cable plugged in first, then the CSMS starts the transaction remotely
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

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    Then  the CSMS acknowledges the status within 10 seconds

    Given the operator asks the CSMS to send RemoteStartTransaction to station "CP01"
          with fields connectorId={connectorId},idTag="{valid_idTag}"
    When  the CSMS sends RemoteStartTransaction with connectorId {connectorId}
          and idTag "{valid_idTag}" to station "CP01" within 30 seconds
    Then  station "CP01" responds to RemoteStartTransaction with status "Accepted"

    When  station "CP01" sends Authorize with idTag "{valid_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Accepted" within 30 seconds

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{valid_idTag}" and meterStart {meterStart}
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Accepted" within 30 seconds
    And   the StartTransaction response assigns a positive transactionId

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Charging"
    Then  the CSMS acknowledges the status within 10 seconds

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
