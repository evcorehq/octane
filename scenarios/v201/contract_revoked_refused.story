# Contract certificate revoked.
#
# An EV presents its contract certificate (use case C07). The CSMS knows the
# eMAID as valid, but the OCSP responder says that the certificate is
# revoked. The CSMS answers Invalid, with the certificateStatus
# CertificateRevoked (C07.FR.16).

Meta
    Name:        Contract certificate revoked
    Id:          contract_revoked_refused
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -C07 Authorization using Contract Certificates
    Tags:        ocpp2.0.1, ocpp2.1, authorization, certificate, iso15118, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "DEEVCC000000029" of type "eMAID" with status "Accepted"
    And   the run has the value "revoked-contract-hash-data"

Scenario: CSMS refuses a revoked contract certificate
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

    When  station "CP01" sends Authorize {"idToken": {"idToken": "DEEVCC000000029", "type": "eMAID"},
          "iso15118CertificateHashData": "<revoked-contract-hash-data>"}
    Then  the CSMS answers {"idTokenInfo": {"status": "Invalid"}, "certificateStatus":
          "CertificateRevoked"} within 30 seconds [C07.FR.16]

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
          {"eventType": "Ended", "timestamp": "<now>", "triggerReason": "EVCommunicationLost", "seqNo": 1,
          "transactionInfo": {"transactionId": "<transaction>", "chargingState": "Idle", "stoppedReason":
          "EVDisconnected"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
