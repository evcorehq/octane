# Cost limit of the CSMS.
#
# The operator limits the cost of the transaction in the CSMS (use case
# E16). The CSMS gives the limit in the response to the first event of the
# transaction with an idToken (E16.FR.02), and nothing else about limits. It
# calculates the cost, and sends it in each response and with CostUpdated
# (use case I02).
#
# The operator first reads which limits the station supports, because the
# CSMS sends no other limit (E16.FR.12).
#
# The id token is one that no other story uses. A CSMS can take the cost of
# other transactions of the token off the credit.

Meta
    Name:        Cost limit of the CSMS
    Id:          transactionlimit_cost_csms
    Spec-Ref:    OCPP 2.1 Part 2 -E16 Transactions with fixed cost, energy, SoC or time, -I02 Show EV Driver Running Total Cost During Charging
    Tags:        ocpp2.1, transaction, limit, cost, csms-initiated, wire-only
    Stations:    1
    Timeout:     270s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04E1E1E1" of type "ISO14443" with status "Accepted"

Scenario: CSMS calculates the cost and limits it
    When  the operator asks the CSMS to send GetVariables
          {"getVariableData": [{"component": {"name": "TxCtrlr"}, "variable": {"name":
          "SupportedLimits"}}]} to station "CP01"
    Then  the CSMS sends GetVariables {"getVariableData": [{"component": {"name": "TxCtrlr"},
          "variable": {"name": "SupportedLimits"}}]} to station "CP01" within 30 seconds [B06]

    When  station "CP01" answers GetVariables
          {"getVariableResult": [{"component": {"name": "TxCtrlr"}, "variable": {"name":
          "SupportedLimits"}, "attributeStatus": "Accepted", "attributeValue": "maxCost"}]}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Occupied", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends Authorize {"idToken": {"idToken": "04E1E1E1", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [C01.FR.07]

    When  the operator limits the transaction of station "CP01" to {"maxCost": 10}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}, "evse": {"id": 1,
          "connectorId": 1}, "idToken": {"idToken": "04E1E1E1", "type": "ISO14443"}, "meterValue":
          [{"timestamp": "<now>", "sampledValue": [{"value": 1000, "context": "Transaction.Begin", "measurand":
          "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}, "totalCost": "<any>", "transactionLimit":
          {"maxCost": 10, "maxEnergy": "<none>", "maxTime": "<none>", "maxSoC": "<none>"}} within 10 seconds
          [E01.FR.12, E16.FR.02, E16.FR.12, E16.FR.11]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "LimitSet", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "transactionLimit":
          {"maxCost": 10}}, "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 3000, "context":
          "Sample.Periodic", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers {"totalCost": "<any>", "transactionLimit": "<none>"} within 10 seconds [E16.FR.02, E16.FR.11]

    When  the operator asks the CSMS to send CostUpdated
          {"totalCost": 0.5, "transactionId": "<transaction>"} to station "CP01"
    Then  the CSMS sends CostUpdated {"totalCost": "<any>", "transactionId": "<transaction>"} to station
          "CP01" within 30 seconds [I02.FR.01]

    When  station "CP01" answers CostUpdated {}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04E1E1E1", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected"}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVCommunicationLost", "seqNo": 4,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
