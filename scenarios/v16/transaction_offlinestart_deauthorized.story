# Transaction started offline with an unknown idTag, deauthorized.
#
# A station that is offline may start a transaction for an idTag it
# cannot check (OCPP 1.6 section 3.5.4, Unknown Offline Authorization).
# Once back online, it sends the queued StartTransaction (section 3.7),
# and the CSMS gives the real idTag status in its answer (section 4.8).
# When that status is not Accepted and StopTransactionOnInvalidId is
# true (section 9.1.24), the station stops the transaction with reason
# DeAuthorized (section 7.36, Reason).
#
# The story registers the station, drops the connection and waits to
# stand for the offline period, reconnects, and then sends:
#
#   1. StartTransaction for an idTag the CSMS does not know; the CSMS
#      answers with idTagInfo.status Invalid and a transactionId.
#   2. StatusNotification Charging, queued from the offline period.
#   3. StopTransaction with reason DeAuthorized; the CSMS acknowledges.
#   4. StatusNotification Finishing for the connector.
#
# The idTag in parameter unknown_idTag must not be known to the CSMS
# under test.

Meta
    Name:        Transaction started offline with an unknown idTag deauthorized
    Id:          transaction_offlinestart_deauthorized
    Spec-Ref:    OCPP-J 1.6 -3.5.4 Unknown Offline Authorization, -3.7 Transaction-related messages, -4.8 StartTransaction, -4.10 StopTransaction
    Tags:        ocpp1.6, transaction, charging, offline, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  connectorId, unknown_idTag, meterStart, meterStop

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"

Scenario: CSMS answers Invalid to a queued StartTransaction; station stops it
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

    When  Disconnect station "CP01"
    And   wait 5 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{unknown_idTag}" and meterStart {meterStart}
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Invalid" within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Charging"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "DeAuthorized"
    Then  the CSMS accepts StopTransaction within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Finishing"
    Then  the CSMS acknowledges the status within 10 seconds

Teardown
    Disconnect station "CP01"
