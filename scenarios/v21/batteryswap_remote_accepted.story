# Battery swap.
#
# Two charged batteries are in the station. The CSMS asks for a battery swap
# for a driver (use case S02). The driver puts two empty batteries in, and
# takes the two charged ones out (use case S03). Each battery in a slot has
# a transaction without authorization. The station reports both steps with
# the requestId of the CSMS (S02.FR.02).

Meta
    Name:        Battery swap
    Id:          batteryswap_remote_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -S02 Battery Swap Remote Start, -S03 Battery Swap In/Out
    Tags:        ocpp2.1, batteryswap, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     330s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Driver swaps two batteries at the request of the CSMS
    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 3, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "CablePluggedIn", "seqNo": 0,
          "transactionInfo": {"transactionId": "<first-old>", "chargingState": "EVConnected"}, "evse": {"id": 3,
          "connectorId": 1}, "idToken": {"idToken": "", "type": "NoAuthorization"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 4, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "CablePluggedIn", "seqNo": 0,
          "transactionInfo": {"transactionId": "<second-old>", "chargingState": "EVConnected"}, "evse": {"id":
          4, "connectorId": 1}, "idToken": {"idToken": "", "type": "NoAuthorization"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  the operator asks the CSMS to send RequestBatterySwap
          {"requestId": 4202, "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}} to station "CP01"
    Then  the CSMS sends RequestBatterySwap
          {"requestId": "<swap>", "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}} to station "CP01"
          within 30 seconds [S02]

    When  station "CP01" answers RequestBatterySwap {"status": "Accepted"}

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 3, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "CablePluggedIn", "seqNo": 0,
          "transactionInfo": {"transactionId": "<first-new>", "chargingState": "EVConnected"}, "evse": {"id": 1,
          "connectorId": 1}, "idToken": {"idToken": "", "type": "NoAuthorization"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 4, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Occupied", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 2, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "CablePluggedIn", "seqNo": 0,
          "transactionInfo": {"transactionId": "<second-new>", "chargingState": "EVConnected"}, "evse": {"id":
          2, "connectorId": 1}, "idToken": {"idToken": "", "type": "NoAuthorization"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends BatterySwap
          {"eventType": "BatteryIn", "requestId": "<swap>", "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}, "batteryData": [{"evseId": 1, "serialNumber": "1234", "soC": 23, "soH": 85}, {"evseId":
          2, "serialNumber": "5678", "soC": 45, "soH": 87}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EnergyLimitReached", "seqNo": 1,
          "transactionInfo": {"transactionId": "<first-old>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}, "idToken": {"idToken": "", "type": "NoAuthorization"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 5, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 3, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EnergyLimitReached", "seqNo": 1,
          "transactionInfo": {"transactionId": "<second-old>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}, "idToken": {"idToken": "", "type": "NoAuthorization"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 6, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 4, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends BatterySwap
          {"eventType": "BatteryOut", "requestId": "<swap>", "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}, "batteryData": [{"evseId": 3, "serialNumber": "4321", "soC": 80, "soH": 95}, {"evseId":
          4, "serialNumber": "8765", "soC": 85, "soH": 78}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EnergyLimitReached", "seqNo": 1,
          "transactionInfo": {"transactionId": "<first-new>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}, "idToken": {"idToken": "", "type": "NoAuthorization"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 7, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EnergyLimitReached", "seqNo": 1,
          "transactionInfo": {"transactionId": "<second-new>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}, "idToken": {"idToken": "", "type": "NoAuthorization"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 8, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 2, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
