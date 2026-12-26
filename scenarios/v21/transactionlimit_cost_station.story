# Cost limit of the station.
#
# The CSMS gives the station a default tariff, so the station calculates the
# cost (use cases I07 and I12). The driver sets a cost limit at the station
# (use case E16). The CSMS answers without a cost and without a limit,
# because the station has both.

Meta
    Name:        Cost limit of the station
    Id:          transactionlimit_cost_station
    Spec-Ref:    OCPP 2.1 Part 2 -E16 Transactions with fixed cost, energy, SoC or time, -I07 Local Cost Calculation - Set Default Tariff, -I12 Local Cost Calculation - Cost Details of Transaction
    Tags:        ocpp2.1, transaction, limit, tariff, wire-only
    Stations:    1
    Timeout:     270s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Station calculates the cost and ends the transaction at a cost limit
    When  the operator asks the CSMS to send SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "time-1", "currency": "EUR", "chargingTime": {"prices":
          [{"priceMinute": 1.0}]}}} to station "CP01"
    Then  the CSMS sends SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "time-1", "currency": "EUR", "chargingTime": {"prices":
          [{"priceMinute": 1.0}]}}} to station "CP01" within 30 seconds [I07]

    When  station "CP01" answers SetDefaultTariff {"status": "Accepted"}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Occupied", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "CablePluggedIn", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected"}, "evse": {"id":
          1, "connectorId": 1}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends Authorize {"idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [C01.FR.07]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "LimitSet", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "transactionLimit":
          {"maxCost": 2.0}}, "costDetails": {"totalCost": {"currency": "EUR", "typeOfCost": "NormalCost",
          "chargingTime": {"exclTax": 1.0, "inclTax": 1.0}, "total": {"exclTax": 1.0, "inclTax": 1.0}},
          "totalUsage": {"energy": 0, "chargingTime": 60, "idleTime": 0}}}
    Then  the CSMS answers {"totalCost": "<none>", "transactionLimit": "<none>"} within 10 seconds [E16.FR.08]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "RunningCost", "seqNo": 4,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}, "costDetails":
          {"totalCost": {"currency": "EUR", "typeOfCost": "NormalCost", "chargingTime": {"exclTax": 1.5,
          "inclTax": 1.5}, "total": {"exclTax": 1.5, "inclTax": 1.5}}, "totalUsage": {"energy": 0,
          "chargingTime": 90, "idleTime": 0}}}
    Then  the CSMS answers {"totalCost": "<none>", "transactionLimit": "<none>"} within 10 seconds [E16.FR.08]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "CostLimitReached", "seqNo": 5,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected", "stoppedReason":
          "LocalOutOfCredit"}, "costDetails": {"totalCost": {"currency": "EUR", "typeOfCost": "NormalCost",
          "chargingTime": {"exclTax": 2.0, "inclTax": 2.0}, "total": {"exclTax": 2.0, "inclTax": 2.0}},
          "totalUsage": {"energy": 0, "chargingTime": 120, "idleTime": 0}}}
    Then  the CSMS answers {"totalCost": "<none>", "transactionLimit": "<none>"} within 10 seconds [E16.FR.08]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send ClearTariffs to station "CP01"
    Then  the CSMS sends ClearTariffs to station "CP01" within 30 seconds [I10]

    When  station "CP01" answers ClearTariffs
          {"clearTariffsResult": [{"tariffId": "time-1", "status": "Accepted"}]}

Teardown
    Disconnect station "CP01"
