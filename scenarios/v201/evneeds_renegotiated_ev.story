# New charging needs of an EV.
#
# A charging EV changes its needs (use case K17). The CSMS accepts them, and
# sends a new charging profile for the transaction. The CSMS accepts the
# schedule of the EV.

Meta
    Name:        New charging needs of an EV
    Id:          evneeds_renegotiated_ev
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K17 Renegotiation initiated by EV
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, iso15118, transaction, wire-only
    Stations:    1
    Timeout:     390s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   station "CP01" is ready to answer GetChargingProfiles {"status": "NoProfiles"}
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: EV changes its needs and gets a new profile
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

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 2, "chargingNeeds": {"requestedEnergyTransfer": "AC_three_phase",
          "acChargingParameters": {"energyAmount": 50000, "evMinCurrent": 0, "evMaxCurrent": 32, "evMaxVoltage":
          230}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [K15.FR.03, K15.FR.05]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"chargingProfilePurpose": "TxProfile", "transactionId":
          "<transaction>", "chargingSchedule": ["<schedule>"]}} to station "CP01" within 60 seconds
          [K15.FR.07]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingSchedule
          {"timeBase": "<now>", "evseId": 1, "chargingSchedule": "<schedule>"}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [K15.FR.11]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEVChargingNeeds
          {"evseId": 1, "maxScheduleTuples": 2, "chargingNeeds": {"requestedEnergyTransfer": "AC_three_phase",
          "acChargingParameters": {"energyAmount": 50000, "evMinCurrent": 0, "evMaxCurrent": 16, "evMaxVoltage":
          230}}}
    Then  the CSMS answers {"status": "<Accepted|Processing>"} within 10 seconds [K17.FR.03, K17.FR.05]

    When  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"chargingProfilePurpose": "TxProfile", "transactionId":
          "<transaction>", "chargingSchedule": ["<second-schedule>"]}} to station "CP01" within 60
          seconds [K17.FR.07]
    Then  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends NotifyEVChargingSchedule
          {"timeBase": "<now>", "evseId": 1, "chargingSchedule": "<second-schedule>"}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [K17.FR.11]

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
          "EVDisconnected"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
