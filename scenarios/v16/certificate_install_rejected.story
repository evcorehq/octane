# Installation of a root certificate rejected.
#
# A station rejects a certificate that is invalid (OCPP 1.6 Security
# Whitepaper, M05.FR.06) and reports the security event to the CSMS (use
# case A04). The CSMS must confirm the report (A04.FR.03). The sequence
# under test:
#
#   1. The CSMS sends InstallCertificate, and the station rejects it.
#   2. The station sends SecurityEventNotification with the event
#      InvalidCentralSystemCertificate (section 8).
#
# OCTANE rejects the certificate whatever it holds: the story is about
# the CSMS.

Meta
    Name:        Root certificate installation rejected
    Id:          certificate_install_rejected
    Spec-Ref:    OCPP 1.6 Security Whitepaper -5.11 InstallCertificate, -5.15 SecurityEventNotification
    Tags:        ocpp1.6, security, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     90s
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station rejects the certificate and reports a security event
    Given the operator asks the CSMS to send InstallCertificate to station "CP01"
          with certificateType "CentralSystemRootCertificate"
    When  the CSMS sends InstallCertificate with certificateType "CentralSystemRootCertificate"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to InstallCertificate with status "Rejected"

    When  station "CP01" sends SecurityEventNotification with type "InvalidCentralSystemCertificate"
    Then  the CSMS acknowledges SecurityEventNotification within 10 seconds

Teardown
    Disconnect station "CP01"
