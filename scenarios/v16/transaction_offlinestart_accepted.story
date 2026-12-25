# Transaction started offline, accepted.
#
# A station that has lost its connection to the CSMS may still let a
# driver start a transaction, for example with an idTag from its
# Authorization Cache or Local Authorization List (OCPP 1.6 section
# 3.5). While offline it must queue the transaction-related messages,
# and send them once the connection is back (section 3.7). The CSMS
# cannot tell a queued message from a new one, other than by its
# timestamp, and should process it like any other.
#
# The story registers the station, drops the connection and waits to
# stand for the offline period, reconnects, and then sends what the station
# queued:
#
#   1. StartTransaction for a valid idTag; the CSMS answers with
#      idTagInfo.status Accepted and a transactionId.
#   2. StatusNotification Charging for the connector.
#
# It then stops the transaction, so the idTag is free again for the
# next story.
#
# A reconnect is not a reboot, so the station sends no new
# BootNotification (section 4.2).

Meta
    Name:        Transaction started offline accepted
    Id:          transaction_offlinestart_accepted
    Spec-Ref:    OCPP-J 1.6 -3.5 Local Authorization & Offline Behavior, -3.7 Transaction-related messages, -4.8 StartTransaction
    Tags:        transaction, charging, offline, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: Station sends a StartTransaction it queued while offline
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

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Charging"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds

Teardown
    Disconnect station "CP01"
