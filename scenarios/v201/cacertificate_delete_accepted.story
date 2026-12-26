# CA certificate delete accepted.
#
# The CSMS deletes a certificate, which it names by its hashes (use case
# M04). It uses the hash algorithm of the answer of the station (M04.FR.07),
# so the story does it for SHA256, SHA384 and SHA512.

Meta
    Name:        CA certificate delete accepted
    Id:          cacertificate_delete_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -M04 Delete a specific certificate from a Charging Station
    Tags:        ocpp2.0.1, ocpp2.1, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS deletes a certificate for each hash algorithm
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

    When  station "CP01" answers DeleteCertificate {"status": "Accepted"}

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
          "certificateHashData": {"hashAlgorithm": "SHA384", "issuerNameHash":
          "be33a67d2188ee7e736d902b1d5412c1d54aa155b9aec38558629aee2c48fb79c608f4c4b2e867f1da493c050205a438",
          "issuerKeyHash":
          "37d03abd9c55547c92607253b883ce636b96b929b864ce0e9642eb5b133169470115d021cc7d71e63e701a4da3046bd3",
          "serialNumber": "1f3a"}}]}

    When  the operator asks the CSMS to send DeleteCertificate
          {"certificateHashData": {"hashAlgorithm": "SHA384", "issuerNameHash":
          "be33a67d2188ee7e736d902b1d5412c1d54aa155b9aec38558629aee2c48fb79c608f4c4b2e867f1da493c050205a438",
          "issuerKeyHash":
          "37d03abd9c55547c92607253b883ce636b96b929b864ce0e9642eb5b133169470115d021cc7d71e63e701a4da3046bd3",
          "serialNumber": "1f3a"}} to station "CP01"
    Then  the CSMS sends DeleteCertificate
          {"certificateHashData": {"hashAlgorithm": "SHA384", "issuerNameHash":
          "be33a67d2188ee7e736d902b1d5412c1d54aa155b9aec38558629aee2c48fb79c608f4c4b2e867f1da493c050205a438",
          "issuerKeyHash":
          "37d03abd9c55547c92607253b883ce636b96b929b864ce0e9642eb5b133169470115d021cc7d71e63e701a4da3046bd3",
          "serialNumber": "1f3a"}} to station "CP01" within 30 seconds [M04.FR.07]

    When  station "CP01" answers DeleteCertificate {"status": "Accepted"}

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
          "certificateHashData": {"hashAlgorithm": "SHA512", "issuerNameHash":
          "445c714613d37947d05f03b4a9064e5f02e95aabb0b263e55ab1a314e8ef8c23118a6dc1a345a35e3675314bdf656e157ac4a7f6583de01066052febeb70c190",
          "issuerKeyHash":
          "94b5fa04329acf60dd17b9de13cd8f65474be981c6c04fd7d252f94a645a356b282256a4e5e5985f3e736e671e79ed55a44ddc2633d883fc44340a4b5d0df338",
          "serialNumber": "1f3a"}}]}

    When  the operator asks the CSMS to send DeleteCertificate
          {"certificateHashData": {"hashAlgorithm": "SHA512", "issuerNameHash":
          "445c714613d37947d05f03b4a9064e5f02e95aabb0b263e55ab1a314e8ef8c23118a6dc1a345a35e3675314bdf656e157ac4a7f6583de01066052febeb70c190",
          "issuerKeyHash":
          "94b5fa04329acf60dd17b9de13cd8f65474be981c6c04fd7d252f94a645a356b282256a4e5e5985f3e736e671e79ed55a44ddc2633d883fc44340a4b5d0df338",
          "serialNumber": "1f3a"}} to station "CP01"
    Then  the CSMS sends DeleteCertificate
          {"certificateHashData": {"hashAlgorithm": "SHA512", "issuerNameHash":
          "445c714613d37947d05f03b4a9064e5f02e95aabb0b263e55ab1a314e8ef8c23118a6dc1a345a35e3675314bdf656e157ac4a7f6583de01066052febeb70c190",
          "issuerKeyHash":
          "94b5fa04329acf60dd17b9de13cd8f65474be981c6c04fd7d252f94a645a356b282256a4e5e5985f3e736e671e79ed55a44ddc2633d883fc44340a4b5d0df338",
          "serialNumber": "1f3a"}} to station "CP01" within 30 seconds [M04.FR.07]

    When  station "CP01" answers DeleteCertificate {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
