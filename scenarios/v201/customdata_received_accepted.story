# Custom data received accepted.
#
# The station adds customData to a StatusNotificationRequest and to a
# TransactionEventRequest (OCPP 2.0.1 and 2.1 Part 4, section 9). The CSMS answers
# both as usual.

Meta
    Name:        Custom data received accepted
    Id:          customdata_received_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -P02 Data Transfer to the CSMS
    Tags:        ocpp2.0.1, ocpp2.1, datatransfer, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS accepts messages with customData
    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Occupied", "evseId": 1, "connectorId": 1, "customData":
          {"vendorId": "org.example.station", "note": "extra", "level": 3}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "CablePluggedIn", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "EVConnected", "customData":
          {"vendorId": "org.example.station", "note": "extra", "level": 3}}, "evse": {"id": 1, "connectorId":
          1}, "customData": {"vendorId": "org.example.station", "note": "extra", "level": 3}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVCommunicationLost", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "stoppedReason": "EVDisconnected"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
