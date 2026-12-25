# Transaction start with a cached idTag, accepted.
#
# A station may let a driver start charging at once when the presented
# idTag is in its Authorization Cache with status Accepted (OCPP 1.6
# section 3.5.1). The station then sends no Authorize request: it goes
# straight from plug-in to StartTransaction. The CSMS still decides the
# idTag status in its StartTransaction answer (section 4.8).
#
# The story checks that the CSMS accepts a StartTransaction that no
# Authorize preceded, for an idTag it knows as Accepted:
#
#   1. The station reports the connector as Preparing (cable plugged in).
#   2. The station starts a transaction with the cached idTag.
#   3. The CSMS answers with idTagInfo.status Accepted and a
#      transactionId.
#   4. The station reports the connector as Charging.
#   5. The station stops the transaction, so the idTag is free again
#      for the next story.
#
# The Authorization Cache lives in the station, so the wire shows only
# the missing Authorize. OCTANE records the idTag status as an operator
# precondition, as the other transaction stories do.

Meta
    Name:        Transaction start with a cached idTag accepted
    Id:          transaction_cachedidtag_accepted
    Spec-Ref:    OCPP-J 1.6 -3.5.1 Authorization Cache, -4.9 StatusNotification, -4.8 StartTransaction
    Tags:        transaction, charging, cache, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: Station starts a transaction for a cached idTag without Authorize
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

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{valid_idTag}" and meterStart {meterStart}
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Accepted" within 30 seconds
    And   the StartTransaction response assigns a positive transactionId

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Charging"
    Then  the CSMS acknowledges the status within 10 seconds
    And   connector {connectorId} of station "CP01" is in state "Charging"

    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds

Teardown
    Disconnect station "CP01"
