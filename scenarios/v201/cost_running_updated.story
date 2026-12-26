# Cost running updated.
#
# During a transaction the station sends its meter values, and the CSMS
# sends the running cost of the transaction after each of them (use case
# I02). The station shows it to the driver.

Meta
    Name:        Cost running updated
    Id:          cost_running_updated
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -I02 Show EV Driver Running Total Cost During Charging
    Tags:        ocpp2.0.1, ocpp2.1, cost, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Station shows the cost while the vehicle charges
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
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "MeterValuePeriodic", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>"}, "meterValue": [{"timestamp": "<now>",
          "sampledValue": [{"value": 1500, "context": "Sample.Periodic", "measurand":
          "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send CostUpdated
          {"totalCost": 0.38, "transactionId": "<transaction>"} to station "CP01"
    Then  the CSMS sends CostUpdated {"totalCost": "<any>", "transactionId": "<transaction>"} to
          station "CP01" within 30 seconds [I02.FR.01]

    When  station "CP01" answers CostUpdated

    When  wait 1 second

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "MeterValuePeriodic", "seqNo": 4,
          "transactionInfo": {"transactionId": "<transaction>"}, "meterValue": [{"timestamp": "<now>",
          "sampledValue": [{"value": 3000, "context": "Sample.Periodic", "measurand":
          "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send CostUpdated
          {"totalCost": 0.75, "transactionId": "<transaction>"} to station "CP01"
    Then  the CSMS sends CostUpdated {"totalCost": "<any>", "transactionId": "<transaction>"} to
          station "CP01" within 30 seconds [I02.FR.01]

    When  station "CP01" answers CostUpdated

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 5,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 6,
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
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVCommunicationLost", "seqNo": 7,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
