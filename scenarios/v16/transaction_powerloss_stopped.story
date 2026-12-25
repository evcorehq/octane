# Transaction stopped by a power loss.
#
# When a station loses power during a transaction, it reboots and must
# deal with the transaction that was running. A station set up to stop
# such transactions sends, after the new BootNotification, the status
# of every connector and a StopTransaction with reason PowerLoss (OCPP
# 1.6 sections 4.2, 4.10 and 7.36, Reason). The connector that had the
# transaction reports Finishing; connector 0 reports Available. The
# StopTransaction is a transaction-related message (section 3.7), so
# the CSMS must process it like any other.
#
# The story runs a transaction to Charging, drops the connection to
# stand for the power loss, and then sends what the rebooted station
# sends:
#
#   1. BootNotification with reason PowerUp; the CSMS accepts it.
#   2. StatusNotification Available for connector 0.
#   3. StatusNotification Finishing for the connector of the transaction.
#   4. StopTransaction with reason PowerLoss; the CSMS acknowledges it.

Meta
    Name:        Transaction stopped by a power loss
    Id:          transaction_powerloss_stopped
    Spec-Ref:    OCPP-J 1.6 -4.2 BootNotification, -4.9 StatusNotification, -4.10 StopTransaction, -3.7 Transaction-related messages
    Tags:        transaction, charging, reboot, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: Station reboots after a power loss and stops the running transaction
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

    When  Disconnect station "CP01"
    And   wait 5 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds
    And   station "CP01" is in the registered state

    When  station "CP01" sends StatusNotification for connector 0 with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Finishing"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "PowerLoss"
    Then  the CSMS accepts StopTransaction within 30 seconds

Teardown
    Disconnect station "CP01"
