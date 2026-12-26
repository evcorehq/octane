# New departure time in the dynamic control mode.
#
# An EV charges in the dynamic control mode of ISO 15118-20 (use case K19).
# It changes its departure time, and then the energy that it needs. The CSMS
# sends a charging profile each time.

Meta
    Name:        New departure time in the dynamic control mode
    Id:          evneeds_dynamiccontrol_adjusted
    Spec-Ref:    OCPP 2.1 Part 2 -K19 ISO 15118-20 Dynamic Control Mode
    Tags:        ocpp2.1, smartcharging, iso15118, transaction, v2x, dynamic, wire-only
    Stations:    1
    Timeout:     540s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04B1D1B1" of type "ISO14443" with status "Accepted"
          and account {"energyTransfer": ["AC_single_phase", "AC_three_phase", "AC_BPT"]}

Scenario: EV changes its departure time and its energy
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

    When  station "CP01" sends Authorize {"idToken": {"idToken": "04B1D1B1", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [C01.FR.07]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04B1D1B1", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 2, "chargingNeeds": {"requestedEnergyTransfer": "AC_single_phase",
          "availableEnergyTransfer": ["AC_single_phase", "AC_three_phase", "AC_BPT"], "controlMode":
          "ScheduledControl", "v2xChargingParameters": {"maxChargePower": 10000, "maxDischargePower": 10000}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [K18.FR.03, K18.FR.05]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"chargingProfilePurpose": "TxProfile", "transactionId":
          "<transaction>", "chargingSchedule": ["<schedule>"]}} to station "CP01" within 60 seconds
          [K18.FR.07]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingSchedule
          {"timeBase": "<now>", "evseId": 1, "chargingSchedule": "<schedule>"}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [K18.FR.11]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 3, "chargingNeeds": {"requestedEnergyTransfer": "AC_BPT",
          "availableEnergyTransfer": ["AC_single_phase", "AC_three_phase", "AC_BPT"], "controlMode":
          "DynamicControl", "departureTime": "<now+2h>", "v2xChargingParameters": {"maxChargePower": 5000,
          "maxDischargePower": 5000, "evTargetEnergyRequest": 1000}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [K17.FR.03, K17.FR.05]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"chargingProfilePurpose": "TxProfile", "transactionId":
          "<transaction>", "chargingProfileKind": "Dynamic", "chargingSchedule": [{"id": "<any>",
          "chargingRateUnit": "<any>", "chargingSchedulePeriod": [{"startPeriod": 0, "setpoint": "<any>"}]}]}}
          to station "CP01" within 60 seconds [K17.FR.19]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingSchedule
          {"timeBase": "<now>", "evseId": 1, "chargingSchedule": {"id": 1, "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "setpoint": 5000.0, "operationMode": "CentralSetpoint",
          "limit": 5000.0}]}}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [K19]

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 3, "chargingNeeds": {"requestedEnergyTransfer": "AC_BPT",
          "availableEnergyTransfer": ["AC_single_phase", "AC_three_phase", "AC_BPT"], "controlMode":
          "DynamicControl", "departureTime": "<now+3h>", "v2xChargingParameters": {"maxChargePower": 5000,
          "maxDischargePower": 5000, "evTargetEnergyRequest": 1000}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [K17.FR.03, K17.FR.05]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"chargingProfilePurpose": "TxProfile", "transactionId":
          "<transaction>", "chargingProfileKind": "Dynamic", "chargingSchedule": [{"id": "<any>",
          "chargingRateUnit": "<any>", "chargingSchedulePeriod": [{"startPeriod": 0, "setpoint": "<any>"}]}]}}
          to station "CP01" within 60 seconds [K17.FR.19, K20.FR.03]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingSchedule
          {"timeBase": "<now>", "evseId": 1, "chargingSchedule": {"id": 1, "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "setpoint": 5000.0, "operationMode": "CentralSetpoint",
          "limit": 5000.0}]}}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [K19]

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 3, "chargingNeeds": {"requestedEnergyTransfer": "AC_BPT",
          "availableEnergyTransfer": ["AC_single_phase", "AC_three_phase", "AC_BPT"], "controlMode":
          "DynamicControl", "departureTime": "<now+3h>", "v2xChargingParameters": {"maxChargePower": 5000,
          "maxDischargePower": 5000, "evTargetEnergyRequest": 3000}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [K17.FR.03, K17.FR.05]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"chargingProfilePurpose": "TxProfile", "transactionId":
          "<transaction>", "chargingProfileKind": "Dynamic", "chargingSchedule": [{"id": "<any>",
          "chargingRateUnit": "<any>", "chargingSchedulePeriod": [{"startPeriod": 0, "setpoint": "<any>"}]}]}}
          to station "CP01" within 60 seconds [K17.FR.19, K20.FR.03]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingSchedule
          {"timeBase": "<now>", "evseId": 1, "chargingSchedule": {"id": 1, "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "setpoint": 5000.0, "operationMode": "CentralSetpoint",
          "limit": 5000.0}]}}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [K19]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04B1D1B1", "type":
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
