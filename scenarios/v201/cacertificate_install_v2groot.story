# CA certificate install V2GRootCertificate.
#
# The CSMS sends a certificate of the type V2GRootCertificate (use case
# M05). The station stores it and accepts.

Meta
    Name:        CA certificate install V2GRootCertificate
    Id:          cacertificate_install_v2groot
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -M05 Install CA certificate in a Charging Station
    Tags:        ocpp2.0.1, ocpp2.1, certificate, iso15118, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS installs a V2GRootCertificate
    When  the operator asks the CSMS to send InstallCertificate
          {"certificateType": "V2GRootCertificate", "certificate": "<certificate>"} to station "CP01"
    Then  the CSMS sends InstallCertificate
          {"certificateType": "V2GRootCertificate", "certificate": "<certificate>"} to station "CP01" within 30
          seconds [M05]

    When  station "CP01" answers InstallCertificate {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
