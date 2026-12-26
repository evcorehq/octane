# Remote start with a charging profile.
#
# The CSMS starts a transaction with a charging profile for it (use case
# K05). The profile has the purpose TxProfile, and no transactionId, because
# the transaction does not exist yet. The station accepts and starts the
# transaction.

Meta
    Name:        Remote start with a charging profile
    Id:          remotestart_chargingprofile_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K05 Remote Start Transaction with Charging Profile
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, transaction, remotestart, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: CSMS starts a transaction with a charging profile
    When  the operator asks the CSMS to send RequestStartTransaction
          {"remoteStartId": 5230, "evseId": 1, "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"},
          "chargingProfile": {"id": 5130, "stackLevel": 0, "chargingProfilePurpose": "TxProfile",
          "chargingProfileKind": "Relative", "chargingSchedule": [{"id": 1, "chargingRateUnit": "A",
          "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 10.0}]}]}} to station "CP01"
    Then  the CSMS sends RequestStartTransaction
          {"remoteStartId": "<remote-start>", "evseId": 1, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}, "chargingProfile": {"id": 5130, "stackLevel": 0, "chargingProfilePurpose": "TxProfile",
          "chargingProfileKind": "Relative", "chargingSchedule": [{"id": 1, "chargingRateUnit": "A",
          "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 10.0}]}], "transactionId": "<none>"}} to
          station "CP01" within 30 seconds [K05]

    When  station "CP01" answers RequestStartTransaction {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "RemoteStart", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging", "remoteStartId":
          "<remote-start>"}, "evse": {"id": 1, "connectorId": 1}, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected"}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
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
