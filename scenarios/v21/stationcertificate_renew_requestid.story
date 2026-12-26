# Station certificate renew with requestId.
#
# The CSMS asks the station for a new certificate (use case A02). The
# station makes a new key pair and sends a Certificate Signing Request, and
# the CSMS accepts it (A02.FR.11). The CSMS sends the signed certificate
# with the requestId of the request (A02.FR.25). The station checks it,
# accepts it, and connects again with it (A02.FR.08).

Meta
    Name:        Station certificate renew with requestId
    Id:          stationcertificate_renew_requestid
    Spec-Ref:    OCPP 2.1 Part 2 -A02 Update Charging Station Certificate by request of CSMS
    Tags:        ocpp2.1, security, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 3

Scenario: Station gets a new certificate and connects with it
    When  station "CP01" connects to the CSMS with security profile 3
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send TriggerMessage
          {"requestedMessage": "SignChargingStationCertificate"} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "SignChargingStationCertificate"} to
          station "CP01" within 30 seconds [F06.FR.01]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}

    When  station "CP01" sends SignCertificate
          {"csr": "<certificate-signing-request>", "certificateType": "ChargingStationCertificate",
          "requestId": 4711}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [A02.FR.11]

    When  the CSMS sends CertificateSigned
          {"certificateChain": "<signed-certificate>", "requestId": 4711} to station "CP01" within 60 seconds
          [A02.FR.25]
    Then  station "CP01" answers CertificateSigned {"status": "Accepted"}

    When  station "CP01" switches to the signed certificate
    And   Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS with security profile 3
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

Teardown
    Disconnect station "CP01"
