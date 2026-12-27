# Energy limit of the CSMS.
#
# The operator limits the energy of the transaction in the CSMS (use case
# E16). The CSMS gives the limit in the response to the first event of the
# transaction with an idToken (E16.FR.02). When the station reports that it
# uses the limit (E16.FR.03), the CSMS does not repeat it (E16.FR.08).
#
# The operator first reads which limits the station supports, because the
# CSMS sends no other limit (E16.FR.12).

Meta
    Name:        Energy limit of the CSMS
    Id:          transactionlimit_energy_csms
    Spec-Ref:    OCPP 2.1 Part 2 -E16 Transactions with fixed cost, energy, SoC or time
    Tags:        ocpp2.1, transaction, limit, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: CSMS limits the energy of a transaction
    When  the operator asks the CSMS to send GetVariables
          {"getVariableData": [{"component": {"name": "TxCtrlr"}, "variable": {"name":
          "SupportedLimits"}}]} to station "CP01"
    Then  the CSMS sends GetVariables {"getVariableData": [{"component": {"name": "TxCtrlr"},
          "variable": {"name": "SupportedLimits"}}]} to station "CP01" within 30 seconds [B06]

    When  station "CP01" answers GetVariables
          {"getVariableResult": [{"component": {"name": "TxCtrlr"}, "variable": {"name":
          "SupportedLimits"}, "attributeStatus": "Accepted", "attributeValue": "maxEnergy"}]}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Occupied", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends Authorize {"idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [C01.FR.07]

    When  the operator limits the transaction of station "CP01" to {"maxEnergy": 10000}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}, "evse": {"id": 1,
          "connectorId": 1}, "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}, "transactionLimit": {"maxEnergy": 10000,
          "maxCost": "<none>", "maxTime": "<none>", "maxSoC": "<none>"}} within 10 seconds [E01.FR.12,
          E16.FR.02, E16.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "LimitSet", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "transactionLimit":
          {"maxEnergy": 10000}}}
    Then  the CSMS answers {"transactionLimit": "<none>"} within 10 seconds [E16.FR.02]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "EnergyLimitReached", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "SuspendedEVSE"}}
    Then  the CSMS answers {"transactionLimit": "<none>"} within 10 seconds [E16.FR.02]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 4,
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
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVCommunicationLost", "seqNo": 5,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
