# Customer information identifier accepted.
#
# The CSMS names the customer with a customerIdentifier instead of an id
# token (use case N10). The station reports the data and clears it.

Meta
    Name:        Customer information identifier accepted
    Id:          customerinformation_identifier_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N10 Clear Customer Information
    Tags:        ocpp2.0.1, ocpp2.1, customerinformation, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS names the customer with an identifier
    When  the operator asks the CSMS to send CustomerInformation
          {"requestId": 701, "report": true, "clear": true, "customerIdentifier": "OpenChargeAlliance"} to
          station "CP01"
    Then  the CSMS sends CustomerInformation
          {"requestId": "<customer-request>", "report": true, "clear": true, "customerIdentifier":
          "OpenChargeAlliance", "idToken": "<none>", "customerCertificate": "<none>"} to station "CP01" within
          30 seconds [N10.FR.08]

    When  station "CP01" answers CustomerInformation {"status": "Accepted"}

    When  station "CP01" sends NotifyCustomerInformation
          {"data": "Id token 04A1B2C3: 3 transactions", "seqNo": 0, "generatedAt": "<now>", "requestId":
          "<customer-request>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
