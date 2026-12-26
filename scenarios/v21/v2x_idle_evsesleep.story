# Idle operation mode with a sleeping EVSE.
#
# An EV is ready for bidirectional power transfer. The CSMS sets a charging
# profile with the operation mode Idle for the transaction, first with
# evseSleep false, and then with evseSleep true to save energy (use case
# Q10). The station reports both.

Meta
    Name:        Idle operation mode with a sleeping EVSE
    Id:          v2x_idle_evsesleep
    Spec-Ref:    OCPP 2.1 Part 2 -Q10 Idle, minimizing energy consumption
    Tags:        ocpp2.1, v2x, iso15118, smartcharging, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     360s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "DEEVCC00000001C" of type "eMAID" with status "Accepted"
          and account {"energyTransfer": ["AC_three_phase", "AC_BPT"]}
    And   the run has the value "contract-hash-data"

Scenario: CSMS lets the EVSE sleep to save energy
    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Occupied", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends Authorize {"idToken": {"idToken": "DEEVCC00000001C", "type": "eMAID"},
          "iso15118CertificateHashData": "<contract-hash-data>"}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}, "certificateStatus": "Accepted",
          "allowedEnergyTransfer": ["AC_three_phase", "AC_BPT"]} within 30 seconds [C07.FR.14, Q01.FR.01]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected"}, "evse": {"id":
          1, "connectorId": 1}, "idToken": {"idToken": "DEEVCC00000001C", "type": "eMAID", "additionalInfo":
          [{"additionalIdToken": "0102030405060708", "type": "EVCCID"}]}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 2, "chargingNeeds": {"requestedEnergyTransfer": "AC_BPT",
          "availableEnergyTransfer": ["AC_single_phase", "AC_two_phase", "AC_three_phase", "AC_BPT",
          "AC_BPT_DER", "AC_DER"], "controlMode": "ScheduledControl", "v2xChargingParameters":
          {"maxChargePower": 1234, "maxDischargePower": 0}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [Q01.FR.07]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": "<profile>", "chargingProfilePurpose": "TxProfile",
          "transactionId": "<transaction>", "chargingSchedule": [{"id": "<any>", "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode": "CentralSetpoint", "setpoint":
          "<any>"}]}]}} to station "CP01" within 60 seconds [K18.FR.07, Q03.FR.01, Q03.FR.02]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 1000001, "stackLevel": 0, "chargingProfilePurpose":
          "TxProfile", "chargingProfileKind": "Absolute", "transactionId": "<transaction>", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "Idle", "evseSleep": false}], "startSchedule": "<now>", "duration": 3600}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 1000001, "stackLevel": 0, "chargingProfilePurpose":
          "TxProfile", "chargingProfileKind": "Absolute", "transactionId": "<transaction>", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "Idle", "evseSleep": false, "limit": "<none>", "limit_L2": "<none>", "limit_L3": "<none>",
          "dischargeLimit": "<none>", "dischargeLimit_L2": "<none>", "dischargeLimit_L3": "<none>", "setpoint":
          "<none>", "setpoint_L2": "<none>", "setpoint_L3": "<none>", "setpointReactive": "<none>",
          "setpointReactive_L2": "<none>", "setpointReactive_L3": "<none>"}], "startSchedule": "<any>",
          "duration": 3600}]}} to station "CP01" within 30 seconds [Q10.FR.01, K01.FR.03]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "OperationModeChanged", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "operationMode": "Idle"}, "evseSleep": false}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 1000001, "stackLevel": 0, "chargingProfilePurpose":
          "TxProfile", "chargingProfileKind": "Absolute", "transactionId": "<transaction>", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "Idle", "evseSleep": true}], "startSchedule": "<now>", "duration": 3600}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 1000001, "stackLevel": 0, "chargingProfilePurpose":
          "TxProfile", "chargingProfileKind": "Absolute", "transactionId": "<transaction>", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "Idle", "evseSleep": true, "limit": "<none>", "limit_L2": "<none>", "limit_L3": "<none>",
          "dischargeLimit": "<none>", "dischargeLimit_L2": "<none>", "dischargeLimit_L3": "<none>", "setpoint":
          "<none>", "setpoint_L2": "<none>", "setpoint_L3": "<none>", "setpointReactive": "<none>",
          "setpointReactive_L2": "<none>", "setpointReactive_L3": "<none>"}], "startSchedule": "<any>",
          "duration": 3600}]}} to station "CP01" within 30 seconds [Q10.FR.01, K01.FR.03]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "MeterValuePeriodic", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "operationMode": "Idle"}, "evseSleep": true}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "DEEVCC00000001C",
          "type": "eMAID"}}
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
