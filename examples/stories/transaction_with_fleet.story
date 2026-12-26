# A transaction while 20 other stations charge.
#
# The fleet puts load on the CSMS. It never decides the result: the story
# passes or fails on the frames of station CP01 (ADR 0032).
#
# Start the fleet server first, then run the story:
#
#   vevse serve --backend docker &
#   octane run examples/stories/transaction_with_fleet.story \
#     --csms-endpoint ws://localhost:9210 \
#     --fleet-endpoint localhost:50051 \
#     --fleet-csms-endpoint ws://host.docker.internal:9210/

Meta
    Name:        Transaction accepted while a fleet charges
    Id:          transaction_with_fleet_accepted
    Spec-Ref:    OCPP-J 1.6 -4.8 StartTransaction, -4.10 StopTransaction
    Tags:        transaction, charging, fleet
    Stations:    1
    Timeout:     600s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"
    And   a fleet of 20 stations charges at the CSMS

Scenario: The CSMS answers the station as usual
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" starts a transaction on connector {connectorId} with idTag "{valid_idTag}" and meterStart {meterStart}
    Then  the CSMS responds to StartTransaction with idTagInfo.status "Accepted" within 30 seconds
    And   the StartTransaction response assigns a positive transactionId

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
