# CA certificate list not found.
#
# The CSMS asks for the certificates of a type that the station does not
# have (use case M03). The station answers NotFound (M03.FR.02).

Meta
    Name:        CA certificate list not found
    Id:          cacertificate_list_notfound
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -M03 Retrieve list of available certificates from a Charging Station
    Tags:        ocpp2.0.1, ocpp2.1, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station has no certificate of the type
    When  the operator asks the CSMS to send GetInstalledCertificateIds
          {"certificateType": ["ManufacturerRootCertificate"]} to station "CP01"
    Then  the CSMS sends GetInstalledCertificateIds
          {"certificateType": ["ManufacturerRootCertificate"]} to station "CP01" within 30 seconds [M03]

    When  station "CP01" answers GetInstalledCertificateIds {"status": "NotFound"}

Teardown
    Disconnect station "CP01"
