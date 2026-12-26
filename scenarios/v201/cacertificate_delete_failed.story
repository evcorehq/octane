# CA certificate delete failed.
#
# The CSMS deletes a certificate (use case M04). The station has it, but
# cannot delete it, and answers Failed.

Meta
    Name:        CA certificate delete failed
    Id:          cacertificate_delete_failed
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -M04 Delete a specific certificate from a Charging Station
    Tags:        ocpp2.0.1, ocpp2.1, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station cannot delete a certificate
    When  the operator asks the CSMS to send InstallCertificate
          {"certificateType": "CSMSRootCertificate", "certificate": "<certificate>"} to station "CP01"
    Then  the CSMS sends InstallCertificate
          {"certificateType": "CSMSRootCertificate", "certificate": "<certificate>"} to station "CP01" within 30
          seconds [M05]

    When  station "CP01" answers InstallCertificate {"status": "Accepted"}

    When  the operator asks the CSMS to send GetInstalledCertificateIds
          {"certificateType": ["CSMSRootCertificate"]} to station "CP01"
    Then  the CSMS sends GetInstalledCertificateIds
          {"certificateType": ["CSMSRootCertificate"]} to station "CP01" within 30 seconds [M03]

    When  station "CP01" answers GetInstalledCertificateIds
          {"status": "Accepted", "certificateHashDataChain": [{"certificateType": "CSMSRootCertificate",
          "certificateHashData": {"hashAlgorithm": "SHA256", "issuerNameHash":
          "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "1f3a"}}]}

    When  the operator asks the CSMS to send DeleteCertificate
          {"certificateHashData": {"hashAlgorithm": "SHA256", "issuerNameHash":
          "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "1f3a"}} to
          station "CP01"
    Then  the CSMS sends DeleteCertificate
          {"certificateHashData": {"hashAlgorithm": "SHA256", "issuerNameHash":
          "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "1f3a"}} to
          station "CP01" within 30 seconds [M04.FR.07]

    When  station "CP01" answers DeleteCertificate {"status": "Failed"}

Teardown
    Disconnect station "CP01"
