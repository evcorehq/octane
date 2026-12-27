# New charging profile from the CSMS with ISO 15118-20.
#
# An EV charges with a profile for its needs, with ISO 15118-20. The
# operator changes the charging profile of the transaction (use case K16).
# The EV chooses a schedule within the new limits, and the CSMS accepts it.

Meta
    Name:        New charging profile from the CSMS with ISO 15118-20
    Id:          evschedule_renegotiated_csms_iso20
    Spec-Ref:    OCPP 2.1 Part 2 -K16 Renegotiation initiated by CSMS
    Tags:        ocpp2.1, smartcharging, iso15118, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     330s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04B1D1B1" of type "ISO14443" with status "Accepted"
          and account {"energyTransfer": ["AC_single_phase", "AC_three_phase", "AC_BPT"]}

Scenario: CSMS changes the profile of a charging EV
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

    When  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": "<profile>", "stackLevel":
          "<level>", "chargingProfilePurpose": "TxProfile", "transactionId": "<transaction>",
          "chargingSchedule": ["<schedule>"]}} to station "CP01" within 60 seconds [K18.FR.07]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingSchedule
          {"timeBase": "<now>", "evseId": 1, "chargingSchedule": "<schedule>"}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [K18.FR.11]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send SetChargingProfile {"evseId": 1, "chargingProfile": {"id":
          "<profile>", "stackLevel": "<level>", "chargingProfilePurpose": "TxProfile", "chargingProfileKind":
          "Absolute", "transactionId": "<transaction>", "chargingSchedule": [{"id": 1, "chargingRateUnit":
          "W", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6000.0}], "startSchedule": "<now>",
          "duration": 3600}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": "<profile>", "stackLevel":
          "<level>", "chargingProfilePurpose": "TxProfile", "chargingProfileKind": "Absolute",
          "transactionId": "<transaction>", "chargingSchedule": [{"id": 1, "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6000.0}], "startSchedule": "<any>",
          "duration": 3600}]}} to station "CP01" within 30 seconds [K16, K01.FR.03]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingSchedule
          {"timeBase": "<now>", "evseId": 1, "chargingSchedule": {"id": 1, "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6000.0}], "duration": 3600}}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [K16.FR.06]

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
