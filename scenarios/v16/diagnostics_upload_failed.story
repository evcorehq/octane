# Diagnostics upload failed.
#
# A station that cannot finish the upload of its diagnostics reports
# the status UploadFailed (OCPP 1.6 sections 4.4 and 7.24). The story
# checks that the CSMS acknowledges that status and goes on with the
# station: it still answers a Heartbeat.

Meta
    Name:        Diagnostics upload failed
    Id:          diagnostics_upload_failed
    Spec-Ref:    OCPP-J 1.6 -5.9 GetDiagnostics, -4.4 DiagnosticsStatusNotification
    Tags:        ocpp1.6, diagnostics, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  diagnostics_location
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for diagnostics; the upload fails
    Given the operator asks the CSMS to send GetDiagnostics to station "CP01"
          with fields location="{diagnostics_location}"
    When  the CSMS sends GetDiagnostics with location "{diagnostics_location}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetDiagnostics with fileName "CP01-diagnostics.log"

    When  station "CP01" sends DiagnosticsStatusNotification with status "Uploading"
    Then  the CSMS acknowledges DiagnosticsStatusNotification within 10 seconds

    When  station "CP01" sends DiagnosticsStatusNotification with status "UploadFailed"
    Then  the CSMS acknowledges DiagnosticsStatusNotification within 10 seconds

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
