# Prepaid card with a balance.
#
# A driver presents a prepaid card with a balance (use case C17). The CSMS
# accepts it, with a cacheExpiryDateTime of now, so that the station does
# not keep the answer in its cache. It gives the balance as the maximum cost
# of the transaction (C17.FR.03). The story checks only that the time is there.
#
# The operator first reads which limits the station supports, because the
# CSMS sends no other limit (E16.FR.12).

Meta
    Name:        Prepaid card with a balance
    Id:          prepaid_balance_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -C17 Authorization with prepaid card
    Tags:        ocpp2.1, authorization, prepaid, limit, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04C0C0C0" of type "ISO14443" with status "Accepted"
          and account {"balance": 25}

Scenario: CSMS accepts a prepaid card and limits the cost to its balance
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

    When  station "CP01" sends Authorize {"idToken": {"idToken": "04C0C0C0", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted", "cacheExpiryDateTime": "<any>"}}
          within 10 seconds [C17.FR.01]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}, "evse": {"id": 1,
          "connectorId": 1}, "idToken": {"idToken": "04C0C0C0", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted", "cacheExpiryDateTime": "<any>"},
          "transactionLimit": {"maxCost": 25, "maxEnergy": "<none>", "maxTime": "<none>", "maxSoC": "<none>"}}
          within 10 seconds [E01.FR.12, C17.FR.03, E16.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04C0C0C0", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}, "transactionLimit": "<none>"} within 10
          seconds [E01.FR.12, C17.FR.03]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 2,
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
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVCommunicationLost", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
