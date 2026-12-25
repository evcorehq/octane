# Transaction started and stopped offline, accepted.
#
# A whole transaction can happen while a station is offline: the driver
# starts it, stops it, and unplugs, all before the connection is back
# (OCPP 1.6 section 3.5). The station queues the StartTransaction and
# the StopTransaction, and sends them in order once online (section
# 3.7). The CSMS should process them like any other messages.
#
# The story registers the station, drops the connection and waits to
# stand for the offline period, reconnects, and then sends the queue:
#
#   1. StartTransaction for a valid idTag; the CSMS answers with
#      idTagInfo.status Accepted and a transactionId.
#   2. StopTransaction for that transaction with reason Local; the CSMS
#      acknowledges it.

Meta
    Name:        Transaction started and stopped offline accepted
    Id:          transaction_offline_accepted
    Spec-Ref:    OCPP-J 1.6 -3.5 Local Authorization & Offline Behavior, -3.7 Transaction-related messages, -4.8 StartTransaction, -4.10 StopTransaction
    Tags:        transaction, charging, offline, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: Station sends the Start and Stop of a transaction it queued offline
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

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{valid_idTag}" and meterStart {meterStart}
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Accepted" within 30 seconds
    And   the StartTransaction response assigns a positive transactionId

    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds

Teardown
    Disconnect station "CP01"
