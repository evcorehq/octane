# Signed firmware update accepted.
#
# The CSMS asks a station to install signed firmware, and sends the
# certificate that signed it (OCPP 1.6 Security Whitepaper, use case
# L01). The station reports each new state with the requestId of the CSMS
# (L01.FR.01, L01.FR.10). The sequence under test:
#
#   1. The CSMS sends SignedUpdateFirmware, and the station accepts it.
#   2. The station downloads the firmware, verifies the signature,
#      installs the firmware and restarts.
#   3. The station boots, reports the security event FirmwareUpdated
#      (section 8), its connectors, and the status Installed.
#
# OCTANE downloads no file: the transfer itself is not OCPP traffic.

Meta
    Name:        Signed firmware update accepted
    Id:          firmware_signed_update_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -5.21 SignedUpdateFirmware, -5.19 SignedFirmwareStatusNotification, -5.15 SecurityEventNotification
    Tags:        ocpp1.6, security, firmware, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Parameters:  connectorId, firmware_location, firmware_signature
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for a signed update; the station installs it
    Given the operator asks the CSMS to send SignedUpdateFirmware to station "CP01"
          with location "{firmware_location}" and signature "{firmware_signature}"
    When  the CSMS sends SignedUpdateFirmware with location "{firmware_location}"
          and signature "{firmware_signature}" to station "CP01" within 30 seconds
    Then  station "CP01" responds to SignedUpdateFirmware with status "Accepted"

    When  station "CP01" sends SignedFirmwareStatusNotification with status "Downloading"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

    When  station "CP01" sends SignedFirmwareStatusNotification with status "Downloaded"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

    When  station "CP01" sends SignedFirmwareStatusNotification with status "SignatureVerified"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

    When  station "CP01" sends SignedFirmwareStatusNotification with status "Installing"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

    When  station "CP01" sends SignedFirmwareStatusNotification with status "InstallRebooting"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends SecurityEventNotification with type "FirmwareUpdated"
    Then  the CSMS acknowledges SecurityEventNotification within 10 seconds

    When  station "CP01" sends StatusNotification for connector 0 with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends SignedFirmwareStatusNotification with status "Installed"
    Then  the CSMS acknowledges SignedFirmwareStatusNotification within 10 seconds

Teardown
    Disconnect station "CP01"
