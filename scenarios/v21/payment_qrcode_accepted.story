# Payment with a QR code.
#
# A driver scans the QR code of an EVSE and pays on the web page behind it
# (use case C25). The code has a one-time password, and a maximum energy.
# The CSMS starts the transaction with an idToken of type DirectPayment
# (C25.FR.23), and gives the limit to the station.
#
# The operator first reads which limits the station supports, because the
# CSMS sends no other limit (E16.FR.12).

Meta
    Name:        Payment with a QR code
    Id:          payment_qrcode_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -C25 Ad hoc payment via a QR code
    Tags:        ocpp2.1, payment, transaction, limit, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Driver pays on the page of a QR code, and the CSMS starts the transaction
    When  the operator asks the CSMS to send GetVariables
          {"getVariableData": [{"component": {"name": "TxCtrlr"}, "variable": {"name":
          "SupportedLimits"}}]} to station "CP01"
    Then  the CSMS sends GetVariables {"getVariableData": [{"component": {"name": "TxCtrlr"},
          "variable": {"name": "SupportedLimits"}}]} to station "CP01" within 30 seconds [B06]

    When  station "CP01" answers GetVariables
          {"getVariableResult": [{"component": {"name": "TxCtrlr"}, "variable": {"name":
          "SupportedLimits"}, "attributeStatus": "Accepted", "attributeValue": "maxEnergy"}]}

    When  a driver scans the QR code of station "CP01" with
          {"evseId": 1, "maxEnergy": 20000}

    When  the CSMS sends RequestStartTransaction
          {"evseId": 1, "remoteStartId": "<remote-start>", "idToken": {"idToken": "<payment>", "type":
          "DirectPayment"}} to station "CP01" within 30 seconds [C25.FR.23]
    Then  station "CP01" answers RequestStartTransaction {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "RemoteStart", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "remoteStartId":
          "<remote-start>"}, "evse": {"id": 1, "connectorId": 1}, "idToken": {"idToken": "<payment>", "type":
          "DirectPayment"}, "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 10000, "context":
          "Transaction.Begin", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit":
          "Wh"}}]}]}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}, "transactionLimit": {"maxEnergy": 20000,
          "maxCost": "<none>", "maxTime": "<none>", "maxSoC": "<none>"}} within 10 seconds [E01.FR.12,
          C25.FR.24, E16.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected", "stoppedReason":
          "Local"}, "idToken": {"idToken": "<payment>", "type": "DirectPayment"}, "meterValue": [{"timestamp":
          "<now>", "sampledValue": [{"value": 15000, "context": "Transaction.End", "measurand":
          "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers {"totalCost": "<any>"} within 10 seconds [I03.FR.02]

Teardown
    Disconnect station "CP01"
