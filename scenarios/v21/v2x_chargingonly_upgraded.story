# Bidirectional power transfer after charging only.
#
# A transaction starts with charging only (use case Q02). The charging
# profile has a limit, and no setpoint. Then the CSMS allows bidirectional
# power transfer for the transaction. The EV gives its needs again, and the
# CSMS sends a charging profile with an operation mode.

Meta
    Name:        Bidirectional power transfer after charging only
    Id:          v2x_chargingonly_upgraded
    Spec-Ref:    OCPP 2.1 Part 2 -Q02 Starting in operationMode ChargingOnly before enabling V2X
    Tags:        ocpp2.1, v2x, iso15118, smartcharging, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     390s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "DEEVCC00000001C" of type "eMAID" with status "Accepted"
          and account {"energyTransfer": ["AC_three_phase"]}
    And   the run has the value "contract-hash-data"

Scenario: Transaction starts with charging only and changes to V2X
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
          "allowedEnergyTransfer": ["AC_three_phase"]} within 30 seconds [C07.FR.14, Q01.FR.01]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected"}, "evse": {"id":
          1, "connectorId": 1}, "idToken": {"idToken": "DEEVCC00000001C", "type": "eMAID", "additionalInfo":
          [{"additionalIdToken": "0102030405060708", "type": "EVCCID"}]}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 2, "chargingNeeds": {"requestedEnergyTransfer": "AC_three_phase",
          "availableEnergyTransfer": ["AC_single_phase", "AC_two_phase", "AC_three_phase", "AC_BPT",
          "AC_BPT_DER", "AC_DER"], "controlMode": "ScheduledControl", "v2xChargingParameters":
          {"maxChargePower": 1234, "maxDischargePower": 1234}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [Q01.FR.07]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": "<profile>", "chargingProfilePurpose": "TxProfile",
          "transactionId": "<transaction>", "chargingSchedule": [{"id": "<any>", "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode": "<none|ChargingOnly>", "limit":
          "<any>", "dischargeLimit": "<none>", "dischargeLimit_L2": "<none>",
          "dischargeLimit_L3": "<none>", "setpoint": "<none>", "setpoint_L2": "<none>", "setpoint_L3": "<none>",
          "setpointReactive": "<none>", "setpointReactive_L2": "<none>", "setpointReactive_L3": "<none>"}]}]}}
          to station "CP01" within 60 seconds [Q02.FR.01, Q02.FR.02]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send NotifyAllowedEnergyTransfer
          {"transactionId": "<transaction>", "allowedEnergyTransfer": ["AC_three_phase", "AC_BPT"]} to station
          "CP01"
    Then  the CSMS sends NotifyAllowedEnergyTransfer
          {"transactionId": "<transaction>", "allowedEnergyTransfer": ["AC_three_phase", "AC_BPT"]} to station
          "CP01" within 30 seconds [Q02.FR.05]

    When  station "CP01" answers NotifyAllowedEnergyTransfer {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 2, "chargingNeeds": {"requestedEnergyTransfer": "AC_BPT",
          "availableEnergyTransfer": ["AC_single_phase", "AC_two_phase", "AC_three_phase", "AC_BPT",
          "AC_BPT_DER", "AC_DER"], "controlMode": "ScheduledControl", "v2xChargingParameters":
          {"maxChargePower": 1234, "maxDischargePower": 1234}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [Q01.FR.07]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": "<profile>", "chargingProfilePurpose": "TxProfile",
          "transactionId": "<transaction>", "chargingSchedule": [{"id": "<any>", "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode": "CentralSetpoint", "setpoint":
          "<any>"}]}]}} to station "CP01" within 60 seconds [K17.FR.07, Q03.FR.01, Q03.FR.02]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "OperationModeChanged", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "operationMode": "CentralSetpoint"}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "DEEVCC00000001C",
          "type": "eMAID"}}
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
