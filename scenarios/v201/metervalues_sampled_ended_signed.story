# Meter values sampled ended signed.
#
# The transaction ends. Its last TransactionEvent holds the sampled meter
# values of the transaction, and the value of the end with the context
# Transaction.End (use case J02). Each value carries its signed form.

Meta
    Name:        Meter values sampled ended signed
    Id:          metervalues_sampled_ended_signed
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -J02 Sending transaction related Meter Values
    Tags:        ocpp2.0.1, ocpp2.1, metervalues, transaction, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: The last TransactionEvent holds the signed sampled meter values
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
          "EVDisconnected"}, "meterValue": [{"timestamp": "<now-20s>", "sampledValue": [{"value": 100,
          "context": "Sample.Periodic", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit":
          "Wh"}, "signedMeterValue": {"signedMeterData": "U0lHTkVEIE1FVEVSIERBVEE=", "signingMethod": "",
          "encodingMethod": "OCMF", "publicKey": ""}}]}, {"timestamp": "<now-10s>", "sampledValue": [{"value":
          200, "context": "Sample.Periodic", "measurand": "Energy.Active.Import.Register", "unitOfMeasure":
          {"unit": "Wh"}, "signedMeterValue": {"signedMeterData": "U0lHTkVEIE1FVEVSIERBVEE=", "signingMethod":
          "", "encodingMethod": "OCMF", "publicKey": ""}}]}, {"timestamp": "<now>", "sampledValue": [{"value":
          250, "context": "Transaction.End", "measurand": "Energy.Active.Import.Register", "unitOfMeasure":
          {"unit": "Wh"}, "signedMeterValue": {"signedMeterData": "U0lHTkVEIE1FVEVSIERBVEE=", "signingMethod":
          "", "encodingMethod": "OCMF", "publicKey": ""}}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
