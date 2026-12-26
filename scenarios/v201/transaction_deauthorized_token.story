# Transaction deauthorized token.
#
# The station starts a transaction with an id token that the CSMS does not
# know. The CSMS answers with the status Invalid or Unknown (E01.FR.12), and
# the station ends the transaction with the reason DeAuthorized.

Meta
    Name:        Transaction deauthorized token
    Id:          transaction_deauthorized_token
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -E01 Start Transaction options, -E05 Start Transaction - Id not Accepted
    Tags:        ocpp2.0.1, ocpp2.1, transaction, authorization, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS refuses the id token, and the transaction ends
    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>"}, "evse": {"id": 1, "connectorId": 1}, "idToken":
          {"idToken": "04FFFFFF", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "<Invalid|Unknown>"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "Deauthorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "stoppedReason": "DeAuthorized"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
