# V2G certificate of ISO 15118-20 renew.
#
# The CSMS asks the station for a new V2G certificate for ISO 15118-20 (use
# case A02). The station sends a Certificate Signing Request, and the CSMS
# accepts it (A02.FR.11). The CSMS sends the signed certificate, with the
# same certificateType and requestId. The station checks and accepts it.

Meta
    Name:        V2G certificate of ISO 15118-20 renew
    Id:          v2g20certificate_renew_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -A02 Update Charging Station Certificate by request of CSMS
    Tags:        ocpp2.1, security, certificate, iso15118, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station gets a new V2G certificate for ISO 15118-20
    When  the operator asks the CSMS to send TriggerMessage
          {"requestedMessage": "SignV2G20Certificate"} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "SignV2G20Certificate"} to station "CP01"
          within 30 seconds [F06.FR.01]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}

    When  station "CP01" sends SignCertificate
          {"csr": "<certificate-signing-request>", "certificateType": "V2G20Certificate", "requestId": 4712}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [A02.FR.11]

    When  the CSMS sends CertificateSigned
          {"certificateChain": "<signed-certificate>", "certificateType": "V2G20Certificate", "requestId": 4712}
          to station "CP01" within 60 seconds [A02.FR.25, A02.FR.14]
    Then  station "CP01" answers CertificateSigned {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
