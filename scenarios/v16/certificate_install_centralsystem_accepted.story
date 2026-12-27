# Installation of a Central System root certificate.
#
# The CSMS installs a root certificate on a station (OCPP 1.6 Security
# Whitepaper, use case M05), and then asks which certificates of that
# type the station has (use case M03). The sequence under test:
#
#   1. The CSMS sends InstallCertificate with one X.509 certificate in
#      PEM form (A00.FR.507), and the station accepts it.
#   2. The CSMS sends GetInstalledCertificateIds for the same type, and
#      the station reports the hashes of the certificate.

Meta
    Name:        Central System root certificate installation accepted
    Id:          certificate_install_centralsystem_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -5.11 InstallCertificate, -5.7 GetInstalledCertificateIds
    Tags:        ocpp1.6, security, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS installs a certificate and asks for the installed ones
    Given the operator asks the CSMS to send InstallCertificate to station "CP01"
          with certificateType "CentralSystemRootCertificate"
    When  the CSMS sends InstallCertificate with certificateType "CentralSystemRootCertificate"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to InstallCertificate with status "Accepted"

    Given the operator asks the CSMS to send GetInstalledCertificateIds to station "CP01"
          with fields certificateType="CentralSystemRootCertificate"
    When  the CSMS sends GetInstalledCertificateIds with certificateType "CentralSystemRootCertificate"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetInstalledCertificateIds
          with the installed certificate hashed with "SHA256"

Teardown
    Disconnect station "CP01"
