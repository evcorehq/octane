# Receipt of the CSMS.
#
# A driver pays at the payment terminal of the station (use case C21). The
# station settles the payment and tells the CSMS. The CSMS answers with the
# address of the receipt (C21.FR.03), and a driver can open it.

Meta
    Name:        Receipt of the CSMS
    Id:          payment_receipt_bycsms
    Spec-Ref:    OCPP 2.1 Part 2 -C21 Settlement at end of transaction
    Tags:        ocpp2.1, payment, transaction, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station settles the payment and the CSMS gives the receipt
    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "transactionLimit":
          {"maxCost": 50.0}}, "evse": {"id": 1, "connectorId": 1}, "idToken": {"idToken": "PSP-2003", "type":
          "DirectPayment", "additionalInfo": [{"additionalIdToken": "1234", "type": "CardLast4Digits"}]}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected", "stoppedReason":
          "Local"}, "idToken": {"idToken": "PSP-2003", "type": "DirectPayment", "additionalInfo":
          [{"additionalIdToken": "1234", "type": "CardLast4Digits"}]}, "costDetails": {"totalCost": {"currency":
          "EUR", "typeOfCost": "NormalCost", "fixed": {"exclTax": 15.0, "inclTax": 18.15, "taxRates": [{"type":
          "MyTax", "tax": 21}]}, "total": {"exclTax": 15.0, "inclTax": 18.15}}, "totalUsage": {"energy": 123,
          "chargingTime": 5, "idleTime": 0}}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifySettlement
          {"transactionId": "<transaction>", "pspRef": "PSP-2003", "status": "Settled", "settlementAmount":
          18.15, "settlementTime": "<now>"}
    Then  the CSMS answers {"receiptUrl": "<receipt>"} within 10 seconds [C21.FR.03]

    When  a driver of station "CP01" opens "<receipt>" and gets HTTP status "2xx" [C21.FR.03]

Teardown
    Disconnect station "CP01"
