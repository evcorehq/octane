# Remote start cable timeout.
#
# The CSMS asks the station to start a transaction, but nobody connects an
# EV before EVConnectionTimeOut (E03.FR.05). The station reports the timeout
# and ends the transaction.

Meta
    Name:        Remote start cable timeout
    Id:          remotestart_cable_timeout
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -F02 Remote Start Transaction - Remote Start First, -E03 Start Transaction - IdToken First
    Tags:        ocpp2.0.1, ocpp2.1, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Driver does not plug in after a remote start
    When  the operator asks the CSMS to send RequestStartTransaction
          {"remoteStartId": 4711, "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}, "evseId": 1} to
          station "CP01"
    Then  the CSMS sends RequestStartTransaction
          {"remoteStartId": "<remote-start>", "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}, "evseId":
          1} to station "CP01" within 30 seconds [F02.FR.12]

    When  station "CP01" answers RequestStartTransaction {"status": "Accepted"}

    When  station "CP01" sends TransactionEvent
          {"eventType": "Started", "timestamp": "<now>", "triggerReason": "RemoteStart", "seqNo": 0,
          "transactionInfo": {"transactionId": "<transaction>", "remoteStartId": "<remote-start>"}, "evse":
          {"id": 1, "connectorId": 1}, "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}} within 10 seconds [E01.FR.12]

    When  station "CP01" sends TransactionEvent
          {"eventType": "Updated", "timestamp": "<now>", "triggerReason": "EVConnectTimeout", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>"}}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends TransactionEvent
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVConnectTimeout", "seqNo": 2,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Idle", "stoppedReason":
          "Timeout"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
