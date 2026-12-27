# Payment at a kiosk, cost of the CSMS.
#
# A driver pays at a payment terminal that is not part of a station, for an
# EVSE of the station (use case C24). The CSMS starts the transaction with
# an idToken of type DirectPayment (C24.FR.01), and gives the authorized
# amount as the maximum cost (C24.FR.02). The CSMS calculates the cost from
# the meter values, and settles that amount (C24.FR.10).
#
# The operator first reads which limits the station supports, because the
# CSMS sends no other limit (E16.FR.12).

Meta
    Name:        Payment at a kiosk, cost of the CSMS
    Id:          payment_kiosk_centralcost
    Spec-Ref:    OCPP 2.1 Part 2 -C24 Ad hoc payment via stand-alone payment terminal
    Tags:        ocpp2.1, payment, transaction, limit, csms-initiated, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Driver pays at a stand-alone terminal, and the CSMS starts the transaction
    When  the operator asks the CSMS to send GetVariables
          {"getVariableData": [{"component": {"name": "TxCtrlr"}, "variable": {"name":
          "SupportedLimits"}}]} to station "CP01"
    Then  the CSMS sends GetVariables {"getVariableData": [{"component": {"name": "TxCtrlr"},
          "variable": {"name": "SupportedLimits"}}]} to station "CP01" within 30 seconds [B06]

    When  station "CP01" answers GetVariables
          {"getVariableResult": [{"component": {"name": "TxCtrlr"}, "variable": {"name":
          "SupportedLimits"}, "attributeStatus": "Accepted", "attributeValue": "maxCost"}]}

    When  a driver pays at the payment terminal for station "CP01" with
          {"evseId": 1, "cardLast4Digits": "1234", "limit": {"maxCost": 50}}

    When  the CSMS sends RequestStartTransaction
          {"evseId": 1, "remoteStartId": "<remote-start>", "idToken": {"idToken": "<payment>", "type":
          "DirectPayment", "additionalInfo": [{"additionalIdToken": "1234", "type": "CardLast4Digits"}]}} to
          station "CP01" within 30 seconds [C24.FR.01]
    Then  station "CP01" answers RequestStartTransaction {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "RemoteStart", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "remoteStartId":
          "<remote-start>"}, "evse": {"id": 1, "connectorId": 1}, "idToken": {"idToken": "<payment>", "type":
          "DirectPayment", "additionalInfo": [{"additionalIdToken": "1234", "type": "CardLast4Digits"}]},
          "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 10000, "context":
          "Transaction.Begin", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit":
          "Wh"}}]}]}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}, "transactionLimit": {"maxCost": 50,
          "maxEnergy": "<none>", "maxTime": "<none>", "maxSoC": "<none>"}} within 10 seconds [E01.FR.12,
          C24.FR.02, E16.FR.12]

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
    Then  the CSMS answers {"totalCost": "<any>"} within 10 seconds [I03.FR.02]

Teardown
    Disconnect station "CP01"
