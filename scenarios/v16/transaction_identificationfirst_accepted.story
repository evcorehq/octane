# Transaction start, identification-first variant, accepted.
#
# Validates the conformance of a CSMS to the identification-first
# start sequence defined in OCPP-J 1.6. The story starts from a fresh
# station connection, performs registration, reports the connector as
# Available, and then exercises the authorization-before-plug-in
# transaction path.
#
# The transaction portion under test is:
#
#   1. The station asks the CSMS to authorize the presented idTag.
#   2. The CSMS accepts the idTag.
#   3. The station reports the selected connector as Preparing.
#   4. The CSMS acknowledges the Preparing status update.
#   5. The station starts a transaction for the connector and idTag.
#   6. The CSMS accepts the transaction and assigns a transactionId.
#   7. The station reports the selected connector as Charging.
#   8. The CSMS acknowledges the Charging status update.
#
# The functional contract differs from plugin-first only in step
# ordering: Authorize precedes the Preparing status. The CSMS must
# accept either ordering as conformant, because the OCPP-J
# specification permits both modes. This test verifies the
# identification-first ordering specifically.
#
# Background note: the station boot and connector availability setup
# are part of this story so the scenario does not rely on helper-story
# state. The idTag acceptance policy still belongs to the CSMS under
# test; OCTANE records the required idTag status as an explicit
# precondition because OCPP 1.6 does not provide a CSMS-neutral way for
# the station side to provision authorization data.
#
# Teardown ends the transaction with StopTransaction (transactionId 0
# stands for the id the CSMS assigned, which OCTANE keeps from the
# StartTransaction response). A CSMS may answer a new StartTransaction
# for an idTag that is still in a transaction with ConcurrentTx (OCPP
# 1.6 section 7.2), so a story never leaves a transaction open.

Meta
    Name:        Transaction start identification-first accepted
    Id:          transaction_identificationfirst_accepted
    Spec-Ref:    OCPP-J 1.6 -4.9 StatusNotification, -4.1 Authorize, -4.8 StartTransaction
    Tags:        transaction, charging, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: Authorization precedes plug-in; transaction starts cleanly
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
    And   connector {connectorId} of station "CP01" is in state "Available"

    When  station "CP01" sends Authorize with idTag "{valid_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Accepted" within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{valid_idTag}" and meterStart {meterStart}
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Accepted" within 30 seconds
    And   the StartTransaction response assigns a positive transactionId

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Charging"
    Then  the CSMS acknowledges the status within 10 seconds

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
