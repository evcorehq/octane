# Cost details reported.
#
# The CSMS sets a default tariff, so the station calculates the cost (use
# cases I07 and I12). During the transaction the station reports the running
# cost, with the charging periods and the tariff behind it.

Meta
    Name:        Cost details reported
    Id:          cost_details_reported
    Spec-Ref:    OCPP 2.1 Part 2 -I12 Local Cost Calculation - Cost Details of Transaction, -I07 Local Cost Calculation - Set Default Tariff
    Tags:        ocpp2.1, tariff, cost, transaction, wire-only
    Stations:    1
    Timeout:     300s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Station reports the running cost with its charging periods
    When  the operator asks the CSMS to send SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "all-2", "currency": "EUR", "validFrom": "<now>", "energy":
          {"prices": [{"priceKwh": 0.25}], "taxRates": [{"type": "VAT", "tax": 20}]}, "chargingTime": {"prices":
          [{"priceMinute": 0.05}], "taxRates": [{"type": "VAT", "tax": 20}]}, "idleTime": {"prices":
          [{"priceMinute": 0.1}], "taxRates": [{"type": "VAT", "tax": 20}]}, "fixedFee": {"prices":
          [{"priceFixed": 0.5}], "taxRates": [{"type": "VAT", "tax": 20}]}, "minCost": {"exclTax": 1.0,
          "inclTax": 1.2, "taxRates": [{"type": "VAT", "tax": 20}]}, "maxCost": {"exclTax": 50.0, "inclTax":
          60.0, "taxRates": [{"type": "VAT", "tax": 20}]}}} to station "CP01"
    Then  the CSMS sends SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "all-2", "currency": "EUR", "validFrom": "<any>", "energy":
          {"prices": [{"priceKwh": 0.25}], "taxRates": [{"type": "VAT", "tax": 20}]}, "chargingTime": {"prices":
          [{"priceMinute": 0.05}], "taxRates": [{"type": "VAT", "tax": 20}]}, "idleTime": {"prices":
          [{"priceMinute": 0.1}], "taxRates": [{"type": "VAT", "tax": 20}]}, "fixedFee": {"prices":
          [{"priceFixed": 0.5}], "taxRates": [{"type": "VAT", "tax": 20}]}, "minCost": {"exclTax": 1.0,
          "inclTax": 1.2, "taxRates": [{"type": "VAT", "tax": 20}]}, "maxCost": {"exclTax": 50.0, "inclTax":
          60.0, "taxRates": [{"type": "VAT", "tax": 20}]}}} to station "CP01" within 30 seconds [I07]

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
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "RunningCost", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}, "costDetails":
          {"totalCost": {"currency": "EUR", "typeOfCost": "NormalCost", "fixed": {"exclTax": 15, "inclTax":
          15.75, "taxRates": [{"type": "t5_0", "tax": 5.0}]}, "total": {"exclTax": 15, "inclTax": 15.75}},
          "totalUsage": {"energy": 12, "chargingTime": 15, "idleTime": 0}, "chargingPeriods": [{"tariffId":
          "all-2", "startPeriod": "<now>", "dimensions": [{"type": "ChargingTime", "volume": 15}, {"type":
          "Energy", "volume": 12}]}]}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 4,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 5,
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
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVCommunicationLost", "seqNo": 6,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send ClearTariffs {"tariffIds": ["all-2"]} to station "CP01"
    Then  the CSMS sends ClearTariffs {"tariffIds": ["all-2"]} to station "CP01" within 30 seconds [I10]

    When  station "CP01" answers ClearTariffs
          {"clearTariffsResult": [{"tariffId": "all-2", "status": "Accepted"}]}

Teardown
    Disconnect station "CP01"
