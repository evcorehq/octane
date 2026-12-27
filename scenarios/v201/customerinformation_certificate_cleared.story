# Customer information of a certificate.
#
# The CSMS asks the station to report the data about the holder of a
# certificate and to clear it (use case N10).

Meta
    Name:        Customer information of a certificate
    Id:          customerinformation_certificate_cleared
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N10 Clear Customer Information
    Tags:        ocpp2.0.1, ocpp2.1, customerinformation, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station reports the data of a customer certificate and clears it
    When  the operator asks the CSMS to send CustomerInformation
          {"requestId": 702, "report": true, "clear": true, "customerCertificate": {"hashAlgorithm": "SHA256",
          "issuerNameHash": "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "1f3a"}} to
          station "CP01"
    Then  the CSMS sends CustomerInformation
          {"requestId": "<customer-request>", "report": true, "clear": true, "customerCertificate":
          {"hashAlgorithm": "SHA256", "issuerNameHash":
          "1e5f9bf82d4ca634afedb014784ddf6207f81c78111abf3efea153b03b5eca7b", "issuerKeyHash":
          "4463084ceee227ac84d2076fc3c5cc9035e864b104e40bb66b6aa286882d1074", "serialNumber": "1f3a"}} to
          station "CP01" within 30 seconds [N10.FR.08, N10.FR.09]

    When  station "CP01" answers CustomerInformation {"status": "Accepted"}

    When  station "CP01" sends NotifyCustomerInformation
          {"data": "Certificate 1f3a: 2 transactions", "seqNo": 0, "generatedAt": "<now>", "requestId":
          "<customer-request>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
