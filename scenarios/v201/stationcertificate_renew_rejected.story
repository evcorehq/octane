# Station certificate renew rejected.
#
# The CSMS asks the station for a new certificate and sends the signed one
# (use case A02). The station finds that the certificate is not valid. It
# answers Rejected, and reports the security event
# InvalidChargingStationCertificate (A02.FR.07).

Meta
    Name:        Station certificate renew rejected
    Id:          stationcertificate_renew_rejected
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A02 Update Charging Station Certificate by request of CSMS
    Tags:        ocpp2.0.1, ocpp2.1, security, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 3

Scenario: Station does not accept the new certificate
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
          {"csr": "<certificate-signing-request>", "certificateType": "ChargingStationCertificate"}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [A02.FR.11]

    When  the CSMS sends CertificateSigned
          {"certificateChain": "<signed-certificate>"} to station "CP01" within 60 seconds [A02]
    Then  station "CP01" answers CertificateSigned {"status": "Rejected"}

    When  station "CP01" sends SecurityEventNotification
          {"type": "InvalidChargingStationCertificate", "timestamp": "<now>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
