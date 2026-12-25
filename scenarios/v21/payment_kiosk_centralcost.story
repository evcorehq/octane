# Payment at a kiosk, cost of the CSMS.
#
# A driver pays at a payment terminal that is not part of a station, for an
# EVSE of the station (use case C24). The CSMS starts the transaction with
# an idToken of type DirectPayment (C24.FR.01), and gives the authorized
# amount as the maximum cost (C24.FR.02). The CSMS calculates the cost from
# the meter values, and settles that amount (C24.FR.10).

Meta
    Name:        Payment at a kiosk, cost of the CSMS
    Id:          payment_kiosk_centralcost
    Spec-Ref:    OCPP 2.1 Part 2 -C24 Ad hoc payment via stand-alone payment terminal
    Tags:        ocpp2.1, payment, transaction, limit, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Driver pays at a stand-alone terminal, and the CSMS starts the transaction
    When  a driver pays at the payment terminal for station "CP01" with
          {"evseId": 1, "cardLast4Digits": "1234", "limit": {"maxCost": 50}}

    When  the CSMS sends RequestStartTransaction
          {"evseId": 1, "remoteStartId": "<remote-start>", "idToken": {"idToken": "<payment>", "type":
          "DirectPayment", "additionalInfo": [{"additionalIdToken": "1234", "type": "CardLast4Digits"}]}} to
          station "CP01" within 30 seconds
    Then  station "CP01" answers RequestStartTransaction {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "RemoteStart", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "remoteStartId":
          "<remote-start>"}, "evse": {"id": 1, "connectorId": 1}, "idToken": {"idToken": "<payment>", "type":
          "DirectPayment", "additionalInfo": [{"additionalIdToken": "1234", "type": "CardLast4Digits"}]},
          "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 10000, "context":
          "Transaction.Begin", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit":
          "Wh"}}]}]}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}, "transactionLimit": {"maxCost":
          50}} within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "LimitSet", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "transactionLimit":
          {"maxCost": 50}}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected", "stoppedReason":
          "Local", "transactionLimit": {"maxCost": 50}}, "idToken": {"idToken": "<payment>", "type":
          "DirectPayment", "additionalInfo": [{"additionalIdToken": "1234", "type": "CardLast4Digits"}]},
          "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 15000, "context": "Transaction.End",
          "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers {"totalCost": "<any>"} within 10 seconds

Teardown
    Disconnect station "CP01"
