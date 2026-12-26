# Transaction deauthorized timeout.
#
# The driver presents the id token, but does not connect the EV before
# EVConnectionTimeOut (E03.FR.05). The station ends the transaction with the
# reason Timeout.

Meta
    Name:        Transaction deauthorized timeout
    Id:          transaction_deauthorized_timeout
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -E03 Start Transaction - IdToken First
    Tags:        ocpp2.0.1, ocpp2.1, transaction, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Driver does not plug in, and the transaction ends
    When  station "CP01" sends Authorize {"idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [C01.FR.07]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>"}, "evse": {"id": 1, "connectorId": 1}, "idToken":
          {"idToken": "04A1B2C3", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVConnectTimeout", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Idle", "stoppedReason":
          "Timeout"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
