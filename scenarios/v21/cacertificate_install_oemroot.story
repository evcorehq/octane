# CA certificate install OEMRootCertificate.
#
# The CSMS sends a certificate of the type OEMRootCertificate (use case
# M05). The station stores it and accepts.

Meta
    Name:        CA certificate install OEMRootCertificate
    Id:          cacertificate_install_oemroot
    Spec-Ref:    OCPP 2.1 Part 2 -M05 Install CA certificate in a Charging Station
    Tags:        ocpp2.1, certificate, iso15118, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS installs a OEMRootCertificate
    When  the operator asks the CSMS to send InstallCertificate
          {"certificateType": "OEMRootCertificate", "certificate": "<certificate>"} to station "CP01"
    Then  the CSMS sends InstallCertificate
          {"certificateType": "OEMRootCertificate", "certificate": "<certificate>"} to station "CP01" within 30
          seconds [M05]

    When  station "CP01" answers InstallCertificate {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
