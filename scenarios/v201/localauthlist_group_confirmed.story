# Local authorization list group confirmed.
#
# The first id token is valid in the Local Authorization List, and the
# second one is not (use case C09). So the station sends an AuthorizeRequest
# for the second one. The CSMS accepts it and gives the same group, and the
# station stops the transaction.

Meta
    Name:        Local authorization list group confirmed
    Id:          localauthlist_group_confirmed
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -C09 Authorization by GroupId, -C14 Online Authorization through Local Authorization List
    Tags:        ocpp2.0.1, ocpp2.1, authorization, transaction, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "GROUP01" of type "Central" with status "Accepted"
    And   the operator has provisioned id token "04AAAA01" of type "ISO14443" in group "GROUP01" of type "Central" with status "Accepted"
    And   the operator has provisioned id token "04AAAA02" of type "ISO14443" in group "GROUP01" of type "Central" with status "Accepted"

Scenario: Station asks the CSMS about the second id token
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

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "Authorized", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04AAAA01", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted", "groupIdToken": {"idToken":
          "GROUP01"}}} within 10 seconds [E01.FR.12, C09.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "ChargingStateChanged", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Charging"}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends Authorize {"idToken": {"idToken": "04AAAA02", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted", "groupIdToken": {"idToken":
          "GROUP01"}}} within 10 seconds [C09.FR.09]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "StopAuthorized", "seqNo": 3,
          "transactionInfo": {"transactionId": "<transaction>"}, "idToken": {"idToken": "04AAAA02", "type":
          "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted", "groupIdToken": {"idToken":
          "GROUP01"}}} within 10 seconds [E01.FR.12, C09.FR.12]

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
