# CA certificate list all.
#
# The CSMS asks for the certificates without a type (use case M03). The
# station answers with the hashes of all of them.

Meta
    Name:        CA certificate list all
    Id:          cacertificate_list_all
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

Scenario: CSMS asks for every certificate
    When  the operator asks the CSMS to send GetInstalledCertificateIds to station "CP01"
    Then  the CSMS sends GetInstalledCertificateIds
          {"certificateType": "<none>"} to station "CP01" within 30 seconds [M03]

    When  station "CP01" answers GetInstalledCertificateIds
          {"status": "Accepted", "certificateHashDataChain": [{"certificateType": "CSMSRootCertificate",
          "certificateHashData": {"hashAlgorithm": "SHA256", "issuerNameHash":
          "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "1f3a"}},
          {"certificateType": "ManufacturerRootCertificate", "certificateHashData": {"hashAlgorithm": "SHA256",
          "issuerNameHash": "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "1f3a"}}]}

Teardown
    Disconnect station "CP01"
