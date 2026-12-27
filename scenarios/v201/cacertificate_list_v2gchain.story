# V2G certificate chain list.
#
# The CSMS asks for the certificates of the V2G certificate chain of the
# station (use case M03). The station answers with the hashes of the station
# certificate and, as its children, of the sub CAs (M03.FR.05).

Meta
    Name:        V2G certificate chain list
    Id:          cacertificate_list_v2gchain
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -M03 Retrieve list of available certificates from a Charging Station
    Tags:        ocpp2.0.1, ocpp2.1, certificate, iso15118, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for the V2G certificate chain
    When  the operator asks the CSMS to send GetInstalledCertificateIds
          {"certificateType": ["V2GCertificateChain"]} to station "CP01"
    Then  the CSMS sends GetInstalledCertificateIds
          {"certificateType": ["V2GCertificateChain"]} to station "CP01" within 30 seconds [M03]

    When  station "CP01" answers GetInstalledCertificateIds
          {"status": "Accepted", "certificateHashDataChain": [{"certificateType": "V2GCertificateChain",
          "certificateHashData": {"hashAlgorithm": "SHA256", "issuerNameHash":
          "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "1f3a"},
          "childCertificateHashData": [{"hashAlgorithm": "SHA256", "issuerNameHash":
          "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "2b01"},
          {"hashAlgorithm": "SHA256", "issuerNameHash":
          "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "2b02"}]}]}

Teardown
    Disconnect station "CP01"
