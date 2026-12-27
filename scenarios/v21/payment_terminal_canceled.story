# Payment canceled after the start.
#
# A driver pays at the payment terminal of the station, and stops at once
# (use case C20). The transaction costs nothing. The station cancels the
# authorization of the payment and tells the CSMS (C20.FR.04, C20.FR.05).

Meta
    Name:        Payment canceled after the start
    Id:          payment_terminal_canceled
    Spec-Ref:    OCPP 2.1 Part 2 -C20 Cancellation after start of transaction
    Tags:        ocpp2.1, payment, transaction, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Driver stops before the EV charges, and the station cancels the payment
    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "transactionLimit":
          {"maxCost": 50.0}}, "evse": {"id": 1, "connectorId": 1}, "idToken": {"idToken": "PSP-2001", "type":
          "DirectPayment", "additionalInfo": [{"additionalIdToken": "1234", "type": "Last4Digits"}]}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected", "stoppedReason":
          "Local"}, "idToken": {"idToken": "PSP-2001", "type": "DirectPayment", "additionalInfo":
          [{"additionalIdToken": "1234", "type": "Last4Digits"}]}, "costDetails": {"totalCost": {"currency":
          "EUR", "typeOfCost": "NormalCost", "total": {"exclTax": 0, "inclTax": 0}}, "totalUsage": {"energy": 0,
          "chargingTime": 0, "idleTime": 0}}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifySettlement
          {"transactionId": "<transaction>", "pspRef": "PSP-2001", "status": "Canceled", "settlementAmount": 0,
          "settlementTime": "<now>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
