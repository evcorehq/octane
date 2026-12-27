# Signed firmware update with an invalid signature.
#
# A station must verify the signature of the firmware that it downloaded
# (OCPP 1.6 Security Whitepaper, L01.FR.04). When the signature is not
# valid, it reports the state and a security event (L01.FR.03), and does
# not install the firmware. The sequence under test:
#
#   1. The CSMS sends SignedUpdateFirmware, and the station accepts it.
#   2. The station reports Downloading, Downloaded and InvalidSignature,
#      and the CSMS acknowledges each.
#   3. The station reports the security event InvalidFirmwareSignature.
#
# OCTANE downloads no file and calls the signature invalid whatever it
# holds: the story is about the CSMS.

Meta
    Name:        Signed firmware update with an invalid signature
    Id:          firmware_signed_update_signature_invalid
    Spec-Ref:    OCPP 1.6 Security Whitepaper -5.21 SignedUpdateFirmware, -5.19 SignedFirmwareStatusNotification, -5.15 SecurityEventNotification
    Tags:        ocpp1.6, security, firmware, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  firmware_location, firmware_signature
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station finds the signature invalid and reports it
    Given the operator asks the CSMS to send SignedUpdateFirmware to station "CP01"
          with location "{firmware_location}" and signature "{firmware_signature}"
    When  the CSMS sends SignedUpdateFirmware with location "{firmware_location}"
          and signature "{firmware_signature}" to station "CP01" within 30 seconds
    Then  station "CP01" responds to SignedUpdateFirmware with status "Accepted"

    When  station "CP01" sends SignedFirmwareStatusNotification with status "Downloading"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

    When  station "CP01" sends SignedFirmwareStatusNotification with status "Downloaded"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

    When  station "CP01" sends SignedFirmwareStatusNotification with status "InvalidSignature"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

    When  station "CP01" sends SecurityEventNotification with type "InvalidFirmwareSignature"
    Then  the CSMS acknowledges SecurityEventNotification within 10 seconds

Teardown
    Disconnect station "CP01"
