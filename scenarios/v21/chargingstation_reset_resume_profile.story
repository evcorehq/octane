# Reset with a transaction that resumes.
#
# The CSMS sets a charging profile for a running transaction, and resets the
# station with ImmediateAndResume (use case B12). The transaction goes on
# after the reset. The CSMS sends the charging profile again (use case E17).
#
# Before that, the station stays online for some seconds. A CSMS that keeps only
# the profiles that a station reports can then ask for them.

Meta
    Name:        Reset with a transaction that resumes
    Id:          chargingstation_reset_resume_profile
    Spec-Ref:    OCPP 2.1 Part 2 -B12 Reset - With Ongoing Transaction, -E17 Resuming transaction after forced reboot
    Tags:        ocpp2.1, reset, transaction, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     390s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: CSMS sends the charging profile again after a reset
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

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5301, "stackLevel": 0, "chargingProfilePurpose": "TxProfile",
          "chargingProfileKind": "Relative", "transactionId": "<transaction>", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 8.0}]}]}} to station
          "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5301, "stackLevel": 0, "chargingProfilePurpose": "TxProfile",
          "chargingProfileKind": "Relative", "transactionId": "<transaction>", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 8.0}]}]}} to station
          "CP01" within 30 seconds [K01.FR.03]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}
    And   station "CP01" stays online for 5 seconds

    When  the operator asks the CSMS to send Reset {"type": "ImmediateAndResume"} to station "CP01"
    Then  the CSMS sends Reset {"type": "ImmediateAndResume"} to station "CP01" within 30 seconds [B12]

    When  station "CP01" answers Reset {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ResetCommand", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>"}}
    Then  the CSMS answers within 10 seconds

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "RemoteReset", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<now>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends SecurityEventNotification {"type": "ResetOrReboot", "timestamp": "<now>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "TxResumed", "seqNo": 4,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}}
    Then  the CSMS answers within 10 seconds

    When  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": 5301, "stackLevel": 0,
          "chargingProfilePurpose": "TxProfile", "chargingProfileKind": "Relative", "transactionId":
          "<transaction>", "chargingSchedule": [{"id": 1, "chargingRateUnit": "A", "chargingSchedulePeriod":
          [{"startPeriod": 0, "limit": 8.0}]}]}} to station "CP01" within 30 seconds [E17.FR.15]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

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
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 3, "timestamp": "<now>", "trigger":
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
