# Firmware update download scheduled.
#
# The CSMS gives a time for the download in retrieveDateTime (L01.FR.13).
# The station reports DownloadScheduled, and starts the download at that
# time.

Meta
    Name:        Firmware update download scheduled
    Id:          firmwareupdate_download_scheduled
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

Scenario: Station waits with the download until its time
    When  the operator asks the CSMS to send UpdateFirmware
          {"requestId": 501, "firmware": {"location": "https://firmware.example.com/octane-2.bin",
          "retrieveDateTime": "<now+3s>", "signingCertificate": "<certificate>", "signature":
          "c2lnbmF0dXJlLW9mLXRoZS1maXJtd2FyZQ=="}} to station "CP01"
    Then  the CSMS sends UpdateFirmware {"requestId": "<firmware-request>", "firmware": {"location":
          "https://firmware.example.com/octane-2.bin", "retrieveDateTime": "<any>", "signingCertificate":
          "<certificate>", "signature": "c2lnbmF0dXJlLW9mLXRoZS1maXJtd2FyZQ=="}} to station "CP01" within 30
          seconds [L01.FR.11]

    When  station "CP01" answers UpdateFirmware {"status": "Accepted"}

    When  station "CP01" sends FirmwareStatusNotification
          {"status": "DownloadScheduled", "requestId": "<firmware-request>"}
    Then  the CSMS answers within 10 seconds

    When  wait 3 seconds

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
          {"status": "InstallRebooting", "requestId": "<firmware-request>"}
    Then  the CSMS answers within 10 seconds

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "FirmwareUpdate", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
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

    When  station "CP01" sends FirmwareStatusNotification
          {"status": "Installed", "requestId": "<firmware-request>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
