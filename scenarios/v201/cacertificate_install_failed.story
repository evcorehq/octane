# CA certificate install failed.
#
# The CSMS sends a certificate of the type CSMSRootCertificate (use case
# M05). The station cannot store it, and answers Failed (M05.FR.03).

Meta
    Name:        CA certificate install failed
    Id:          cacertificate_install_failed
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -M05 Install CA certificate in a Charging Station
    Tags:        ocpp2.0.1, ocpp2.1, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station cannot store a certificate
    When  the operator asks the CSMS to send InstallCertificate
          {"certificateType": "CSMSRootCertificate", "certificate": "<certificate>"} to station "CP01"
    Then  the CSMS sends InstallCertificate
          {"certificateType": "CSMSRootCertificate", "certificate": "<certificate>"} to station "CP01" within 30
          seconds [M05]

    When  station "CP01" answers InstallCertificate {"status": "Failed"}

Teardown
    Disconnect station "CP01"
