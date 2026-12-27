# Diagnostics upload accepted.
#
# The CSMS asks a station for diagnostic information and names the
# location to upload it to (OCPP 1.6 section 5.9). The station answers
# with the name of the file, and keeps the CSMS informed while it
# uploads (section 4.4). The sequence under test:
#
#   1. The CSMS sends GetDiagnostics and the station names a file.
#   2. The station reports Uploading, and the CSMS acknowledges it.
#   3. The station reports Uploaded, and the CSMS acknowledges it.
#
# OCTANE uploads no file: the transfer itself is not OCPP traffic.

Meta
    Name:        Diagnostics upload accepted
    Id:          diagnostics_upload_accepted
    Spec-Ref:    OCPP-J 1.6 -5.9 GetDiagnostics, -4.4 DiagnosticsStatusNotification
    Tags:        ocpp1.6, diagnostics, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Parameters:  diagnostics_location
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for diagnostics; the station uploads them
    Given the operator asks the CSMS to send GetDiagnostics to station "CP01"
          with fields location="{diagnostics_location}"
    When  the CSMS sends GetDiagnostics with location "{diagnostics_location}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetDiagnostics with fileName "CP01-diagnostics.log"

    When  station "CP01" sends DiagnosticsStatusNotification with status "Uploading"
    Then  the CSMS acknowledges DiagnosticsStatusNotification within 10 seconds

    When  station "CP01" sends DiagnosticsStatusNotification with status "Uploaded"
    Then  the CSMS acknowledges DiagnosticsStatusNotification within 10 seconds

Teardown
    Disconnect station "CP01"
