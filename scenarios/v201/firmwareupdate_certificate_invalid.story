# Firmware update certificate invalid.
#
# The certificate that signed the firmware is not valid. The station answers
# InvalidCertificate, and reports the security event
# InvalidFirmwareSigningCertificate (L01.FR.02).

Meta
    Name:        Firmware update certificate invalid
    Id:          firmwareupdate_certificate_invalid
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -L01 Secure Firmware Update
    Tags:        ocpp2.0.1, ocpp2.1, firmware, security, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station refuses an invalid signing certificate
    When  the operator asks the CSMS to send UpdateFirmware
          {"requestId": 501, "firmware": {"location": "https://firmware.example.com/octane-2.bin",
          "retrieveDateTime": "<now>", "signingCertificate": "<certificate>", "signature":
          "c2lnbmF0dXJlLW9mLXRoZS1maXJtd2FyZQ=="}} to station "CP01"
    Then  the CSMS sends UpdateFirmware {"requestId": "<firmware-request>", "firmware": {"location":
          "https://firmware.example.com/octane-2.bin", "retrieveDateTime": "<any>", "signingCertificate":
          "<certificate>", "signature": "c2lnbmF0dXJlLW9mLXRoZS1maXJtd2FyZQ=="}} to station "CP01" within 30
          seconds [L01.FR.11]

    When  station "CP01" answers UpdateFirmware {"status": "InvalidCertificate"}

    When  station "CP01" sends SecurityEventNotification
          {"type": "InvalidFirmwareSigningCertificate", "timestamp": "<now>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
