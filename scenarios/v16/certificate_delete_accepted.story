# Deletion of an installed certificate.
#
# The CSMS deletes one certificate of a station, which it names by
# hashes (OCPP 1.6 Security Whitepaper, use case M04). It must use the
# hash algorithm that the station used to report the certificate
# (M04.FR.07), so the story runs once for each algorithm of section 6.12.
# The sequence under test:
#
#   1. The CSMS installs a certificate, and the station accepts it.
#   2. The CSMS asks for the installed certificates, and the station
#      reports the hashes with one algorithm.
#   3. The CSMS sends DeleteCertificate with the same algorithm and the
#      same hashes, and the station accepts it.

Meta
    Name:        Certificate deletion accepted
    Id:          certificate_delete_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -5.3 DeleteCertificate, -5.7 GetInstalledCertificateIds, -6.1 CertificateHashDataType
    Tags:        ocpp1.6, security, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     360s
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS deletes a certificate that the station reports with SHA256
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

    Given the operator asks the CSMS to send DeleteCertificate to station "CP01"
          for the installed certificate hashed with "SHA256"
    When  the CSMS sends DeleteCertificate for the installed certificate hashed with "SHA256"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to DeleteCertificate with status "Accepted"

Scenario: CSMS deletes a certificate that the station reports with SHA384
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
          with the installed certificate hashed with "SHA384"

    Given the operator asks the CSMS to send DeleteCertificate to station "CP01"
          for the installed certificate hashed with "SHA384"
    When  the CSMS sends DeleteCertificate for the installed certificate hashed with "SHA384"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to DeleteCertificate with status "Accepted"

Scenario: CSMS deletes a certificate that the station reports with SHA512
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
          with the installed certificate hashed with "SHA512"

    Given the operator asks the CSMS to send DeleteCertificate to station "CP01"
          for the installed certificate hashed with "SHA512"
    When  the CSMS sends DeleteCertificate for the installed certificate hashed with "SHA512"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to DeleteCertificate with status "Accepted"

Teardown
    Disconnect station "CP01"
