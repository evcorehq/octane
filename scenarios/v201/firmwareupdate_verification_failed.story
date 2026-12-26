# Firmware update verification failed.
#
# The signature is right, but the station finds a fault when it verifies the
# firmware for the installation (use case L01). It reports
# InstallVerificationFailed.

Meta
    Name:        Firmware update verification failed
    Id:          firmwareupdate_verification_failed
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

Scenario: Station cannot verify the firmware before the installation
    When  the operator asks the CSMS to send UpdateFirmware
          {"requestId": 501, "firmware": {"location": "https://firmware.example.com/octane-2.bin",
          "retrieveDateTime": "<now>", "signingCertificate": "<certificate>", "signature":
          "c2lnbmF0dXJlLW9mLXRoZS1maXJtd2FyZQ=="}} to station "CP01"
    Then  the CSMS sends UpdateFirmware {"requestId": "<firmware-request>", "firmware": {"location":
          "https://firmware.example.com/octane-2.bin", "retrieveDateTime": "<any>", "signingCertificate":
          "<certificate>", "signature": "c2lnbmF0dXJlLW9mLXRoZS1maXJtd2FyZQ=="}} to station "CP01" within 30
          seconds [L01.FR.11]

    When  station "CP01" answers UpdateFirmware {"status": "Accepted"}

    When  station "CP01" sends FirmwareStatusNotification
          {"status": "Downloading", "requestId": "<firmware-request>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends FirmwareStatusNotification
          {"status": "Downloaded", "requestId": "<firmware-request>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends FirmwareStatusNotification
          {"status": "SignatureVerified", "requestId": "<firmware-request>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends FirmwareStatusNotification
          {"status": "Installing", "requestId": "<firmware-request>"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends FirmwareStatusNotification
          {"status": "InstallVerificationFailed", "requestId": "<firmware-request>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
