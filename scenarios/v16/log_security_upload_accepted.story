# Security log upload accepted.
#
# The CSMS asks a station for its security log and names the location to
# upload it to (OCPP 1.6 Security Whitepaper, use case N01). The station
# answers with the name of the file, and reports the upload with the
# requestId of the CSMS (N01.FR.07). The sequence under test:
#
#   1. The CSMS sends GetLog, and the station names a file.
#   2. The station reports Uploading, and the CSMS acknowledges it.
#   3. The station reports Uploaded, and the CSMS acknowledges it.
#
# OCTANE uploads no file: the transfer itself is not OCPP traffic.

Meta
    Name:        Security log upload accepted
    Id:          log_security_upload_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -5.9 GetLog, -5.13 LogStatusNotification
    Tags:        ocpp1.6, security, diagnostics, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Parameters:  log_location
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for the security log; the station uploads it
    Given the operator asks the CSMS to send GetLog to station "CP01"
          with logType "SecurityLog" and location "{log_location}"
    When  the CSMS sends GetLog with logType "SecurityLog" and location "{log_location}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetLog with status "Accepted" and filename "CP01-security.log"

    When  station "CP01" sends LogStatusNotification with status "Uploading"
    Then  the CSMS acknowledges LogStatusNotification within 10 seconds

    When  station "CP01" sends LogStatusNotification with status "Uploaded"
    Then  the CSMS acknowledges LogStatusNotification within 10 seconds

Teardown
    Disconnect station "CP01"
